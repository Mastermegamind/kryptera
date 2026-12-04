// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

// Package keyring orchestrates key rotation and migration for one logical key
// (docs/03 §5). It ties the key lifecycle (package keylifecycle) to key-wrapping
// (package keys): a keyring holds the versions of a single logical key — all
// sharing one key id, with increasing version numbers — tracks which version is
// the Active primary, and provides non-destructive rotation and re-wrapping.
//
// Rotation is non-destructive [NORMATIVE, docs/03 §5]: Rotate mints a new Active
// version and marks the previous primary Deprecated, so objects wrapped/encrypted
// under older versions still decrypt during migration. Re-wrapping is the cheap
// path: when a wrapping key (KEK/OMK) rotates, only the wrapped child keys are
// re-sealed under the new version — the data ciphertext is never touched.
// RotateAndReWrap re-wraps every child BEFORE committing the rotation, so a
// failure leaves the keyring and all blobs unchanged.
//
// Key material handling: plaintext key material lives here in memory only, for
// the duration of operations. Callers persist only wrapped blobs + metadata, and
// call Wipe (or Destroy a version) to clear material. Go zeroization is
// best-effort [RESIDUAL, docs/03 §10]; this is not a honeypot substitute for
// custody (docs/03 §6). This package covers the rotation mechanism only — custody,
// persistence, access control, M-of-N approval, and the §5 verification that
// dependents remain decryptable before a destroy are the caller's responsibility.
//
// Not safe for concurrent use; the caller serializes access per keyring.
//
// Status: EXPERIMENTAL, pre-independent-review. Not production-ready (ADR-0011).
package keyring

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/Mastermegamind/kryptera/core/algorithm"
	"github.com/Mastermegamind/kryptera/core/format"
	"github.com/Mastermegamind/kryptera/core/keylifecycle"
	"github.com/Mastermegamind/kryptera/core/keys"
	"github.com/Mastermegamind/kryptera/core/provider"
)

// Errors returned by this package.
var (
	ErrEmptyMaterial         = errors.New("kryptera/keyring: empty key material")
	ErrNoPrimary             = errors.New("kryptera/keyring: no active primary version")
	ErrUnknownVersion        = errors.New("kryptera/keyring: unknown key version")
	ErrVersionNotDecryptable = errors.New("kryptera/keyring: key version not usable for decrypt")
	ErrDestroyPrimary        = errors.New("kryptera/keyring: cannot destroy the primary version")
)

// Version is one version of a logical key: its number, its lifecycle record
// (state + audit), and its in-memory material.
type Version struct {
	number uint32
	lc     *keylifecycle.Key
	mat    []byte
}

// Number returns the version number.
func (v *Version) Number() uint32 { return v.number }

// State returns the current lifecycle state.
func (v *Version) State() keylifecycle.State { return v.lc.State() }

// Lifecycle returns the version's lifecycle record (for audit and direct
// inspection). Transitions SHOULD go through the keyring so invariants (e.g. the
// primary pointer) stay consistent.
func (v *Version) Lifecycle() *keylifecycle.Key { return v.lc }

// Material returns the version's key material. Callers MUST NOT modify, log, or
// persist it in plaintext, and MUST NOT retain it beyond the operation; clear it
// via the keyring's Wipe or by destroying the version.
func (v *Version) Material() []byte { return v.mat }

// Keyring holds the versions of one logical key and its rotation state.
type Keyring struct {
	id       [16]byte
	purpose  keys.Purpose // the wrap purpose this key stamps on children it wraps
	primary  uint32
	next     uint32
	versions map[uint32]*Version
	now      func() time.Time
}

// Option configures a Keyring.
type Option func(*Keyring)

// WithClock injects a time source, threaded into each version's lifecycle audit
// (for deterministic tests). Default time.Now.
func WithClock(now func() time.Time) Option {
	return func(r *Keyring) {
		if now != nil {
			r.now = now
		}
	}
}

