// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

package keys_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/Mastermegamind/kryptera/core"
	"github.com/Mastermegamind/kryptera/core/algorithm"
	"github.com/Mastermegamind/kryptera/core/format"
	"github.com/Mastermegamind/kryptera/core/keys"
	"github.com/Mastermegamind/kryptera/core/provider"
)

func kekID() [16]byte { return [16]byte{0x11, 0x22, 0x33, 0x44} }
func dekID() [16]byte { return [16]byte{0xAA, 0xBB, 0xCC, 0xDD} }

// wrapDEK is the common setup: a KEK wrapping a freshly generated DEK.
func wrapDEK(t *testing.T) (p provider.Provider, reg *algorithm.Registry, kek, dek, blob []byte) {
	t.Helper()
	p = provider.Software()
	reg = algorithm.Default()
	kek = bytes.Repeat([]byte{0x5A}, 32)
	dek, err := keys.NewKey(p, 32)
	if err != nil {
		t.Fatalf("NewKey: %v", err)
	}
	blob, err = keys.Wrap(p, reg, algorithm.SuiteAES256GCM, kek, kekID(), 2, dek, dekID(), keys.PurposeWrapDEK)
	if err != nil {
		t.Fatalf("Wrap: %v", err)
	}
	return p, reg, kek, dek, blob
}

func TestWrapUnwrapRoundTrip(t *testing.T) {
	p, reg, kek, dek, blob := wrapDEK(t)

	u, err := keys.Unwrap(p, reg, kek, blob)
	if err != nil {
		t.Fatalf("Unwrap: %v", err)
	}
	if !bytes.Equal(u.Key, dek) {
		t.Error("unwrapped DEK does not match original")
	}
	if u.Purpose != keys.PurposeWrapDEK {
		t.Errorf("purpose = %q, want %q", u.Purpose, keys.PurposeWrapDEK)
	}
	if u.WrappedKeyID != dekID() {
		t.Errorf("wrapped key id = %x, want %x", u.WrappedKeyID, dekID())
	}
	if u.WrappingKeyID != kekID() || u.WrappingKeyVersion != 2 {
		t.Errorf("wrapping key id/version wrong: %x v%d", u.WrappingKeyID, u.WrappingKeyVersion)
	}
}

func TestWrappedKeyNeverContainsPlaintext(t *testing.T) {
	// The DEK must not appear anywhere in the wrapped blob.
	p, reg, _, dek, blob := wrapDEK(t)
	_ = reg
	_ = p
	if bytes.Contains(blob, dek) {
		t.Fatal("wrapped-key blob contains the plaintext DEK")
	}
}

func TestWrappedKeyIsWrappedType(t *testing.T) {
	_, _, _, _, blob := wrapDEK(t)
	env, _, err := format.Parse(blob)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if env.Header.Type != format.TypeWrappedKey {
		t.Errorf("type = %d, want TypeWrappedKey(%d)", env.Header.Type, format.TypeWrappedKey)
	}
}

func TestUnwrapWrongKEK(t *testing.T) {
	p, reg, _, _, blob := wrapDEK(t)
	wrong := bytes.Repeat([]byte{0x00}, 32)
	if _, err := keys.Unwrap(p, reg, wrong, blob); err == nil {
		t.Fatal("Unwrap succeeded with the wrong KEK")
	}
}

func TestUnwrapTamperedHeaderFails(t *testing.T) {
	// The wrapped-key id lives in the authenticated AADExt; flipping a byte there
	// must break authentication (substitution resistance).
	p, reg, kek, _, blob := wrapDEK(t)
	// Flip the last byte, which is inside AADExt (the purpose string tail).
	tampered := append([]byte(nil), blob...)
	// Find a header byte to flip: key_id byte at offset 12 (inside the header).
	tampered[12] ^= 0x01
	if _, err := keys.Unwrap(p, reg, kek, tampered); err == nil {
		t.Fatal("Unwrap accepted a tampered wrapped-key header")
	}
}

func TestUnwrapExpectingPurposeMismatch(t *testing.T) {
	// A key wrapped as a DEK must not unwrap when a KEK is expected.
	p, reg, kek, _, blob := wrapDEK(t)
	_, err := keys.UnwrapExpecting(p, reg, kek, blob, keys.PurposeWrapKEK)
	if !errors.Is(err, keys.ErrPurposeMismatch) {
		t.Errorf("got %v, want ErrPurposeMismatch", err)
	}
	// The matching purpose still works.
	if _, err := keys.UnwrapExpecting(p, reg, kek, blob, keys.PurposeWrapDEK); err != nil {
		t.Errorf("matching purpose failed: %v", err)
	}
}

func TestUnwrapRejectsDataEnvelope(t *testing.T) {
	// A normal (enveloped-data) object must not be accepted by Unwrap.
	reg := algorithm.Default()
	key := bytes.Repeat([]byte{0x5A}, 32)
	dataEnv, err := core.Seal(reg, algorithm.SuiteAES256GCM, key, dekID(), 1, []byte("not a key"), nil)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	if _, err := keys.Unwrap(provider.Software(), reg, key, dataEnv); !errors.Is(err, keys.ErrNotWrappedKey) {
		t.Errorf("got %v, want ErrNotWrappedKey", err)
	}
}

