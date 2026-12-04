// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

// Package sign provides Kryptera's digital-signature primitives behind a small
// key abstraction, using the Go standard library only (docs/02 §2.3, §2.4). No
// novel cryptography and no custom signature combiner:
//
//   - SIG-MLDSA65  — ML-DSA-65 (FIPS 204) via crypto/mldsa (Go 1.27+).
//   - SIG-ED25519  — Ed25519 via crypto/ed25519 (classical/interop).
//   - SIG-HYBRID-ED25519-MLDSA65 — both of the above; BOTH component signatures
//     MUST verify (docs/02 §2.4). The hybrid signature and public key are a
//     length-prefixed concatenation of the two components (no custom combiner).
//
// SLH-DSA is intentionally not implemented here: it requires an external,
// independently reviewed provider (Under review, ADR-0005).
//
// These primitives sign exactly the bytes they are given; the KryptSignature
// format layer (package format, package core signing) constructs the canonical
// to-be-signed data that binds suite and key identity (docs/02 §5.1).
//
// Private-key Seed bytes are sensitive key material: callers wrap/seal and never
// persist or log them in plaintext.
//
// Status: EXPERIMENTAL, pre-independent-review. Not production-ready (ADR-0011).
package sign

import (
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/Mastermegamind/kryptera/core/algorithm"
)

// Errors returned by this package.
var (
	ErrUnsupportedSuite = errors.New("kryptera/sign: unsupported signature suite")
	ErrKeySize          = errors.New("kryptera/sign: invalid key/seed size")
	ErrVerify           = errors.New("kryptera/sign: signature verification failed")
	ErrMalformed        = errors.New("kryptera/sign: malformed hybrid encoding")
)

// mldsaParams is the fixed ML-DSA parameter set used by Kryptera's PQ signature
// suites.
func mldsaParams() mldsa.Parameters { return mldsa.MLDSA65() }

// IsHybrid reports whether suite is a hybrid (multi-component) signature suite.
func IsHybrid(suite algorithm.SuiteID) bool {
	return suite == algorithm.SuiteHybridEd25519MLDSA65
}

// PrivateKey produces signatures for one signature suite.
type PrivateKey interface {
	// Suite returns the signature suite this key belongs to.
	Suite() algorithm.SuiteID
	// Sign signs message and returns the signature.
	Sign(message []byte) ([]byte, error)
	// Public returns the matching public key.
	Public() PublicKey
	// Seed returns the private seed (sensitive; wrap before persisting).
	Seed() []byte
}

// PublicKey verifies signatures for one signature suite.
type PublicKey interface {
	// Suite returns the signature suite this key belongs to.
	Suite() algorithm.SuiteID
	// Verify returns nil iff signature is valid for message; ErrVerify otherwise.
	Verify(message, signature []byte) error
	// Bytes returns the encoded public key.
	Bytes() []byte
}

// Generate creates a fresh key pair for suite, using crypto/rand.
func Generate(suite algorithm.SuiteID) (PrivateKey, error) {
	switch suite {
	case algorithm.SuiteMLDSA65:
		sk, err := mldsa.GenerateKey(mldsaParams())
		if err != nil {
			return nil, err
		}
		return &mldsaPriv{sk: sk}, nil
	case algorithm.SuiteEd25519:
		_, sk, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, err
		}
		return &edPriv{sk: sk}, nil
	case algorithm.SuiteHybridEd25519MLDSA65:
		ed, err := Generate(algorithm.SuiteEd25519)
		if err != nil {
			return nil, err
		}
		ml, err := Generate(algorithm.SuiteMLDSA65)
		if err != nil {
			return nil, err
		}
		return &hybridPriv{ed: ed.(*edPriv), ml: ml.(*mldsaPriv)}, nil
	default:
		return nil, ErrUnsupportedSuite
	}
}

// PrivateFromSeed reconstructs a private key from its Seed bytes.
func PrivateFromSeed(suite algorithm.SuiteID, seed []byte) (PrivateKey, error) {
	switch suite {
	case algorithm.SuiteMLDSA65:
		if len(seed) != mldsa.PrivateKeySize {
			return nil, ErrKeySize
		}
		sk, err := mldsa.NewPrivateKey(mldsaParams(), seed)
		if err != nil {
			return nil, err
		}
		return &mldsaPriv{sk: sk}, nil
	case algorithm.SuiteEd25519:
		if len(seed) != ed25519.SeedSize {
			return nil, ErrKeySize
		}
		return &edPriv{sk: ed25519.NewKeyFromSeed(seed)}, nil
	case algorithm.SuiteHybridEd25519MLDSA65:
		if len(seed) != ed25519.SeedSize+mldsa.PrivateKeySize {
			return nil, ErrKeySize
		}
		ed, err := PrivateFromSeed(algorithm.SuiteEd25519, seed[:ed25519.SeedSize])
		if err != nil {
			return nil, err
		}
		ml, err := PrivateFromSeed(algorithm.SuiteMLDSA65, seed[ed25519.SeedSize:])
		if err != nil {
			return nil, err
		}
		return &hybridPriv{ed: ed.(*edPriv), ml: ml.(*mldsaPriv)}, nil
	default:
		return nil, ErrUnsupportedSuite
	}
}

