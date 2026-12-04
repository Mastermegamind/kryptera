// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

// Package provider defines the Kryptera cryptographic provider abstraction
// (docs/02 §2.1, ADR-0005). A Provider exposes capabilities rather than
// hard-coded algorithms, so the engine stays crypto-agile and the same object
// can be interpreted across providers (algorithm identity is provider-
// independent).
//
// The default is the SoftwareProvider, backed by the Go standard library. Future
// providers (TPM/PKCS#11/HSM/cloud-KMS, and an external SLH-DSA signer) implement
// the same interface. Only capabilities needed by the current slice (AEAD and the
// RNG) are wired; KEM/Sign/Hash/KDF are reserved for later slices.
//
// Status: experimental, pre-independent-review.
package provider

import (
	"crypto/rand"
	"errors"
	"io"

	"github.com/Mastermegamind/kryptera/core/aead"
	"github.com/Mastermegamind/kryptera/core/algorithm"
	"github.com/Mastermegamind/kryptera/core/sign"
)

// ErrUnsupportedSuite is returned when a provider is asked for a suite it does
// not implement.
var ErrUnsupportedSuite = errors.New("kryptera/provider: suite not supported by provider")

// Capabilities advertises what a provider can do. Slices list the suite/algorithm
// identifiers the provider supports in each category. KEM, Hash and KDF are
// reserved for later slices and are empty for now.
type Capabilities struct {
	AEAD []algorithm.SuiteID
	Sign []algorithm.SuiteID
}

// Provider is the pluggable cryptographic backend (docs/02 §2.1). RandomReader
// MUST return a cryptographically secure source (crypto/rand); math/rand is
// banned for cryptographic use [NORMATIVE].
type Provider interface {
	// Name is a short human-readable identifier (e.g. "software").
	Name() string
	// ID is the provider_id bound in envelope metadata; 0 means portable/
	// unspecified (docs/02 §4.1). Algorithm identity remains provider-independent.
	ID() uint16
	// Capabilities reports the suites/algorithms this provider supports.
	Capabilities() Capabilities
	// AEAD constructs an AEAD for the given suite and key, or ErrUnsupportedSuite.
	AEAD(suite algorithm.SuiteID, key []byte) (aead.AEAD, error)
	// GenerateSigner creates a fresh signing key pair for a signature suite.
	GenerateSigner(suite algorithm.SuiteID) (sign.PrivateKey, error)
	// SignerFromSeed reconstructs a signing key from its seed.
	SignerFromSeed(suite algorithm.SuiteID, seed []byte) (sign.PrivateKey, error)
	// VerifierFromBytes reconstructs a verifying key from its encoded bytes.
	VerifierFromBytes(suite algorithm.SuiteID, publicKey []byte) (sign.PublicKey, error)
	// RandomReader returns the provider's CSPRNG.
	RandomReader() io.Reader
}

// software is the default standard-library provider. It holds no state.
type software struct{}

// Software returns the default stdlib-backed provider (docs/02 §2.1, ADR-0005).
func Software() Provider { return software{} }

func (software) Name() string { return "software" }

// ID reports 0: stdlib crypto is portable, so objects it produces carry no
// provider binding (docs/02 §4.1).
func (software) ID() uint16 { return 0 }

func (software) Capabilities() Capabilities {
	return Capabilities{
		AEAD: []algorithm.SuiteID{algorithm.SuiteAES256GCM},
		Sign: []algorithm.SuiteID{
			algorithm.SuiteMLDSA65,
			algorithm.SuiteEd25519,
			algorithm.SuiteHybridEd25519MLDSA65,
		},
	}
}

func (software) AEAD(suite algorithm.SuiteID, key []byte) (aead.AEAD, error) {
	switch suite {
	case algorithm.SuiteAES256GCM:
		return aead.NewAES256GCM(key)
	default:
		return nil, ErrUnsupportedSuite
	}
}

func (software) GenerateSigner(suite algorithm.SuiteID) (sign.PrivateKey, error) {
	return sign.Generate(suite)
}

func (software) SignerFromSeed(suite algorithm.SuiteID, seed []byte) (sign.PrivateKey, error) {
	return sign.PrivateFromSeed(suite, seed)
}

func (software) VerifierFromBytes(suite algorithm.SuiteID, publicKey []byte) (sign.PublicKey, error) {
	return sign.PublicFromBytes(suite, publicKey)
}

func (software) RandomReader() io.Reader { return rand.Reader }

// defaultProvider is the process-wide default. It is the software provider.
var defaultProvider Provider = software{}

// Default returns the process-wide default provider.
func Default() Provider { return defaultProvider }