// New creates a keyring for the logical key id with version 1 Active as the
// primary. purpose is the wrap purpose this key applies to children it wraps
// (e.g. keys.PurposeWrapDEK for a KEK). material is version 1's key bytes; it is
// copied. actor and reason are required (audit).
func New(id [16]byte, purpose keys.Purpose, material []byte, actor, reason string, opts ...Option) (*Keyring, error) {
	if purpose == "" {
		return nil, keys.ErrEmptyPurpose
	}
	if len(material) == 0 {
		return nil, ErrEmptyMaterial
	}
	r := &Keyring{
		id:       id,
		purpose:  purpose,
		versions: make(map[uint32]*Version),
		now:      time.Now,
	}
	for _, o := range opts {
		o(r)
	}
	v, err := r.mint(1, material, actor, reason)
	if err != nil {
		return nil, err
	}
	r.versions[1] = v
	r.primary = 1
	r.next = 2
	return r, nil
}

// mint generates a new Active version record (Pending -> Active, both audited).
func (r *Keyring) mint(number uint32, material []byte, actor, reason string) (*Version, error) {
	lc, err := keylifecycle.New(r.id, number, actor, reason, keylifecycle.WithClock(r.now))
	if err != nil {
		return nil, err
	}
	if err := lc.Activate(actor, reason); err != nil {
		return nil, err
	}
	return &Version{number: number, lc: lc, mat: append([]byte(nil), material...)}, nil
}

// ID returns the logical key id shared by all versions.
func (r *Keyring) ID() [16]byte { return r.id }

// Purpose returns the wrap purpose this keyring stamps on children.
func (r *Keyring) Purpose() keys.Purpose { return r.purpose }

// PrimaryVersion returns the current primary version number.
func (r *Keyring) PrimaryVersion() uint32 { return r.primary }

// Primary returns the Active primary version, or ErrNoPrimary if the primary is
// not Active (e.g. it was revoked) — fail-closed.
func (r *Keyring) Primary() (*Version, error) {
	v, ok := r.versions[r.primary]
	if !ok || v.lc.State() != keylifecycle.Active {
		return nil, ErrNoPrimary
	}
	return v, nil
}

// Version returns the version with the given number.
func (r *Keyring) Version(n uint32) (*Version, bool) {
	v, ok := r.versions[n]
	return v, ok
}

// Versions returns all versions, oldest first.
func (r *Keyring) Versions() []*Version {
	out := make([]*Version, 0, len(r.versions))
	for _, v := range r.versions {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].number < out[j].number })
	return out
}

// Rotate mints a new Active version as the primary and marks the previous
// primary Deprecated (non-destructive). material is the new version's key bytes;
// it is copied.
func (r *Keyring) Rotate(material []byte, actor, reason string) (*Version, error) {
	if len(material) == 0 {
		return nil, ErrEmptyMaterial
	}
	number := r.next
	v, err := r.mint(number, material, actor, reason)
	if err != nil {
		return nil, err
	}
	if old, ok := r.versions[r.primary]; ok && old.lc.State() == keylifecycle.Active {
		if err := old.lc.Deprecate(actor, reason); err != nil {
			return nil, err
		}
	}
	r.versions[number] = v
	r.primary = number
	r.next = number + 1
	return v, nil
}

// Wrap seals target under the primary version, stamping the keyring's purpose and
// recording the primary's id/version in the authenticated header (see keys.Wrap).
func (r *Keyring) Wrap(p provider.Provider, reg *algorithm.Registry, suite algorithm.SuiteID, target []byte, wrappedKeyID [16]byte) ([]byte, error) {
	v, err := r.Primary()
	if err != nil {
		return nil, err
	}
	return keys.Wrap(p, reg, suite, v.mat, r.id, v.number, target, wrappedKeyID, r.purpose)
}

// Unwrap selects the version that wrapped blob (by the header's key_version),
// enforces that version is usable for decrypt (lifecycle fail-closed), checks the
// bound purpose matches this keyring, and unwraps.
func (r *Keyring) Unwrap(p provider.Provider, reg *algorithm.Registry, blob []byte) (keys.Unwrapped, error) {
	var u keys.Unwrapped
	h, _, err := format.ParseHeader(blob)
	if err != nil {
		return u, err
	}
	v, ok := r.versions[h.KeyVersion]
	if !ok {
		return u, fmt.Errorf("%w: v%d", ErrUnknownVersion, h.KeyVersion)
	}
	if !v.lc.UsableForDecrypt() {
		return u, fmt.Errorf("%w: v%d is %s", ErrVersionNotDecryptable, v.number, v.lc.State())
	}
	return keys.UnwrapExpecting(p, reg, v.mat, blob, r.purpose)
}

