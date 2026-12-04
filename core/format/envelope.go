// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

// Package format implements the Kryptera self-describing, authenticated data
// format (KryptEnvelope v1) described in docs/02 §4.
//
// The entire header is intended to be bound as AEAD associated data by callers,
// which provides downgrade- and algorithm-confusion-resistance: tampering with
// the suite id, key id, nonce, or any other header field causes authentication
// to fail on open.
//
// Status: experimental, pre-independent-review. The wire layout and numeric
// identifiers are PROVISIONAL and will be frozen with test vectors (docs/02 §8).
package format

import (
	"encoding/binary"
	"errors"

	"github.com/Mastermegamind/kryptera/core/algorithm"
)

// Magic identifies a KryptEnvelope v1 object.
var Magic = [4]byte{'K', 'R', 'Y', '1'}

const (
	// TypeEnveloped is the object type for enveloped (AEAD-encrypted) data (docs/02 §4.1).
	TypeEnveloped uint8 = 1
	// TypeWrappedKey is the object type for a wrapped key (key-encryption) blob
	// (docs/03 §3). Its plaintext is lower-level key material (e.g. a DEK) sealed
	// under a wrapping key (KEK/OMK/RPK).
	TypeWrappedKey uint8 = 3
	// Version1 is the current format version.
	Version1 uint8 = 1

	// FlagAADExt (bit 3) marks that caller/context-supplied associated data is
	// present in the AADExt field (docs/02 §4.2 bitfield).
	FlagAADExt uint16 = 1 << 3

	// fixedHeaderPrefix is the size of the fixed portion of the header, up to
	// and including provider_id: magic(4)+type(1)+ver(1)+suite(2)+flags(2)+
	// key_id(16)+key_version(4)+provider_id(2) = 32 bytes.
	fixedHeaderPrefix = 32

	// MaxNonce is the largest nonce the single-byte nonce_len field can encode.
	MaxNonce = 255
	// MaxVarField is the largest length the uint16 length-prefixed fields support.
	MaxVarField = 65535
)

// Format errors.
var (
	ErrBadMagic           = errors.New("kryptera/format: bad magic")
	ErrUnsupportedVersion = errors.New("kryptera/format: unsupported format version")
	ErrUnsupportedType    = errors.New("kryptera/format: unsupported object type")
	ErrTruncated          = errors.New("kryptera/format: truncated input")
	ErrFieldTooLong       = errors.New("kryptera/format: field exceeds maximum length")
)

// Header is the authenticated header of a KryptEnvelope.
type Header struct {
	Type          uint8
	Version       uint8
	SuiteID       algorithm.SuiteID
	Flags         uint16
	KeyID         [16]byte
	KeyVersion    uint32
	ProviderID    uint16
	Nonce         []byte
	Encapsulation []byte // KEM ciphertext / wrapped-key material; empty for symmetric
	AADExt        []byte // optional caller-supplied associated context
}

// Marshal serializes the header. It returns ErrFieldTooLong if a variable field
// exceeds the limits its length prefix can encode.
func (h Header) Marshal() ([]byte, error) {
	if len(h.Nonce) > MaxNonce {
		return nil, ErrFieldTooLong
	}
	if len(h.Encapsulation) > MaxVarField || len(h.AADExt) > MaxVarField {
		return nil, ErrFieldTooLong
	}
	b := make([]byte, 0, fixedHeaderPrefix+1+len(h.Nonce)+2+len(h.Encapsulation)+2+len(h.AADExt))
	b = append(b, Magic[:]...)
	b = append(b, h.Type, h.Version)
	b = binary.BigEndian.AppendUint16(b, uint16(h.SuiteID))
	b = binary.BigEndian.AppendUint16(b, h.Flags)
	b = append(b, h.KeyID[:]...)
	b = binary.BigEndian.AppendUint32(b, h.KeyVersion)
	b = binary.BigEndian.AppendUint16(b, h.ProviderID)
	b = append(b, byte(len(h.Nonce)))
	b = append(b, h.Nonce...)
	b = binary.BigEndian.AppendUint16(b, uint16(len(h.Encapsulation)))
	b = append(b, h.Encapsulation...)
	b = binary.BigEndian.AppendUint16(b, uint16(len(h.AADExt)))
	b = append(b, h.AADExt...)
	return b, nil
}

