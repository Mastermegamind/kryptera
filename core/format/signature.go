// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

// KryptSignature v1 — the self-describing signature container (docs/02 §5).
//
// What is signed (docs/02 §5.1) is a canonical to-be-signed (TBS) encoding that
// binds the suite and key identity together with the message hash:
//
//	magic | type | format_ver | suite_id | key_id | key_version | signed_attrs | H(message)
//
// Binding the suite and key identity gives algorithm-substitution and
// key-substitution resistance (threat model §7.3, §7.5). Flags (detached /
// embedded, timestamp) are deliberately NOT part of the TBS: they do not change
// the signed meaning, so an embedded signature detaches without re-signing.
//
// Status: experimental, pre-independent-review. Layout and ids are PROVISIONAL.

package format

import (
	"encoding/binary"
	"errors"

	"github.com/Mastermegamind/kryptera/core/algorithm"
)

// SignatureMagic identifies a KryptSignature v1 object.
var SignatureMagic = [4]byte{'K', 'R', 'S', '1'}

const (
	// SigTypeSignature is the object type for a signature (docs/02 §5).
	SigTypeSignature uint8 = 2

	// Signature flags (docs/02 §5, bitfield).
	SigFlagDetached  uint16 = 1 << 0 // message is not embedded
	SigFlagHybrid    uint16 = 1 << 1 // multi-component (e.g. Ed25519+ML-DSA) signature
	SigFlagTimestamp uint16 = 1 << 2 // signed_attrs carries a trusted timestamp

	// sigFixedPrefix: magic(4)+type(1)+ver(1)+suite(2)+flags(2)+key_id(16)+
	// key_version(4) = 30 bytes.
	sigFixedPrefix = 30

	// MaxSignature bounds the uint32 signature length field defensively.
	MaxSignature = 1 << 24 // 16 MiB; far above any supported scheme
)

// Signature format errors.
var (
	ErrSigBadMagic           = errors.New("kryptera/format: bad signature magic")
	ErrSigUnsupportedType    = errors.New("kryptera/format: unsupported signature type")
	ErrSigUnsupportedVersion = errors.New("kryptera/format: unsupported signature version")
	ErrSigTruncated          = errors.New("kryptera/format: truncated signature")
	ErrSigFieldTooLong       = errors.New("kryptera/format: signature field exceeds maximum length")
)

// SignatureHeader is the authenticated header of a KryptSignature.
type SignatureHeader struct {
	Type        uint8
	Version     uint8
	SuiteID     algorithm.SuiteID
	Flags       uint16
	KeyID       [16]byte
	KeyVersion  uint32
	SignedAttrs []byte // canonical caller attributes (purpose/context/timestamp ref)
}

// Detached reports whether the signature is detached (message not embedded).
func (h SignatureHeader) Detached() bool { return h.Flags&SigFlagDetached != 0 }

// SignatureTBS builds the canonical to-be-signed bytes (docs/02 §5.1). msgHash is
// the suite hash of the message. Fixed-width fields plus a length-prefixed
// signed_attrs make the encoding unambiguous.
func SignatureTBS(suite algorithm.SuiteID, keyID [16]byte, keyVersion uint32, signedAttrs, msgHash []byte) []byte {
	b := make([]byte, 0, 4+1+1+2+16+4+2+len(signedAttrs)+len(msgHash))
	b = append(b, SignatureMagic[:]...)
	b = append(b, SigTypeSignature, Version1)
	b = binary.BigEndian.AppendUint16(b, uint16(suite))
	b = append(b, keyID[:]...)
	b = binary.BigEndian.AppendUint32(b, keyVersion)
	b = binary.BigEndian.AppendUint16(b, uint16(len(signedAttrs)))
	b = append(b, signedAttrs...)
	b = append(b, msgHash...)
	return b
}

// Signature is a parsed KryptSignature: header, signature bytes, and the message
// (empty when detached).
type Signature struct {
	Header    SignatureHeader
	Signature []byte
	Message   []byte
}

// Marshal serializes the signature object.
func (s Signature) Marshal() ([]byte, error) {
	if len(s.Header.SignedAttrs) > MaxVarField {
		return nil, ErrSigFieldTooLong
	}
	if len(s.Signature) > MaxSignature {
		return nil, ErrSigFieldTooLong
	}
	b := make([]byte, 0, sigFixedPrefix+2+len(s.Header.SignedAttrs)+4+len(s.Signature)+len(s.Message))
	b = append(b, SignatureMagic[:]...)
	b = append(b, SigTypeSignature, Version1)
	b = binary.BigEndian.AppendUint16(b, uint16(s.Header.SuiteID))
	b = binary.BigEndian.AppendUint16(b, s.Header.Flags)
	b = append(b, s.Header.KeyID[:]...)
	b = binary.BigEndian.AppendUint32(b, s.Header.KeyVersion)
	b = binary.BigEndian.AppendUint16(b, uint16(len(s.Header.SignedAttrs)))
	b = append(b, s.Header.SignedAttrs...)
	b = binary.BigEndian.AppendUint32(b, uint32(len(s.Signature)))
	b = append(b, s.Signature...)
	if !s.Header.Detached() {
		b = append(b, s.Message...)
	}
	return b, nil
}

// ParseSignature parses a KryptSignature from b. When embedded, Message is the
// trailing bytes after the signature; when detached, Message is nil.
func ParseSignature(b []byte) (Signature, error) {
	var s Signature
	if len(b) < sigFixedPrefix {
		return s, ErrSigTruncated
	}
	if [4]byte{b[0], b[1], b[2], b[3]} != SignatureMagic {
		return s, ErrSigBadMagic
	}
	off := 4
	s.Header.Type = b[off]
	off++
	s.Header.Version = b[off]
	off++
	if s.Header.Version != Version1 {
		return s, ErrSigUnsupportedVersion
	}
	if s.Header.Type != SigTypeSignature {
		return s, ErrSigUnsupportedType
	}
	s.Header.SuiteID = algorithm.SuiteID(binary.BigEndian.Uint16(b[off:]))
	off += 2
	s.Header.Flags = binary.BigEndian.Uint16(b[off:])
	off += 2
	copy(s.Header.KeyID[:], b[off:off+16])
	off += 16
	s.Header.KeyVersion = binary.BigEndian.Uint32(b[off:])
	off += 4

	attrs, off, err := readVarU16(b, off)
	if err != nil {
		return s, ErrSigTruncated
	}
	s.Header.SignedAttrs = attrs

	if len(b) < off+4 {
		return s, ErrSigTruncated
	}
	sigLen := int(binary.BigEndian.Uint32(b[off:]))
	off += 4
	if sigLen > MaxSignature {
		return s, ErrSigFieldTooLong
	}
	if len(b) < off+sigLen {
		return s, ErrSigTruncated
	}
	s.Signature = append([]byte(nil), b[off:off+sigLen]...)
	off += sigLen

	if !s.Header.Detached() {
		s.Message = append([]byte(nil), b[off:]...)
	}
	return s, nil
}