// reWrapOne unwraps a child blob with oldMaterial and re-wraps it under
// (r.id, newNumber) with newMaterial, preserving the child's id and purpose. The
// recovered child material is wiped before returning.
func (r *Keyring) reWrapOne(p provider.Provider, reg *algorithm.Registry, suite algorithm.SuiteID, oldMaterial []byte, newNumber uint32, newMaterial, blob []byte) ([]byte, error) {
	u, err := keys.UnwrapExpecting(p, reg, oldMaterial, blob, r.purpose)
	if err != nil {
		return nil, err
	}
	defer keys.Wipe(u.Key)
	return keys.Wrap(p, reg, suite, newMaterial, r.id, newNumber, u.Key, u.WrappedKeyID, r.purpose)
}

// RotateAndReWrap re-wraps every child blob from the current primary to a new
// version, then commits the rotation. Re-wrapping happens BEFORE the rotation is
// committed, so if any child fails to re-wrap, nothing changes (the keyring and
// all blobs are untouched) and the error is returned. Data ciphertext is never
// touched — only the wrapped child keys change (docs/03 §5 cheap re-wrap).
//
// On success it returns the new child blobs (in the same order) and the new
// primary version.
func (r *Keyring) RotateAndReWrap(p provider.Provider, reg *algorithm.Registry, suite algorithm.SuiteID, newMaterial []byte, actor, reason string, children [][]byte) ([][]byte, *Version, error) {
	if len(newMaterial) == 0 {
		return nil, nil, ErrEmptyMaterial
	}
	old, err := r.Primary()
	if err != nil {
		return nil, nil, err
	}
	newNumber := r.next

	out := make([][]byte, len(children))
	for i, c := range children {
		nb, err := r.reWrapOne(p, reg, suite, old.mat, newNumber, newMaterial, c)
		if err != nil {
			return nil, nil, fmt.Errorf("re-wrap child %d: %w", i, err)
		}
		out[i] = nb
	}

	v, err := r.Rotate(newMaterial, actor, reason)
	if err != nil {
		return nil, nil, err
	}
	return out, v, nil
}

// Deprecate marks a version Deprecated (decrypt-only).
func (r *Keyring) Deprecate(n uint32, actor, reason string) error {
	v, ok := r.versions[n]
	if !ok {
		return ErrUnknownVersion
	}
	return v.lc.Deprecate(actor, reason)
}

// Revoke marks a version Revoked (hard stop). Revoking the primary leaves the
// keyring with no usable primary (Primary returns ErrNoPrimary) until a rotation.
func (r *Keyring) Revoke(n uint32, actor, reason string) error {
	v, ok := r.versions[n]
	if !ok {
		return ErrUnknownVersion
	}
	return v.lc.Revoke(actor, reason)
}

// Destroy destroys a version's material (terminal) and wipes it from memory. It
// refuses to destroy the primary version. [NORMATIVE, docs/03 §5] The caller MUST
// have verified that no live objects still depend on this version before calling.
func (r *Keyring) Destroy(n uint32, actor, reason string) error {
	v, ok := r.versions[n]
	if !ok {
		return ErrUnknownVersion
	}
	if n == r.primary {
		return ErrDestroyPrimary
	}
	if err := v.lc.Destroy(actor, reason); err != nil {
		return err
	}
	keys.Wipe(v.mat)
	v.mat = nil
	return nil
}

// Wipe best-effort zeroes all version material. Call when the keyring leaves
// memory. Lifecycle state and audit are retained.
func (r *Keyring) Wipe() {
	for _, v := range r.versions {
		keys.Wipe(v.mat)
		v.mat = nil
	}
}
