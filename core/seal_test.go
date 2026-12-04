// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

package core_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/Mastermegamind/kryptera/core"
	"github.com/Mastermegamind/kryptera/core/algorithm"
)

func testKey() []byte     { return bytes.Repeat([]byte{0x5A}, 32) }
func testKeyID() [16]byte { return [16]byte{0xDE, 0xAD, 0xBE, 0xEF} }

func TestSealOpenRoundTrip(t *testing.T) {
	reg := algorithm.Default()
	key := testKey()
	pt := []byte("the quick brown fox")
	aadExt := []byte("tenant=acme")

	env, err := core.Seal(reg, algorithm.SuiteAES256GCM, key, testKeyID(), 3, pt, aadExt)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	got, hdr, err := core.Open(reg, key, env)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if !bytes.Equal(got, pt) {
		t.Errorf("plaintext mismatch: got %q want %q", got, pt)
	}
	if hdr.SuiteID != algorithm.SuiteAES256GCM || hdr.KeyVersion != 3 || hdr.KeyID != testKeyID() {
		t.Errorf("header fields not preserved: %+v", hdr)
	}
	if !bytes.Equal(hdr.AADExt, aadExt) {
		t.Errorf("aadExt not preserved: got %q want %q", hdr.AADExt, aadExt)
	}
}

func TestSealProducesDistinctCiphertexts(t *testing.T) {
	// Random nonces must make two seals of the same plaintext differ.
	reg := algorithm.Default()
	key := testKey()
	a, _ := core.Seal(reg, algorithm.SuiteAES256GCM, key, testKeyID(), 1, []byte("same"), nil)
	b, _ := core.Seal(reg, algorithm.SuiteAES256GCM, key, testKeyID(), 1, []byte("same"), nil)
	if bytes.Equal(a, b) {
		t.Error("two seals of identical plaintext are byte-identical (nonce not random?)")
	}
}

func TestOpenRejectsTamperedHeader(t *testing.T) {
	// Downgrade-/confusion-resistance: the whole header is AAD. Flipping a byte
	// inside key_id (offset 10..25, which does not change suite lookup or key)
	// must cause authentication to fail.
	reg := algorithm.Default()
	key := testKey()
	env, err := core.Seal(reg, algorithm.SuiteAES256GCM, key, testKeyID(), 1, []byte("secret"), nil)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	env[12] ^= 0x01 // inside key_id
	if _, _, err := core.Open(reg, key, env); err == nil {
		t.Fatal("Open accepted an envelope with a tampered header")
	}
}

func TestOpenRejectsTamperedCiphertext(t *testing.T) {
	reg := algorithm.Default()
	key := testKey()
	env, _ := core.Seal(reg, algorithm.SuiteAES256GCM, key, testKeyID(), 1, []byte("secret"), nil)
	env[len(env)-1] ^= 0x01 // last byte is in the tag/ciphertext
	if _, _, err := core.Open(reg, key, env); err == nil {
		t.Fatal("Open accepted an envelope with tampered ciphertext")
	}
}

func TestOpenWrongKey(t *testing.T) {
	reg := algorithm.Default()
	env, _ := core.Seal(reg, algorithm.SuiteAES256GCM, testKey(), testKeyID(), 1, []byte("secret"), nil)
	wrong := bytes.Repeat([]byte{0x00}, 32)
	if _, _, err := core.Open(reg, wrong, env); err == nil {
		t.Fatal("Open succeeded with the wrong key")
	}
}

func TestSealRejectsUnusableSuite(t *testing.T) {
	// XChaCha20 is registered as under-review: not usable for new ops.
	reg := algorithm.Default()
	_, err := core.Seal(reg, algorithm.SuiteXChaCha20Poly1305, testKey(), testKeyID(), 1, []byte("x"), nil)
	if !errors.Is(err, core.ErrSuiteNotUsable) {
		t.Errorf("got %v, want ErrSuiteNotUsable", err)
	}
}

func TestSealRejectsUnknownSuite(t *testing.T) {
	reg := algorithm.Default()
	if _, err := core.Seal(reg, algorithm.SuiteID(0xFFFF), testKey(), testKeyID(), 1, []byte("x"), nil); !errors.Is(err, core.ErrUnknownSuite) {
		t.Errorf("got %v, want ErrUnknownSuite", err)
	}
}

func TestSealRejectsBadKeySize(t *testing.T) {
	reg := algorithm.Default()
	if _, err := core.Seal(reg, algorithm.SuiteAES256GCM, make([]byte, 16), testKeyID(), 1, []byte("x"), nil); !errors.Is(err, core.ErrKeySize) {
		t.Errorf("got %v, want ErrKeySize", err)
	}
}

func TestOpenRejectsDisabledSuite(t *testing.T) {
	// Seal under a working registry, then open under one where the suite has been
	// disabled: a revoked/disabled suite must not decrypt (fail-closed lifecycle).
	good := algorithm.Default()
	env, _ := core.Seal(good, algorithm.SuiteAES256GCM, testKey(), testKeyID(), 1, []byte("x"), nil)

	disabled := algorithm.NewRegistry()
	disabled.Register(algorithm.Suite{
		ID: algorithm.SuiteAES256GCM, Name: "AEAD-AES256GCM",
		State: algorithm.StateRevoked, KeySize: 32, NonceSize: 12, TagSize: 16,
	})
	if _, _, err := core.Open(disabled, testKey(), env); !errors.Is(err, core.ErrSuiteNotUsable) {
		t.Errorf("got %v, want ErrSuiteNotUsable", err)
	}
}
