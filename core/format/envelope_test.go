// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

package format

import (
	"bytes"
	"testing"

	"github.com/Mastermegamind/kryptera/core/algorithm"
)

func sampleHeader() Header {
	return Header{
		Type:          TypeEnveloped,
		Version:       Version1,
		SuiteID:       algorithm.SuiteAES256GCM,
		Flags:         0x0102,
		KeyID:         [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
		KeyVersion:    7,
		ProviderID:    42,
		Nonce:         []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
		Encapsulation: []byte("encaps"),
		AADExt:        []byte("context"),
	}
}

func TestHeaderRoundTrip(t *testing.T) {
	h := sampleHeader()
	b, err := h.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	got, n, err := ParseHeader(b)
	if err != nil {
		t.Fatalf("ParseHeader: %v", err)
	}
	if n != len(b) {
		t.Errorf("consumed %d bytes, header is %d", n, len(b))
	}
	if got.Type != h.Type || got.Version != h.Version || got.SuiteID != h.SuiteID ||
		got.Flags != h.Flags || got.KeyID != h.KeyID || got.KeyVersion != h.KeyVersion ||
		got.ProviderID != h.ProviderID {
		t.Errorf("fixed fields differ:\n got %+v\nwant %+v", got, h)
	}
	if !bytes.Equal(got.Nonce, h.Nonce) || !bytes.Equal(got.Encapsulation, h.Encapsulation) ||
		!bytes.Equal(got.AADExt, h.AADExt) {
		t.Errorf("variable fields differ:\n got %+v\nwant %+v", got, h)
	}
}

func TestEnvelopeRoundTrip(t *testing.T) {
	e := Envelope{Header: sampleHeader(), Ciphertext: []byte("sealed-bytes-with-tag")}
	b, err := e.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	got, hdrBytes, err := Parse(b)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !bytes.Equal(got.Ciphertext, e.Ciphertext) {
		t.Errorf("ciphertext differs: got %q want %q", got.Ciphertext, e.Ciphertext)
	}
	// The returned header bytes must be exactly the marshaled header (the AAD).
	wantHdr, _ := e.Header.Marshal()
	if !bytes.Equal(hdrBytes, wantHdr) {
		t.Errorf("returned header bytes are not the marshaled header")
	}
	if !bytes.Equal(b[:len(hdrBytes)], hdrBytes) {
		t.Errorf("header bytes are not a prefix of the envelope")
	}
}

func TestParseHeaderBadMagic(t *testing.T) {
	b, _ := sampleHeader().Marshal()
	b[0] = 'X'
	if _, _, err := ParseHeader(b); err != ErrBadMagic {
		t.Errorf("got %v, want ErrBadMagic", err)
	}
}

func TestParseHeaderUnsupportedVersion(t *testing.T) {
	b, _ := sampleHeader().Marshal()
	b[5] = 0xFF // version byte
	if _, _, err := ParseHeader(b); err != ErrUnsupportedVersion {
		t.Errorf("got %v, want ErrUnsupportedVersion", err)
	}
}

func TestParseHeaderUnsupportedType(t *testing.T) {
	b, _ := sampleHeader().Marshal()
	b[4] = 0xFF // type byte
	if _, _, err := ParseHeader(b); err != ErrUnsupportedType {
		t.Errorf("got %v, want ErrUnsupportedType", err)
	}
}

func TestParseTruncated(t *testing.T) {
	b, _ := Envelope{Header: sampleHeader(), Ciphertext: []byte("ct")}.Marshal()
	for n := 0; n < len(b); n++ {
		if _, _, err := Parse(b[:n]); err == nil {
			t.Errorf("Parse(b[:%d]) succeeded on truncated input", n)
		}
	}
}

func TestMarshalFieldTooLong(t *testing.T) {
	h := sampleHeader()
	h.Nonce = make([]byte, MaxNonce+1)
	if _, err := h.Marshal(); err != ErrFieldTooLong {
		t.Errorf("oversize nonce: got %v, want ErrFieldTooLong", err)
	}
	h = sampleHeader()
	h.AADExt = make([]byte, MaxVarField+1)
	if _, err := h.Marshal(); err != ErrFieldTooLong {
		t.Errorf("oversize aad: got %v, want ErrFieldTooLong", err)
	}
}
