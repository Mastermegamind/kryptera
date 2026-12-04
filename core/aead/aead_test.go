// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

package aead

import (
	"bytes"
	"testing"
)

// NOTE: These are functional round-trip and negative tests only. NIST
// known-answer-test (KAT/CAVP) vectors for AES-256-GCM are a required follow-up
// (docs/02 §8) and are tracked as a TODO; they are NOT yet implemented here, so
// this file does NOT establish standards conformance.

func mustAES(t *testing.T, key []byte) AEAD {
	t.Helper()
	a, err := NewAES256GCM(key)
	if err != nil {
		t.Fatalf("NewAES256GCM: %v", err)
	}
	return a
}

func TestAES256GCMRoundTrip(t *testing.T) {
	key := bytes.Repeat([]byte{0xA5}, 32)
	a := mustAES(t, key)
	nonce := bytes.Repeat([]byte{0x01}, a.NonceSize())
	aad := []byte("header-as-aad")
	pt := []byte("attack at dawn")

	ct, err := a.Seal(nonce, pt, aad)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	if len(ct) != len(pt)+a.Overhead() {
		t.Errorf("ciphertext len %d, want %d", len(ct), len(pt)+a.Overhead())
	}
	got, err := a.Open(nonce, ct, aad)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if !bytes.Equal(got, pt) {
		t.Errorf("round-trip mismatch: got %q want %q", got, pt)
	}
}

func TestAES256GCMBadKeySize(t *testing.T) {
	for _, n := range []int{0, 16, 24, 31, 33, 64} {
		if _, err := NewAES256GCM(make([]byte, n)); err != ErrKeySize {
			t.Errorf("key size %d: got %v, want ErrKeySize", n, err)
		}
	}
}

func TestAES256GCMTamperCiphertext(t *testing.T) {
	key := bytes.Repeat([]byte{0x5A}, 32)
	a := mustAES(t, key)
	nonce := bytes.Repeat([]byte{0x02}, a.NonceSize())
	ct, _ := a.Seal(nonce, []byte("secret"), []byte("aad"))

	for i := range ct {
		bad := append([]byte(nil), ct...)
		bad[i] ^= 0x01
		if _, err := a.Open(nonce, bad, []byte("aad")); err != ErrOpen {
			t.Errorf("tamper at byte %d: got %v, want ErrOpen", i, err)
		}
	}
}

func TestAES256GCMWrongAAD(t *testing.T) {
	key := bytes.Repeat([]byte{0x11}, 32)
	a := mustAES(t, key)
	nonce := bytes.Repeat([]byte{0x03}, a.NonceSize())
	ct, _ := a.Seal(nonce, []byte("secret"), []byte("aad-A"))
	if _, err := a.Open(nonce, ct, []byte("aad-B")); err != ErrOpen {
		t.Errorf("wrong AAD: got %v, want ErrOpen", err)
	}
}

func TestAES256GCMWrongKey(t *testing.T) {
	a := mustAES(t, bytes.Repeat([]byte{0x11}, 32))
	nonce := bytes.Repeat([]byte{0x04}, a.NonceSize())
	ct, _ := a.Seal(nonce, []byte("secret"), nil)

	b := mustAES(t, bytes.Repeat([]byte{0x22}, 32))
	if _, err := b.Open(nonce, ct, nil); err != ErrOpen {
		t.Errorf("wrong key: got %v, want ErrOpen", err)
	}
}

func TestAES256GCMNonceSize(t *testing.T) {
	a := mustAES(t, bytes.Repeat([]byte{0x33}, 32))
	if _, err := a.Seal(make([]byte, a.NonceSize()+1), []byte("x"), nil); err != ErrNonceSize {
		t.Errorf("Seal bad nonce: got %v, want ErrNonceSize", err)
	}
	if _, err := a.Open(make([]byte, a.NonceSize()+1), make([]byte, 32), nil); err != ErrNonceSize {
		t.Errorf("Open bad nonce: got %v, want ErrNonceSize", err)
	}
}
