// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

package format

import (
	"bytes"
	"testing"

	"github.com/Mastermegamind/kryptera/core/algorithm"
)

func sampleSig(detached bool) Signature {
	flags := SigFlagHybrid
	if detached {
		flags |= SigFlagDetached
	}
	s := Signature{
		Header: SignatureHeader{
			Type:        SigTypeSignature,
			Version:     Version1,
			SuiteID:     algorithm.SuiteHybridEd25519MLDSA65,
			Flags:       flags,
			KeyID:       [16]byte{1, 2, 3, 4},
			KeyVersion:  9,
			SignedAttrs: []byte("purpose=release"),
		},
		Signature: bytes.Repeat([]byte{0xAB}, 200),
	}
	if !detached {
		s.Message = []byte("the signed message body")
	}
	return s
}

func TestSignatureRoundTripEmbedded(t *testing.T) {
	s := sampleSig(false)
	b, err := s.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	got, err := ParseSignature(b)
	if err != nil {
		t.Fatalf("ParseSignature: %v", err)
	}
	if got.Header.SuiteID != s.Header.SuiteID || got.Header.Flags != s.Header.Flags ||
		got.Header.KeyID != s.Header.KeyID || got.Header.KeyVersion != s.Header.KeyVersion {
		t.Errorf("header differs:\n got %+v\nwant %+v", got.Header, s.Header)
	}
	if !bytes.Equal(got.Header.SignedAttrs, s.Header.SignedAttrs) {
		t.Error("signed_attrs differ")
	}
	if !bytes.Equal(got.Signature, s.Signature) {
		t.Error("signature bytes differ")
	}
	if !bytes.Equal(got.Message, s.Message) {
		t.Errorf("embedded message differs: got %q want %q", got.Message, s.Message)
	}
}

func TestSignatureRoundTripDetached(t *testing.T) {
	s := sampleSig(true)
	b, _ := s.Marshal()
	got, err := ParseSignature(b)
	if err != nil {
		t.Fatalf("ParseSignature: %v", err)
	}
	if !got.Header.Detached() {
		t.Error("expected detached flag")
	}
	if got.Message != nil {
		t.Errorf("detached signature should carry no message, got %q", got.Message)
	}
}

func TestParseSignatureBadMagic(t *testing.T) {
	b, _ := sampleSig(false).Marshal()
	b[1] = 'X'
	if _, err := ParseSignature(b); err != ErrSigBadMagic {
		t.Errorf("got %v, want ErrSigBadMagic", err)
	}
}

func TestParseSignatureUnsupported(t *testing.T) {
	b, _ := sampleSig(false).Marshal()
	b[4] = 0xFF // type
	if _, err := ParseSignature(b); err != ErrSigUnsupportedType {
		t.Errorf("type: got %v, want ErrSigUnsupportedType", err)
	}
	b, _ = sampleSig(false).Marshal()
	b[5] = 0xFF // version
	if _, err := ParseSignature(b); err != ErrSigUnsupportedVersion {
		t.Errorf("version: got %v, want ErrSigUnsupportedVersion", err)
	}
}

func TestParseSignatureTruncated(t *testing.T) {
	b, _ := sampleSig(false).Marshal()
	for n := 0; n < len(b)-len(sampleSig(false).Message); n++ {
		if _, err := ParseSignature(b[:n]); err == nil {
			t.Errorf("ParseSignature(b[:%d]) succeeded on truncated input", n)
		}
	}
}

func TestSignatureTBSDeterministicAndBinding(t *testing.T) {
	kid := [16]byte{9, 9, 9}
	h := bytes.Repeat([]byte{0x01}, 64)
	a := SignatureTBS(algorithm.SuiteMLDSA65, kid, 1, []byte("attrs"), h)
	b := SignatureTBS(algorithm.SuiteMLDSA65, kid, 1, []byte("attrs"), h)
	if !bytes.Equal(a, b) {
		t.Error("TBS not deterministic")
	}
	// Changing the suite id changes the TBS (algorithm-substitution binding).
	if bytes.Equal(a, SignatureTBS(algorithm.SuiteEd25519, kid, 1, []byte("attrs"), h)) {
		t.Error("TBS does not bind suite id")
	}
	// Changing the key version changes the TBS.
	if bytes.Equal(a, SignatureTBS(algorithm.SuiteMLDSA65, kid, 2, []byte("attrs"), h)) {
		t.Error("TBS does not bind key version")
	}
}