func TestUnwrapRevokedSuiteFailsClosed(t *testing.T) {
	p, _, kek, _, blob := wrapDEK(t)
	revoked := algorithm.NewRegistry()
	revoked.Register(algorithm.Suite{
		ID: algorithm.SuiteAES256GCM, Name: "AEAD-AES256GCM",
		State: algorithm.StateRevoked, KeySize: 32, NonceSize: 12, TagSize: 16,
	})
	if _, err := keys.Unwrap(p, revoked, kek, blob); !errors.Is(err, keys.ErrSuiteNotUsable) {
		t.Errorf("got %v, want ErrSuiteNotUsable", err)
	}
}

func TestWrapRejectsUnusableSuite(t *testing.T) {
	p := provider.Software()
	reg := algorithm.Default()
	dek := bytes.Repeat([]byte{1}, 32)
	_, err := keys.Wrap(p, reg, algorithm.SuiteXChaCha20Poly1305, bytes.Repeat([]byte{2}, 32), kekID(), 1, dek, dekID(), keys.PurposeWrapDEK)
	if !errors.Is(err, keys.ErrSuiteNotUsable) {
		t.Errorf("got %v, want ErrSuiteNotUsable", err)
	}
}

func TestWrapInputValidation(t *testing.T) {
	p := provider.Software()
	reg := algorithm.Default()
	kek := bytes.Repeat([]byte{0x5A}, 32)
	dek := bytes.Repeat([]byte{1}, 32)

	if _, err := keys.Wrap(p, reg, algorithm.SuiteAES256GCM, kek, kekID(), 1, dek, dekID(), ""); !errors.Is(err, keys.ErrEmptyPurpose) {
		t.Errorf("empty purpose: got %v, want ErrEmptyPurpose", err)
	}
	if _, err := keys.Wrap(p, reg, algorithm.SuiteAES256GCM, kek, kekID(), 1, nil, dekID(), keys.PurposeWrapDEK); !errors.Is(err, keys.ErrEmptyKey) {
		t.Errorf("empty target: got %v, want ErrEmptyKey", err)
	}
	// Wrong KEK size is rejected by the AEAD constructor.
	if _, err := keys.Wrap(p, reg, algorithm.SuiteAES256GCM, make([]byte, 16), kekID(), 1, dek, dekID(), keys.PurposeWrapDEK); err == nil {
		t.Error("short KEK accepted")
	}
}

func TestTwoWrapsDiffer(t *testing.T) {
	// Fresh nonce per wrap: wrapping the same DEK twice must differ.
	p := provider.Software()
	reg := algorithm.Default()
	kek := bytes.Repeat([]byte{0x5A}, 32)
	dek := bytes.Repeat([]byte{0x3C}, 32)
	a, _ := keys.Wrap(p, reg, algorithm.SuiteAES256GCM, kek, kekID(), 1, dek, dekID(), keys.PurposeWrapDEK)
	b, _ := keys.Wrap(p, reg, algorithm.SuiteAES256GCM, kek, kekID(), 1, dek, dekID(), keys.PurposeWrapDEK)
	if bytes.Equal(a, b) {
		t.Error("two wraps of the same DEK are identical (nonce not fresh?)")
	}
}

func TestWipe(t *testing.T) {
	b := []byte{1, 2, 3, 4}
	keys.Wipe(b)
	for i, v := range b {
		if v != 0 {
			t.Errorf("byte %d = %d, want 0", i, v)
		}
	}
}

// TestHierarchyKEKunderOMK exercises two levels: an OMK wraps a KEK, which wraps
// a DEK; unwrapping walks back down. This is the envelope-encryption chain of
// docs/03 §2 (minus the custody-held RPK at the apex).
func TestHierarchyKEKunderOMK(t *testing.T) {
	p := provider.Software()
	reg := algorithm.Default()

	omk := bytes.Repeat([]byte{0x01}, 32)
	omkID := [16]byte{0x0A}
	kek, _ := keys.NewKey(p, 32)
	kekKeyID := [16]byte{0x0B}
	dek, _ := keys.NewKey(p, 32)
	dekKeyID := [16]byte{0x0C}

	wrappedKEK, err := keys.Wrap(p, reg, algorithm.SuiteAES256GCM, omk, omkID, 1, kek, kekKeyID, keys.PurposeWrapKEK)
	if err != nil {
		t.Fatalf("wrap KEK: %v", err)
	}
	wrappedDEK, err := keys.Wrap(p, reg, algorithm.SuiteAES256GCM, kek, kekKeyID, 1, dek, dekKeyID, keys.PurposeWrapDEK)
	if err != nil {
		t.Fatalf("wrap DEK: %v", err)
	}

	// Recover KEK from OMK, then DEK from the recovered KEK.
	ku, err := keys.UnwrapExpecting(p, reg, omk, wrappedKEK, keys.PurposeWrapKEK)
	if err != nil {
		t.Fatalf("unwrap KEK: %v", err)
	}
	if !bytes.Equal(ku.Key, kek) {
		t.Fatal("recovered KEK mismatch")
	}
	du, err := keys.UnwrapExpecting(p, reg, ku.Key, wrappedDEK, keys.PurposeWrapDEK)
	if err != nil {
		t.Fatalf("unwrap DEK: %v", err)
	}
	if !bytes.Equal(du.Key, dek) {
		t.Fatal("recovered DEK mismatch")
	}

	// End to end: encrypt data with the DEK, then recover via the wrapped chain.
	msg := []byte("tenant payload")
	env, err := core.Seal(reg, algorithm.SuiteAES256GCM, dek, dekKeyID, 1, msg, nil)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	pt, _, err := core.Open(reg, du.Key, env)
	if err != nil || !bytes.Equal(pt, msg) {
		t.Fatalf("open with unwrapped DEK: got %q err %v", pt, err)
	}
}
