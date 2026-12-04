// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

package core_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/Mastermegamind/kryptera/core"
	"github.com/Mastermegamind/kryptera/core/algorithm"
	"github.com/Mastermegamind/kryptera/core/provider"
	"github.com/Mastermegamind/kryptera/core/sign"
)

var allSigSuites = []algorithm.SuiteID{
	algorithm.SuiteMLDSA65,
	algorithm.SuiteEd25519,
	algorithm.SuiteHybridEd25519MLDSA65,
}

func signKeyID() [16]byte { return [16]byte{0x51, 0x47} }

func TestSignVerifyEmbeddedAllSuites(t *testing.T) {
	reg := algorithm.Default()
	msg := []byte("release v1.0.0 artifact digest")
	attrs := []byte("purpose=release-signing")

	for _, suite := range allSigSuites {
		priv, _ := sign.Generate(suite)
		blob, err := core.Sign(reg, priv, signKeyID(), 1, msg, attrs, false)
		if err != nil {
			t.Fatalf("suite %d Sign: %v", suite, err)
		}
		hdr, err := core.Verify(reg, priv.Public(), blob, nil)
		if err != nil {
			t.Fatalf("suite %d Verify: %v", suite, err)
		}
		if hdr.SuiteID != suite || hdr.KeyVersion != 1 || hdr.KeyID != signKeyID() {
			t.Errorf("suite %d: header fields not preserved: %+v", suite, hdr)
		}
		if !bytes.Equal(hdr.SignedAttrs, attrs) {
			t.Errorf("suite %d: signed_attrs not preserved", suite)
		}
	}
}

func TestSignVerifyDetached(t *testing.T) {
	reg := algorithm.Default()
	msg := []byte("detached payload")
	priv, _ := sign.Generate(algorithm.SuiteMLDSA65)

	blob, err := core.Sign(reg, priv, signKeyID(), 1, msg, nil, true)
	if err != nil {
		t.Fatalf("Sign detached: %v", err)
	}
	// Verifying without the message must be refused.
	if _, err := core.Verify(reg, priv.Public(), blob, nil); !errors.Is(err, core.ErrDetachedNoMessage) {
		t.Errorf("detached verify without message: got %v, want ErrDetachedNoMessage", err)
	}
	// With the correct message it verifies.
	if _, err := core.Verify(reg, priv.Public(), blob, msg); err != nil {
		t.Errorf("detached verify with message: %v", err)
	}
	// With the wrong message it fails.
	if _, err := core.Verify(reg, priv.Public(), blob, []byte("other")); err == nil {
		t.Error("detached verify accepted the wrong message")
	}
}

func TestVerifyRejectsTamperedMessage(t *testing.T) {
	reg := algorithm.Default()
	priv, _ := sign.Generate(algorithm.SuiteEd25519)
	blob, _ := core.Sign(reg, priv, signKeyID(), 1, []byte("original"), nil, false)
	// Flip a byte in the embedded message tail.
	blob[len(blob)-1] ^= 0x01
	if _, err := core.Verify(reg, priv.Public(), blob, nil); err == nil {
		t.Error("verified a signature over a tampered embedded message")
	}
}

func TestVerifyRejectsTamperedSuiteInHeader(t *testing.T) {
	// The suite id is part of the signed TBS (§5.1). Rewriting it in the header
	// must break verification (algorithm-substitution resistance).
	reg := algorithm.Default()
	priv, _ := sign.Generate(algorithm.SuiteMLDSA65)
	blob, _ := core.Sign(reg, priv, signKeyID(), 1, []byte("m"), nil, false)
	// suite_id is at offset 6..7 (magic4+type1+ver1).
	blob[7] = byte(algorithm.SuiteEd25519)
	// Verify with an ML-DSA key whose Suite() now mismatches the header -> mismatch,
	// and even if it matched, the TBS would differ.
	if _, err := core.Verify(reg, priv.Public(), blob, nil); err == nil {
		t.Error("verified despite a rewritten suite id in the header")
	}
}

