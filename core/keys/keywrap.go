// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

// Package keys implements Kryptera's key-wrapping (key-encryption) for the
// RPK→OMK→KEK→DEK hierarchy (docs/03). A key is wrapped by sealing its bytes
// under a wrapping key with AEAD-AES-256-GCM, encoded as a KryptEnvelope with
// type = wrapped-key (docs/03 §3).
//
// The wrapped-key envelope's authenticated header binds the wrapping key's id and
// version (header key_id/key_version), and — via the authenticated AADExt — the
// wrapped key's id and its Purpose. Because the whole header is the AEAD
// associated data, substituting the wrapping key, swapping in another wrapped
// key, or reinterpreting a KEK-wrap as a DEK-wrap all fail authentication
// (substitution/confusion resistance, docs/03 §3, §10).
//
// This package covers the symmetric key-wrap mechanism only. The key hierarchy's
// lifecycle, custody/RPK sealing, rotation orchestration, access control, and
// persistence are separate control-plane concerns (docs/03 §4–§8) and are NOT
// implemented here.
//
// Status: EXPERIMENTAL, pre-independent-review. Not production-ready (ADR-0011).
// The FIPS-restricted profile requires AES-KWP (RFC 5649) instead of AEAD-GCM
// wrap (docs/03 §3); that profile is NOT implemented here.
package keys

import (
	"errors"
	"fmt"
	"io"

	"github.com/Mastermegamind/kryptera/core/algorithm"
	"github.com/Mastermegamind/kryptera/core/format"
	"github.com/Mastermegamind/kryptera/core/provider"
)

// Purpose is a domain-separation label bound into a wrapped-key envelope. It
// records what the wrapped key is for, so a key wrapped for one role cannot be
// unwrapped as another (confusion resistance, docs/03 §3).
type Purpose string

// Wrapping purposes for the key hierarchy (docs/03 §2).
const (
	PurposeWrapOMK Purpose = "kryptera/wrap/omk" // RPK wrapping an OMK
	PurposeWrapKEK Purpose = "kryptera/wrap/kek" // OMK wrapping a KEK
	PurposeWrapDEK Purpose = "kryptera/wrap/dek" // KEK wrapping a DEK
)

const purposeMaxLen = 128

// Errors returned by this package.
var (
	ErrEmptyPurpose    = errors.New("kryptera/keys: empty purpose")
	ErrPurposeTooLong  = errors.New("kryptera/keys: purpose too long")
	ErrEmptyKey        = errors.New("kryptera/keys: empty key material")
	ErrNotWrappedKey   = errors.New("kryptera/keys: not a wrapped-key envelope")
	ErrUnknownSuite    = errors.New("kryptera/keys: unknown suite")
	ErrSuiteNotUsable  = errors.New("kryptera/keys: suite not usable for this operation")
	ErrBinding         = errors.New("kryptera/keys: malformed wrapped-key binding")
	ErrPurposeMismatch = errors.New("kryptera/keys: wrapped-key purpose mismatch")
)

// NewKey returns n bytes of fresh key material from the provider's CSPRNG.
// Callers Wipe it when done (best-effort; see Wipe).
func NewKey(p provider.Provider, n int) ([]byte, error) {
	if n <= 0 {
		return nil, ErrEmptyKey
	}
	k := make([]byte, n)
	if _, err := io.ReadFull(p.RandomReader(), k); err != nil {
		return nil, err
	}
	return k, nil
}

// Wipe best-effort zeroes b. Go does not guarantee the compiler/runtime won't
// have copied the bytes elsewhere, so this is defence-in-depth, not a guarantee
// (docs/03 §10 [RESIDUAL]).
func Wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// bindingLen is the fixed prefix of AADExt: the wrapped key's 16-byte id.
const bindingLen = 16

func marshalBinding(wrappedKeyID [16]byte, purpose Purpose) []byte {
	out := make([]byte, 0, bindingLen+len(purpose))
	out = append(out, wrappedKeyID[:]...)
	out = append(out, []byte(purpose)...)
	return out
}

func parseBinding(aadExt []byte) (wrappedKeyID [16]byte, purpose Purpose, err error) {
	if len(aadExt) < bindingLen {
		return wrappedKeyID, "", ErrBinding
	}
	copy(wrappedKeyID[:], aadExt[:bindingLen])
	return wrappedKeyID, Purpose(aadExt[bindingLen:]), nil
}