// ParseHeader parses a header from the front of b. It returns the parsed header
// and the number of bytes consumed (the authenticated header bytes, suitable for
// use as AEAD associated data).
func ParseHeader(b []byte) (Header, int, error) {
	var h Header
	if len(b) < fixedHeaderPrefix {
		return h, 0, ErrTruncated
	}
	if [4]byte{b[0], b[1], b[2], b[3]} != Magic {
		return h, 0, ErrBadMagic
	}
	off := 4
	h.Type = b[off]
	off++
	h.Version = b[off]
	off++
	if h.Version != Version1 {
		return h, 0, ErrUnsupportedVersion
	}
	if h.Type != TypeEnveloped && h.Type != TypeWrappedKey {
		return h, 0, ErrUnsupportedType
	}
	h.SuiteID = algorithm.SuiteID(binary.BigEndian.Uint16(b[off:]))
	off += 2
	h.Flags = binary.BigEndian.Uint16(b[off:])
	off += 2
	copy(h.KeyID[:], b[off:off+16])
	off += 16
	h.KeyVersion = binary.BigEndian.Uint32(b[off:])
	off += 4
	h.ProviderID = binary.BigEndian.Uint16(b[off:])
	off += 2

	nonce, off, err := readVarByte(b, off)
	if err != nil {
		return h, 0, err
	}
	h.Nonce = nonce

	encaps, off, err := readVarU16(b, off)
	if err != nil {
		return h, 0, err
	}
	h.Encapsulation = encaps

	aadExt, off, err := readVarU16(b, off)
	if err != nil {
		return h, 0, err
	}
	h.AADExt = aadExt

	return h, off, nil
}

func readVarByte(b []byte, off int) ([]byte, int, error) {
	if len(b) < off+1 {
		return nil, 0, ErrTruncated
	}
	n := int(b[off])
	off++
	if len(b) < off+n {
		return nil, 0, ErrTruncated
	}
	v := append([]byte(nil), b[off:off+n]...)
	return v, off + n, nil
}

func readVarU16(b []byte, off int) ([]byte, int, error) {
	if len(b) < off+2 {
		return nil, 0, ErrTruncated
	}
	n := int(binary.BigEndian.Uint16(b[off:]))
	off += 2
	if len(b) < off+n {
		return nil, 0, ErrTruncated
	}
	v := append([]byte(nil), b[off:off+n]...)
	return v, off + n, nil
}

// Envelope is a parsed KryptEnvelope: a header plus the AEAD output
// (ciphertext concatenated with its authentication tag).
type Envelope struct {
	Header     Header
	Ciphertext []byte // AEAD sealed bytes (ciphertext || tag)
}

// Marshal serializes the envelope.
func (e Envelope) Marshal() ([]byte, error) {
	hb, err := e.Header.Marshal()
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(hb)+8+len(e.Ciphertext))
	out = append(out, hb...)
	out = binary.BigEndian.AppendUint64(out, uint64(len(e.Ciphertext)))
	out = append(out, e.Ciphertext...)
	return out, nil
}

// Parse parses an envelope from b. It also returns the raw authenticated header
// bytes, which must be used as the AEAD associated data when opening.
func Parse(b []byte) (Envelope, []byte, error) {
	var e Envelope
	h, hlen, err := ParseHeader(b)
	if err != nil {
		return e, nil, err
	}
	rest := b[hlen:]
	if len(rest) < 8 {
		return e, nil, ErrTruncated
	}
	clen := binary.BigEndian.Uint64(rest)
	rest = rest[8:]
	if uint64(len(rest)) < clen {
		return e, nil, ErrTruncated
	}
	e.Header = h
	e.Ciphertext = append([]byte(nil), rest[:clen]...)
	return e, b[:hlen], nil
}
