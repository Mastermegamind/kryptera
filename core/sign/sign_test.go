// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

package sign_test

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/Mastermegamind/kryptera/core/algorithm"
	"github.com/Mastermegamind/kryptera/core/sign"
)

var sigSuites = []algorithm.SuiteID{
	algorithm.SuiteMLDSA65,
	algorithm.SuiteEd25519,
	algorithm.SuiteHybridEd25519MLDSA65,
}

func TestSignVerifyRoundTripAllSuites(t *testing.T) {
	msg := []byte("Cryptography for a New Era")
	for _, suite := range sigSuites {
		priv, err := sign.Generate(suite)
		if err != nil {
			t.Fatalf("suite %d Generate: %v", suite, err)
		}
		if priv.Suite() != suite {
			t.Errorf("priv.Suite()=%d want %d", priv.Suite(), suite)
		}
		sig, err := priv.Sign(msg)
		if err != nil {
			t.Fatalf("suite %d Sign: %v", suite, err)
		}
		pub := priv.Public()
		if err := pub.Verify(msg, sig); err != nil {
			t.Errorf("suite %d Verify valid: %v", suite, err)
		}
		if err := pub.Verify([]byte("tampered"), sig); err == nil {
			t.Errorf("suite %d verified a tampered message", suite)
		}
	}
}

func TestSeedAndPublicRoundTrip(t *testing.T) {
	msg := []byte("seed roundtrip")
	for _, suite := range sigSuites {
		priv, _ := sign.Generate(suite)
		sig, _ := priv.Sign(msg)

		// Reconstruct the private key from its seed; it must verify the same sig.
		priv2, err := sign.PrivateFromSeed(suite, priv.Seed())
		if err != nil {
			t.Fatalf("suite %d PrivateFromSeed: %v", suite, err)
		}
		if err := priv2.Public().Verify(msg, sig); err != nil {
			t.Errorf("suite %d: key from seed could not verify original sig: %v", suite, err)
		}

		// Reconstruct the public key from bytes.
		pub2, err := sign.PublicFromBytes(suite, priv.Public().Bytes())
		if err != nil {
			t.Fatalf("suite %d PublicFromBytes: %v", suite, err)
		}
		if err := pub2.Verify(msg, sig); err != nil {
			t.Errorf("suite %d: public key from bytes could not verify: %v", suite, err)
		}
	}
}

func TestTamperedSignatureFails(t *testing.T) {
	msg := []byte("tamper the sig")
	for _, suite := range sigSuites {
		priv, _ := sign.Generate(suite)
		sig, _ := priv.Sign(msg)
		pub := priv.Public()
		bad := append([]byte(nil), sig...)
		bad[len(bad)/2] ^= 0x01
		if err := pub.Verify(msg, bad); err == nil {
			t.Errorf("suite %d verified a tampered signature", suite)
		}
	}
}

func TestWrongKeyFails(t *testing.T) {
	msg := []byte("wrong key")
	for _, suite := range sigSuites {
		a, _ := sign.Generate(suite)
		b, _ := sign.Generate(suite)
		sig, _ := a.Sign(msg)
		if err := b.Public().Verify(msg, sig); err == nil {
			t.Errorf("suite %d verified under a different key", suite)
		}
	}
}

// Hybrid requires BOTH components to verify (docs/02 §2.4). Corrupting either
// component alone must fail verification.
func TestHybridRequiresBothComponents(t *testing.T) {
	msg := []byte("both must verify")
	priv, _ := sign.Generate(algorithm.SuiteHybridEd25519MLDSA65)
	pub := priv.Public()
	sig, _ := priv.Sign(msg)

	// The hybrid signature is u32(len)|ed25519-sig|u32(len)|mldsa-sig.
	edLen := int(binary.BigEndian.Uint32(sig[:4]))

	// Corrupt a byte inside the Ed25519 component (right after its length prefix).
	corruptEd := append([]byte(nil), sig...)
	corruptEd[4] ^= 0x01
	if err := pub.Verify(msg, corruptEd); err == nil {
		t.Error("hybrid verified with a corrupt Ed25519 component")
	}

	// Corrupt a byte inside the ML-DSA component (after ed component + its len).
	mldsaStart := 4 + edLen + 4
	corruptML := append([]byte(nil), sig...)
	corruptML[mldsaStart] ^= 0x01
	if err := pub.Verify(msg, corruptML); err == nil {
		t.Error("hybrid verified with a corrupt ML-DSA component")
	}

	// Sanity: the untouched signature still verifies.
	if err := pub.Verify(msg, sig); err != nil {
		t.Errorf("valid hybrid signature failed: %v", err)
	}
}

func TestHybridSeedIsConcatenation(t *testing.T) {
	priv, _ := sign.Generate(algorithm.SuiteHybridEd25519MLDSA65)
	seed := priv.Seed()
	if len(seed) != 32+32 {
		t.Fatalf("hybrid seed len = %d, want 64", len(seed))
	}
	// A truncated seed must be rejected.
	if _, err := sign.PrivateFromSeed(algorithm.SuiteHybridEd25519MLDSA65, seed[:63]); err != sign.ErrKeySize {
		t.Errorf("short hybrid seed: got %v, want ErrKeySize", err)
	}
}

func TestUnsupportedSuite(t *testing.T) {
	if _, err := sign.Generate(algorithm.SuiteAES256GCM); err != sign.ErrUnsupportedSuite {
		t.Errorf("Generate(AEAD suite): got %v, want ErrUnsupportedSuite", err)
	}
	if _, err := sign.PublicFromBytes(algorithm.SuiteAES256GCM, nil); err != sign.ErrUnsupportedSuite {
		t.Errorf("PublicFromBytes(AEAD suite): got %v, want ErrUnsupportedSuite", err)
	}
}

func TestBadSeedSizes(t *testing.T) {
	for _, suite := range sigSuites {
		if _, err := sign.PrivateFromSeed(suite, []byte{1, 2, 3}); err != sign.ErrKeySize {
			t.Errorf("suite %d short seed: got %v, want ErrKeySize", suite, err)
		}
	}
}

func TestHybridMalformedEncodingRejected(t *testing.T) {
	// Truncated / malformed hybrid public-key bytes must be rejected, not panic.
	for _, b := range [][]byte{
		nil,
		{0x00},
		{0x00, 0x00, 0x00, 0x05, 0x01}, // claims 5-byte first component, only 1 present
	} {
		if _, err := sign.PublicFromBytes(algorithm.SuiteHybridEd25519MLDSA65, b); err != sign.ErrMalformed && err != sign.ErrKeySize {
			t.Errorf("PublicFromBytes(%x): got %v, want ErrMalformed/ErrKeySize", b, err)
		}
	}
	// A valid hybrid signature with trailing garbage must fail to split.
	priv, _ := sign.Generate(algorithm.SuiteHybridEd25519MLDSA65)
	sig, _ := priv.Sign([]byte("m"))
	if err := priv.Public().Verify([]byte("m"), append(sig, 0xFF)); err == nil {
		t.Error("hybrid verified a signature with trailing bytes")
	}
}

func TestPublicBytesStable(t *testing.T) {
	// Bytes() must be deterministic for the same key.
	for _, suite := range sigSuites {
		priv, _ := sign.Generate(suite)
		b1 := priv.Public().Bytes()
		b2 := priv.Public().Bytes()
		if !bytes.Equal(b1, b2) {
			t.Errorf("suite %d: Public().Bytes() not stable", suite)
		}
	}
}