func TestVerifySuiteKeyMismatch(t *testing.T) {
	reg := algorithm.Default()
	priv, _ := sign.Generate(algorithm.SuiteMLDSA65)
	blob, _ := core.Sign(reg, priv, signKeyID(), 1, []byte("m"), nil, false)
	// Verify with an Ed25519 key against an ML-DSA signature.
	edPub := mustGen(t, algorithm.SuiteEd25519).Public()
	if _, err := core.Verify(reg, edPub, blob, nil); !errors.Is(err, core.ErrSuiteKeyMismatch) {
		t.Errorf("got %v, want ErrSuiteKeyMismatch", err)
	}
}

func TestSignRejectsNonSignatureSuite(t *testing.T) {
	// A key whose suite is an AEAD suite cannot exist via sign.Generate, so build a
	// fake private key reporting an AEAD suite to exercise the guard.
	reg := algorithm.Default()
	fake := fakePriv{suite: algorithm.SuiteAES256GCM}
	if _, err := core.Sign(reg, fake, signKeyID(), 1, []byte("m"), nil, false); !errors.Is(err, core.ErrNotSignatureSuite) {
		t.Errorf("got %v, want ErrNotSignatureSuite", err)
	}
}

func TestSignRejectsUnknownSuite(t *testing.T) {
	reg := algorithm.Default()
	fake := fakePriv{suite: algorithm.SuiteID(0xFFFF)}
	if _, err := core.Sign(reg, fake, signKeyID(), 1, []byte("m"), nil, false); !errors.Is(err, core.ErrUnknownSuite) {
		t.Errorf("got %v, want ErrUnknownSuite", err)
	}
}

func TestVerifyRejectsRevokedSuite(t *testing.T) {
	// Sign under the default registry, then verify under one where the suite is
	// revoked: verification must fail closed.
	good := algorithm.Default()
	priv, _ := sign.Generate(algorithm.SuiteMLDSA65)
	blob, _ := core.Sign(good, priv, signKeyID(), 1, []byte("m"), nil, false)

	revoked := algorithm.NewRegistry()
	revoked.Register(algorithm.Suite{
		ID: algorithm.SuiteMLDSA65, Name: "SIG-MLDSA65",
		Category: algorithm.CategorySignature, State: algorithm.StateRevoked,
	})
	if _, err := core.Verify(revoked, priv.Public(), blob, nil); !errors.Is(err, core.ErrSuiteNotUsable) {
		t.Errorf("got %v, want ErrSuiteNotUsable", err)
	}
}

// The provider exposes the signing capability (docs/02 §2.1).
func TestProviderSigningCapability(t *testing.T) {
	reg := algorithm.Default()
	p := provider.Software()
	priv, err := p.GenerateSigner(algorithm.SuiteHybridEd25519MLDSA65)
	if err != nil {
		t.Fatalf("GenerateSigner: %v", err)
	}
	blob, err := core.Sign(reg, priv, signKeyID(), 1, []byte("via provider"), nil, false)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	// Rebuild the verifier from the provider using the public bytes.
	pub, err := p.VerifierFromBytes(algorithm.SuiteHybridEd25519MLDSA65, priv.Public().Bytes())
	if err != nil {
		t.Fatalf("VerifierFromBytes: %v", err)
	}
	if _, err := core.Verify(reg, pub, blob, nil); err != nil {
		t.Errorf("verify via provider-rebuilt key: %v", err)
	}
	// Capability advertised.
	found := false
	for _, s := range p.Capabilities().Sign {
		if s == algorithm.SuiteHybridEd25519MLDSA65 {
			found = true
		}
	}
	if !found {
		t.Error("provider does not advertise the hybrid signing capability")
	}
}

func mustGen(t *testing.T, suite algorithm.SuiteID) sign.PrivateKey {
	t.Helper()
	k, err := sign.Generate(suite)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return k
}

// fakePriv reports an arbitrary suite to exercise core.Sign's suite guards; its
// crypto is never reached in those tests.
type fakePriv struct{ suite algorithm.SuiteID }

func (f fakePriv) Suite() algorithm.SuiteID    { return f.suite }
func (f fakePriv) Sign([]byte) ([]byte, error) { return []byte{0}, nil }
func (f fakePriv) Public() sign.PublicKey      { return nil }
func (f fakePriv) Seed() []byte                { return nil }