// Wrap seals target (the key material to protect, e.g. a DEK) under wrappingKey
// using suite, and returns a wrapped-key envelope. wrappingKeyID/version identify
// the wrapping key (for rotation and audit); wrappedKeyID identifies the key being
// wrapped; purpose records its role. The suite must be usable for new operations.
func Wrap(p provider.Provider, reg *algorithm.Registry, suite algorithm.SuiteID, wrappingKey []byte, wrappingKeyID [16]byte, wrappingKeyVersion uint32, target []byte, wrappedKeyID [16]byte, purpose Purpose) ([]byte, error) {
	if purpose == "" {
		return nil, ErrEmptyPurpose
	}
	if len(purpose) > purposeMaxLen {
		return nil, ErrPurposeTooLong
	}
	if len(target) == 0 {
		return nil, ErrEmptyKey
	}
	s, ok := reg.Lookup(suite)
	if !ok {
		return nil, ErrUnknownSuite
	}
	if !s.State.UsableForNewOps() {
		return nil, fmt.Errorf("%w: suite %s is %s", ErrSuiteNotUsable, s.Name, s.State)
	}

	a, err := p.AEAD(suite, wrappingKey)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, a.NonceSize())
	if _, err := io.ReadFull(p.RandomReader(), nonce); err != nil {
		return nil, err
	}

	h := format.Header{
		Type:       format.TypeWrappedKey,
		Version:    format.Version1,
		SuiteID:    suite,
		Flags:      format.FlagAADExt,
		KeyID:      wrappingKeyID,
		KeyVersion: wrappingKeyVersion,
		ProviderID: p.ID(),
		Nonce:      nonce,
		AADExt:     marshalBinding(wrappedKeyID, purpose),
	}
	headerBytes, err := h.Marshal()
	if err != nil {
		return nil, err
	}
	sealed, err := a.Seal(nonce, target, headerBytes)
	if err != nil {
		return nil, err
	}
	return format.Envelope{Header: h, Ciphertext: sealed}.Marshal()
}

// Unwrapped is the result of unwrapping: the recovered key material and the bound
// metadata that was authenticated with it.
type Unwrapped struct {
	Key                []byte
	WrappedKeyID       [16]byte
	Purpose            Purpose
	WrappingKeyID      [16]byte
	WrappingKeyVersion uint32
	SuiteID            algorithm.SuiteID
}

// Unwrap parses and decrypts a wrapped-key envelope with wrappingKey, verifying
// the whole header (including the wrapped-key id and purpose). It fails closed if
// the suite is unknown or not usable for decryption (e.g. revoked). Callers that
// know the expected role should use UnwrapExpecting.
func Unwrap(p provider.Provider, reg *algorithm.Registry, wrappingKey []byte, blob []byte) (Unwrapped, error) {
	var u Unwrapped
	env, headerBytes, err := format.Parse(blob)
	if err != nil {
		return u, err
	}
	if env.Header.Type != format.TypeWrappedKey {
		return u, ErrNotWrappedKey
	}
	s, ok := reg.Lookup(env.Header.SuiteID)
	if !ok {
		return u, ErrUnknownSuite
	}
	if !s.State.UsableForDecrypt() {
		return u, fmt.Errorf("%w: suite %s is %s", ErrSuiteNotUsable, s.Name, s.State)
	}

	a, err := p.AEAD(env.Header.SuiteID, wrappingKey)
	if err != nil {
		return u, err
	}
	key, err := a.Open(env.Header.Nonce, env.Ciphertext, headerBytes)
	if err != nil {
		return u, err
	}
	wrappedKeyID, purpose, err := parseBinding(env.Header.AADExt)
	if err != nil {
		// Authentication already passed, so this means a well-formed-but-unexpected
		// producer; refuse rather than hand back an unlabelled key.
		Wipe(key)
		return u, err
	}
	u = Unwrapped{
		Key:                key,
		WrappedKeyID:       wrappedKeyID,
		Purpose:            purpose,
		WrappingKeyID:      env.Header.KeyID,
		WrappingKeyVersion: env.Header.KeyVersion,
		SuiteID:            env.Header.SuiteID,
	}
	return u, nil
}

// UnwrapExpecting is Unwrap plus a check that the bound purpose equals want. A
// mismatch returns ErrPurposeMismatch and the key is wiped — preventing a key
// wrapped for one role from being used as another.
func UnwrapExpecting(p provider.Provider, reg *algorithm.Registry, wrappingKey []byte, blob []byte, want Purpose) (Unwrapped, error) {
	u, err := Unwrap(p, reg, wrappingKey, blob)
	if err != nil {
		return u, err
	}
	if u.Purpose != want {
		Wipe(u.Key)
		return Unwrapped{}, fmt.Errorf("%w: got %q want %q", ErrPurposeMismatch, u.Purpose, want)
	}
	return u, nil
}
