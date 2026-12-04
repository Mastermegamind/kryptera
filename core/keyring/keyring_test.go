// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

package keyring_test

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/Mastermegamind/kryptera/core"
	"github.com/Mastermegamind/kryptera/core/algorithm"
	"github.com/Mastermegamind/kryptera/core/keylifecycle"
	"github.com/Mastermegamind/kryptera/core/keyring"
	"github.com/Mastermegamind/kryptera/core/keys"
	"github.com/Mastermegamind/kryptera/core/provider"
)

const suite = algorithm.SuiteAES256GCM

func kekID() [16]byte { return [16]byte{0x11, 0x22, 0x33, 0x44} }

func fixedClock() func() time.Time {
	base := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	n := 0
	return func() time.Time {
		t := base.Add(time.Duration(n) * time.Second)
		n++
		return t
	}
}

// newKEKRing: a KEK keyring (wraps DEKs) at version 1 with 32-byte material.
func newKEKRing(t *testing.T) (*keyring.Keyring, provider.Provider, *algorithm.Registry) {
	t.Helper()
	r, err := keyring.New(kekID(), keys.PurposeWrapDEK, bytes.Repeat([]byte{0x01}, 32),
		"ops", "initial KEK", keyring.WithClock(fixedClock()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return r, provider.Software(), algorithm.Default()
}

func TestNewStartsActivePrimaryV1(t *testing.T) {
	r, _, _ := newKEKRing(t)
	if r.PrimaryVersion() != 1 {
		t.Errorf("primary = %d, want 1", r.PrimaryVersion())
	}
	v, err := r.Primary()
	if err != nil {
		t.Fatalf("Primary: %v", err)
	}
	if v.State() != keylifecycle.Active {
		t.Errorf("v1 state = %s, want active", v.State())
	}
	if r.Purpose() != keys.PurposeWrapDEK || r.ID() != kekID() {
		t.Error("id/purpose not preserved")
	}
}

func TestNewValidation(t *testing.T) {
	if _, err := keyring.New(kekID(), "", bytes.Repeat([]byte{1}, 32), "a", "r"); !errors.Is(err, keys.ErrEmptyPurpose) {
		t.Errorf("empty purpose: got %v", err)
	}
	if _, err := keyring.New(kekID(), keys.PurposeWrapDEK, nil, "a", "r"); !errors.Is(err, keyring.ErrEmptyMaterial) {
		t.Errorf("empty material: got %v", err)
	}
	if _, err := keyring.New(kekID(), keys.PurposeWrapDEK, bytes.Repeat([]byte{1}, 32), "", "r"); !errors.Is(err, keylifecycle.ErrMissingActor) {
		t.Errorf("empty actor: got %v", err)
	}
}

func TestWrapUnwrapUnderPrimary(t *testing.T) {
	r, p, reg := newKEKRing(t)
	dek := bytes.Repeat([]byte{0xDD}, 32)
	dekID := [16]byte{0xAA}

	blob, err := r.Wrap(p, reg, suite, dek, dekID)
	if err != nil {
		t.Fatalf("Wrap: %v", err)
	}
	u, err := r.Unwrap(p, reg, blob)
	if err != nil {
		t.Fatalf("Unwrap: %v", err)
	}
	if !bytes.Equal(u.Key, dek) {
		t.Error("unwrapped DEK mismatch")
	}
	if u.WrappingKeyVersion != 1 || u.WrappingKeyID != kekID() {
		t.Errorf("wrapping key id/version wrong: %x v%d", u.WrappingKeyID, u.WrappingKeyVersion)
	}
}

// The core property: rotation is non-destructive. A DEK wrapped under v1 must
// still unwrap after the KEK rotates to v2, because v1 becomes Deprecated (not
// destroyed) and Deprecated keys still decrypt.
func TestRotationNonDestructive(t *testing.T) {
	r, p, reg := newKEKRing(t)
	dek := bytes.Repeat([]byte{0xDD}, 32)
	oldBlob, _ := r.Wrap(p, reg, suite, dek, [16]byte{0xAA})

	v2, err := r.Rotate(bytes.Repeat([]byte{0x02}, 32), "ops", "scheduled rotation")
	if err != nil {
		t.Fatalf("Rotate: %v", err)
	}
	if v2.Number() != 2 || r.PrimaryVersion() != 2 {
		t.Fatalf("after rotate: v2=%d primary=%d", v2.Number(), r.PrimaryVersion())
	}
	// v1 is now Deprecated.
	v1, _ := r.Version(1)
	if v1.State() != keylifecycle.Deprecated {
		t.Errorf("v1 state = %s, want deprecated", v1.State())
	}
	// Old blob (wrapped under v1) still unwraps.
	u, err := r.Unwrap(p, reg, oldBlob)
	if err != nil {
		t.Fatalf("old blob failed to unwrap after rotation: %v", err)
	}
	if !bytes.Equal(u.Key, dek) || u.WrappingKeyVersion != 1 {
		t.Error("old blob unwrapped incorrectly")
	}
	// New wraps go under v2.
	newBlob, _ := r.Wrap(p, reg, suite, dek, [16]byte{0xBB})
	u2, _ := r.Unwrap(p, reg, newBlob)
	if u2.WrappingKeyVersion != 2 {
		t.Errorf("new wrap under v%d, want v2", u2.WrappingKeyVersion)
	}
}

// RotateAndReWrap: children wrapped under v1 are re-sealed under v2, and the data
// they protect is untouched. Also verifies the whole chain still decrypts.
func TestRotateAndReWrap(t *testing.T) {
	r, p, reg := newKEKRing(t)

	// Three DEKs wrapped under the KEK v1, each protecting a message.
	type item struct {
		dek   []byte
		dekID [16]byte
		blob  []byte
		data  []byte
		env   []byte
	}
	items := make([]item, 3)
	children := make([][]byte, 3)
	for i := range items {
		dek, _ := keys.NewKey(p, 32)
		id := [16]byte{byte(i)}
		blob, _ := r.Wrap(p, reg, suite, dek, id)
		data := []byte{byte('A' + i), byte('B' + i)}
		env, _ := core.Seal(reg, suite, dek, id, 1, data, nil)
		items[i] = item{dek, id, blob, data, env}
		children[i] = blob
	}

	newBlobs, v2, err := r.RotateAndReWrap(p, reg, suite, bytes.Repeat([]byte{0x02}, 32), "ops", "annual KEK rotation", children)
	if err != nil {
		t.Fatalf("RotateAndReWrap: %v", err)
	}
	if v2.Number() != 2 || len(newBlobs) != 3 {
		t.Fatalf("unexpected result: v=%d n=%d", v2.Number(), len(newBlobs))
	}

	for i, nb := range newBlobs {
		// Re-wrapped child is now under v2.
		u, err := r.Unwrap(p, reg, nb)
		if err != nil {
			t.Fatalf("item %d re-wrapped blob failed: %v", i, err)
		}
		if u.WrappingKeyVersion != 2 {
			t.Errorf("item %d re-wrapped under v%d, want v2", i, u.WrappingKeyVersion)
		}
		if !bytes.Equal(u.Key, items[i].dek) {
			t.Errorf("item %d DEK changed during re-wrap", i)
		}
		// The DEK is unchanged, so the ORIGINAL data envelope still opens with it
		// (data ciphertext was never touched).
		pt, _, err := core.Open(reg, u.Key, items[i].env)
		if err != nil || !bytes.Equal(pt, items[i].data) {
			t.Errorf("item %d data envelope broke after re-wrap: %v", i, err)
		}
	}
}

// If any child fails to re-wrap, nothing is committed: the keyring stays at v1
// and still works.
func TestRotateAndReWrapAtomicOnFailure(t *testing.T) {
	r, p, reg := newKEKRing(t)
	good, _ := r.Wrap(p, reg, suite, bytes.Repeat([]byte{0xDD}, 32), [16]byte{0xAA})

	// A bogus child blob that cannot be unwrapped (not a valid envelope).
	bad := []byte("this is not a KryptEnvelope")

	_, _, err := r.RotateAndReWrap(p, reg, suite, bytes.Repeat([]byte{0x02}, 32), "ops", "rot", [][]byte{good, bad})
	if err == nil {
		t.Fatal("expected RotateAndReWrap to fail on a bad child")
	}
	// Nothing committed: still v1, primary active.
	if r.PrimaryVersion() != 1 {
		t.Errorf("rotation committed despite failure: primary=%d", r.PrimaryVersion())
	}
	if _, ok := r.Version(2); ok {
		t.Error("v2 exists despite failed rotation")
	}
	// The good blob still unwraps under the unchanged primary.
	if _, err := r.Unwrap(p, reg, good); err != nil {
		t.Errorf("good blob broke after failed rotation: %v", err)
	}
}

func TestUnwrapUnknownVersion(t *testing.T) {
	// Produce a v2 blob on ring A, then present it to ring B which only has v1:
	// version lookup fails before any crypto.
	a, p, reg := newKEKRing(t)
	a.Rotate(bytes.Repeat([]byte{0x02}, 32), "a", "rot")
	blobV2, _ := a.Wrap(p, reg, suite, bytes.Repeat([]byte{0xDD}, 32), [16]byte{0xAA})

	b, _ := keyring.New(kekID(), keys.PurposeWrapDEK, bytes.Repeat([]byte{0x09}, 32), "a", "r")
	if _, err := b.Unwrap(p, reg, blobV2); !errors.Is(err, keyring.ErrUnknownVersion) {
		t.Errorf("unwrap v2 blob on a v1-only ring: got %v, want ErrUnknownVersion", err)
	}
}

func TestUnwrapDestroyedVersionFailsClosed(t *testing.T) {
	r, p, reg := newKEKRing(t)
	blob, _ := r.Wrap(p, reg, suite, bytes.Repeat([]byte{0xDD}, 32), [16]byte{0xAA})
	r.Rotate(bytes.Repeat([]byte{0x02}, 32), "a", "rot") // v1 -> Deprecated, v2 primary
	if err := r.Destroy(1, "a", "cleanup after verifying no dependents"); err != nil {
		t.Fatalf("Destroy v1: %v", err)
	}
	// v1 is destroyed; its old blob must fail closed, not unwrap.
	if _, err := r.Unwrap(p, reg, blob); !errors.Is(err, keyring.ErrVersionNotDecryptable) {
		t.Errorf("unwrap under destroyed v1: got %v, want ErrVersionNotDecryptable", err)
	}
}

func TestDestroyRefusesPrimary(t *testing.T) {
	r, _, _ := newKEKRing(t)
	if err := r.Destroy(1, "a", "x"); !errors.Is(err, keyring.ErrDestroyPrimary) {
		t.Errorf("destroy primary: got %v, want ErrDestroyPrimary", err)
	}
}

func TestDestroyWipesMaterial(t *testing.T) {
	r, _, _ := newKEKRing(t)
	r.Rotate(bytes.Repeat([]byte{0x02}, 32), "a", "rot") // v2 primary; v1 deprecated
	v1, _ := r.Version(1)
	if len(v1.Material()) == 0 {
		t.Fatal("v1 has no material before destroy")
	}
	if err := r.Destroy(1, "a", "verified no dependents"); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	if v1.Material() != nil {
		t.Error("v1 material not wiped after destroy")
	}
	if v1.State() != keylifecycle.Destroyed {
		t.Errorf("v1 state = %s, want destroyed", v1.State())
	}
}

func TestRevokePrimaryLeavesNoPrimary(t *testing.T) {
	r, p, reg := newKEKRing(t)
	if err := r.Revoke(1, "secops", "compromise"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if _, err := r.Primary(); !errors.Is(err, keyring.ErrNoPrimary) {
		t.Errorf("Primary after revoke: got %v, want ErrNoPrimary", err)
	}
	// Wrap (new op) must now fail closed.
	if _, err := r.Wrap(p, reg, suite, bytes.Repeat([]byte{0xDD}, 32), [16]byte{0xAA}); !errors.Is(err, keyring.ErrNoPrimary) {
		t.Errorf("Wrap after revoke: got %v, want ErrNoPrimary", err)
	}
}

func TestWipe(t *testing.T) {
	r, _, _ := newKEKRing(t)
	r.Rotate(bytes.Repeat([]byte{0x02}, 32), "a", "rot")
	r.Wipe()
	for _, v := range r.Versions() {
		if v.Material() != nil {
			t.Errorf("v%d material not wiped", v.Number())
		}
	}
}

func TestVersionsSorted(t *testing.T) {
	r, _, _ := newKEKRing(t)
	r.Rotate(bytes.Repeat([]byte{0x02}, 32), "a", "r")
	r.Rotate(bytes.Repeat([]byte{0x03}, 32), "a", "r")
	vs := r.Versions()
	if len(vs) != 3 {
		t.Fatalf("want 3 versions, got %d", len(vs))
	}
	for i, v := range vs {
		if v.Number() != uint32(i+1) {
			t.Errorf("versions not sorted: index %d = v%d", i, v.Number())
		}
	}
}

// Two-level hierarchy under rotation: an OMK keyring wraps a KEK; rotating the
// OMK re-wraps the (wrapped) KEK, and the KEK still unwraps after.
func TestOMKRotationReWrapsKEK(t *testing.T) {
	p := provider.Software()
	reg := algorithm.Default()

	omk, _ := keyring.New([16]byte{0x0A}, keys.PurposeWrapKEK, bytes.Repeat([]byte{0x01}, 32), "a", "omk")
	kekMaterial, _ := keys.NewKey(p, 32)
	wrappedKEK, _ := omk.Wrap(p, reg, suite, kekMaterial, [16]byte{0x0B})

	newBlobs, _, err := omk.RotateAndReWrap(p, reg, suite, bytes.Repeat([]byte{0x02}, 32), "a", "omk rotation", [][]byte{wrappedKEK})
	if err != nil {
		t.Fatalf("OMK RotateAndReWrap: %v", err)
	}
	u, err := omk.Unwrap(p, reg, newBlobs[0])
	if err != nil {
		t.Fatalf("unwrap KEK after OMK rotation: %v", err)
	}
	if !bytes.Equal(u.Key, kekMaterial) {
		t.Error("KEK material changed during OMK rotation")
	}
	if u.Purpose != keys.PurposeWrapKEK {
		t.Errorf("purpose = %q, want wrap/kek", u.Purpose)
	}
}