// PublicFromBytes reconstructs a public key from its encoded Bytes.
func PublicFromBytes(suite algorithm.SuiteID, b []byte) (PublicKey, error) {
	switch suite {
	case algorithm.SuiteMLDSA65:
		pk, err := mldsa.NewPublicKey(mldsaParams(), b)
		if err != nil {
			return nil, err
		}
		return &mldsaPub{pk: pk}, nil
	case algorithm.SuiteEd25519:
		if len(b) != ed25519.PublicKeySize {
			return nil, ErrKeySize
		}
		return &edPub{pk: append(ed25519.PublicKey(nil), b...)}, nil
	case algorithm.SuiteHybridEd25519MLDSA65:
		edb, mlb, err := splitTwo(b)
		if err != nil {
			return nil, err
		}
		ed, err := PublicFromBytes(algorithm.SuiteEd25519, edb)
		if err != nil {
			return nil, err
		}
		ml, err := PublicFromBytes(algorithm.SuiteMLDSA65, mlb)
		if err != nil {
			return nil, err
		}
		return &hybridPub{ed: ed.(*edPub), ml: ml.(*mldsaPub)}, nil
	default:
		return nil, ErrUnsupportedSuite
	}
}

// ---- ML-DSA-65 ----

type mldsaPriv struct{ sk *mldsa.PrivateKey }

func (k *mldsaPriv) Suite() algorithm.SuiteID { return algorithm.SuiteMLDSA65 }
func (k *mldsaPriv) Seed() []byte             { return k.sk.Bytes() }
func (k *mldsaPriv) Public() PublicKey        { return &mldsaPub{pk: k.sk.PublicKey()} }
func (k *mldsaPriv) Sign(message []byte) ([]byte, error) {
	return k.sk.Sign(rand.Reader, message, &mldsa.Options{})
}

type mldsaPub struct{ pk *mldsa.PublicKey }

func (k *mldsaPub) Suite() algorithm.SuiteID { return algorithm.SuiteMLDSA65 }
func (k *mldsaPub) Bytes() []byte            { return k.pk.Bytes() }
func (k *mldsaPub) Verify(message, signature []byte) error {
	if err := mldsa.Verify(k.pk, message, signature, &mldsa.Options{}); err != nil {
		return ErrVerify
	}
	return nil
}

// ---- Ed25519 ----

type edPriv struct{ sk ed25519.PrivateKey }

func (k *edPriv) Suite() algorithm.SuiteID { return algorithm.SuiteEd25519 }
func (k *edPriv) Seed() []byte             { return k.sk.Seed() }
func (k *edPriv) Public() PublicKey {
	return &edPub{pk: append(ed25519.PublicKey(nil), k.sk.Public().(ed25519.PublicKey)...)}
}
func (k *edPriv) Sign(message []byte) ([]byte, error) {
	return ed25519.Sign(k.sk, message), nil
}

type edPub struct{ pk ed25519.PublicKey }

func (k *edPub) Suite() algorithm.SuiteID { return algorithm.SuiteEd25519 }
func (k *edPub) Bytes() []byte            { return append([]byte(nil), k.pk...) }
func (k *edPub) Verify(message, signature []byte) error {
	if len(signature) != ed25519.SignatureSize || !ed25519.Verify(k.pk, message, signature) {
		return ErrVerify
	}
	return nil
}

// ---- Hybrid (Ed25519 + ML-DSA-65); both components MUST verify ----

type hybridPriv struct {
	ed *edPriv
	ml *mldsaPriv
}

func (k *hybridPriv) Suite() algorithm.SuiteID { return algorithm.SuiteHybridEd25519MLDSA65 }
func (k *hybridPriv) Seed() []byte {
	return append(append([]byte(nil), k.ed.Seed()...), k.ml.Seed()...)
}
func (k *hybridPriv) Public() PublicKey {
	return &hybridPub{ed: k.ed.Public().(*edPub), ml: k.ml.Public().(*mldsaPub)}
}
func (k *hybridPriv) Sign(message []byte) ([]byte, error) {
	es, err := k.ed.Sign(message)
	if err != nil {
		return nil, err
	}
	ms, err := k.ml.Sign(message)
	if err != nil {
		return nil, err
	}
	return joinTwo(es, ms), nil
}

type hybridPub struct {
	ed *edPub
	ml *mldsaPub
}

func (k *hybridPub) Suite() algorithm.SuiteID { return algorithm.SuiteHybridEd25519MLDSA65 }
func (k *hybridPub) Bytes() []byte            { return joinTwo(k.ed.Bytes(), k.ml.Bytes()) }
func (k *hybridPub) Verify(message, signature []byte) error {
	es, ms, err := splitTwo(signature)
	if err != nil {
		return err
	}
	// Both component signatures MUST verify (docs/02 §2.4).
	if err := k.ed.Verify(message, es); err != nil {
		return ErrVerify
	}
	if err := k.ml.Verify(message, ms); err != nil {
		return ErrVerify
	}
	return nil
}

// joinTwo encodes two byte strings as u32(len a)|a|u32(len b)|b.
func joinTwo(a, b []byte) []byte {
	out := make([]byte, 0, 8+len(a)+len(b))
	out = binary.BigEndian.AppendUint32(out, uint32(len(a)))
	out = append(out, a...)
	out = binary.BigEndian.AppendUint32(out, uint32(len(b)))
	out = append(out, b...)
	return out
}

// splitTwo decodes exactly what joinTwo produced; trailing or short input fails.
func splitTwo(b []byte) (a, c []byte, err error) {
	if len(b) < 4 {
		return nil, nil, ErrMalformed
	}
	la := int(binary.BigEndian.Uint32(b))
	b = b[4:]
	if len(b) < la+4 {
		return nil, nil, ErrMalformed
	}
	a = b[:la]
	b = b[la:]
	lc := int(binary.BigEndian.Uint32(b))
	b = b[4:]
	if len(b) != lc {
		return nil, nil, fmt.Errorf("%w: trailing or short component", ErrMalformed)
	}
	return a, b, nil
}
