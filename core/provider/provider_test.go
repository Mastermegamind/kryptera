// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

package provider

import (
	"bytes"
	"testing"

	"github.com/Mastermegamind/kryptera/core/algorithm"
)

func TestSoftwareProviderIdentity(t *testing.T) {
	p := Software()
	if p.Name() != "software" {
		t.Errorf("Name = %q, want software", p.Name())
	}
	if p.ID() != 0 {
		t.Errorf("ID = %d, want 0 (portable)", p.ID())
	}
	if Default() == nil {
		t.Fatal("Default() is nil")
	}
}

func TestSoftwareProviderCapabilities(t *testing.T) {
	caps := Software().Capabilities()
	found := false
	for _, id := range caps.AEAD {
		if id == algorithm.SuiteAES256GCM {
			found = true
		}
	}
	if !found {
		t.Errorf("AEAD capabilities %v missing AES-256-GCM", caps.AEAD)
	}
}

func TestSoftwareProviderAEAD(t *testing.T) {
	p := Software()
	key := bytes.Repeat([]byte{0x7}, 32)
	a, err := p.AEAD(algorithm.SuiteAES256GCM, key)
	if err != nil {
		t.Fatalf("AEAD: %v", err)
	}
	nonce := make([]byte, a.NonceSize())
	ct, err := a.Seal(nonce, []byte("hi"), nil)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	got, err := a.Open(nonce, ct, nil)
	if err != nil || !bytes.Equal(got, []byte("hi")) {
		t.Fatalf("round-trip failed: got %q err %v", got, err)
	}
}

func TestSoftwareProviderUnsupportedSuite(t *testing.T) {
	if _, err := Software().AEAD(algorithm.SuiteXChaCha20Poly1305, make([]byte, 32)); err != ErrUnsupportedSuite {
		t.Errorf("got %v, want ErrUnsupportedSuite", err)
	}
}

func TestSoftwareProviderSigning(t *testing.T) {
	p := Software()
	if len(p.Capabilities().Sign) == 0 {
		t.Fatal("no signing capabilities advertised")
	}
	priv, err := p.GenerateSigner(algorithm.SuiteMLDSA65)
	if err != nil {
		t.Fatalf("GenerateSigner: %v", err)
	}
	// SignerFromSeed reconstructs an equivalent key.
	priv2, err := p.SignerFromSeed(algorithm.SuiteMLDSA65, priv.Seed())
	if err != nil {
		t.Fatalf("SignerFromSeed: %v", err)
	}
	msg := []byte("provider signing")
	sig, _ := priv2.Sign(msg)
	pub, err := p.VerifierFromBytes(algorithm.SuiteMLDSA65, priv.Public().Bytes())
	if err != nil {
		t.Fatalf("VerifierFromBytes: %v", err)
	}
	if err := pub.Verify(msg, sig); err != nil {
		t.Errorf("verify key reconstructed via provider: %v", err)
	}
}

func TestSoftwareProviderRandomReader(t *testing.T) {
	p := Software()
	a := make([]byte, 32)
	b := make([]byte, 32)
	if _, err := p.RandomReader().Read(a); err != nil {
		t.Fatalf("Read a: %v", err)
	}
	if _, err := p.RandomReader().Read(b); err != nil {
		t.Fatalf("Read b: %v", err)
	}
	if bytes.Equal(a, b) {
		t.Error("two reads returned identical bytes (not random?)")
	}
}
