// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

// Package algorithm defines Kryptera's cryptographic suite identifiers, the
// algorithm lifecycle states, and the suite registry that drives crypto-agility.
//
// Status: experimental, pre-independent-review. Numeric suite identifiers are
// PROVISIONAL and will be fixed when the data-format specification (docs/02) is
// frozen with test vectors.
package algorithm

import "fmt"

// State is an algorithm/suite lifecycle state (see docs/02 §2.2, docs/decisions
// ADR-0003). It governs whether a suite may be used for new operations or only
// for decrypt/verify during migration.
type State uint8

const (
	StateExperimental State = iota // disabled in production by default
	StateUnderReview               // disabled in production by default
	StateApproved                  // usable for new operations
	StateRecommended               // preferred for new operations
	StateRestricted                // policy-gated
	StateDeprecated                // decrypt/verify only (migration)
	StateDisabled                  // not usable
	StateRevoked                   // hard stop: not usable, even for decrypt/verify
)

func (s State) String() string {
	switch s {
	case StateExperimental:
		return "experimental"
	case StateUnderReview:
		return "under-review"
	case StateApproved:
		return "approved"
	case StateRecommended:
		return "recommended"
	case StateRestricted:
		return "restricted"
	case StateDeprecated:
		return "deprecated"
	case StateDisabled:
		return "disabled"
	case StateRevoked:
		return "revoked"
	default:
		return fmt.Sprintf("State(%d)", uint8(s))
	}
}

// UsableForNewOps reports whether new encryption/signing operations may use an
// algorithm in this state. Experimental and under-review algorithms are disabled
// for new operations by default (docs/02 §2.2).
func (s State) UsableForNewOps() bool {
	return s == StateApproved || s == StateRecommended
}

// UsableForDecrypt reports whether decrypt/verify/unwrap operations may process
// an algorithm in this state. Deprecated algorithms remain usable for migration;
// disabled and revoked do not.
func (s State) UsableForDecrypt() bool {
	switch s {
	case StateDisabled, StateRevoked:
		return false
	default:
		return true
	}
}

// SuiteID is the stable, provider-independent identifier for a cryptographic
// suite as carried in the authenticated envelope/signature header.
type SuiteID uint16

// Provisional suite identifiers (docs/02 §2.3, §9 [OPEN] — not yet frozen).
const (
	SuiteUnknown           SuiteID = 0
	SuiteAES256GCM         SuiteID = 1
	SuiteXChaCha20Poly1305 SuiteID = 2 // reserved; not yet implemented

	// Signature suites (docs/02 §2.3). ML-DSA from the Go stdlib (crypto/mldsa,
	// Go 1.27+); Ed25519 for classical/interop; the hybrid requires BOTH to verify
	// (§2.4). SLH-DSA is intentionally absent: it needs an external, independently
	// reviewed provider (Under review, ADR-0005) and is not implemented.
	SuiteMLDSA65              SuiteID = 16 // SIG-MLDSA65 (default PQ signature)
	SuiteEd25519              SuiteID = 17 // SIG-ED25519 (classical/interop)
	SuiteHybridEd25519MLDSA65 SuiteID = 18 // SIG-HYBRID-ED25519-MLDSA65
)

// Category classifies what a suite is for, so a signature suite cannot be used on
// an encryption path or vice-versa.
type Category uint8

const (
	CategoryUnspecified Category = iota // zero value; invalid
	CategoryAEAD                        // authenticated encryption
	CategorySignature                   // digital signature
)

// Suite describes a vetted bundle of parameters for a cryptographic suite. The
// KeySize/NonceSize/TagSize fields apply to AEAD suites only and are zero for
// signature suites (whose key/signature sizes are fixed by the algorithm).
type Suite struct {
	ID        SuiteID
	Name      string
	Category  Category
	State     State
	KeySize   int // AEAD key length in bytes
	NonceSize int // AEAD nonce/IV length in bytes
	TagSize   int // AEAD authentication tag length in bytes
}

// Registry maps suite identifiers to their descriptors.
type Registry struct {
	suites map[SuiteID]Suite
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{suites: make(map[SuiteID]Suite)}
}

// Register adds or replaces a suite descriptor.
func (r *Registry) Register(s Suite) {
	r.suites[s.ID] = s
}

// Lookup returns the suite for id and whether it was found.
func (r *Registry) Lookup(id SuiteID) (Suite, bool) {
	s, ok := r.suites[id]
	return s, ok
}

// Default returns a registry preloaded with the MVP suites. AES-256-GCM is the
// approved default (ADR-0007); XChaCha20-Poly1305 is registered as under-review
// and is not yet implemented. For signatures, ML-DSA-65 and Ed25519 are approved
// and the Ed25519+ML-DSA-65 hybrid is recommended (docs/02 §2.3).
func Default() *Registry {
	r := NewRegistry()
	r.Register(Suite{ID: SuiteAES256GCM, Name: "AEAD-AES256GCM", Category: CategoryAEAD, State: StateApproved, KeySize: 32, NonceSize: 12, TagSize: 16})
	r.Register(Suite{ID: SuiteXChaCha20Poly1305, Name: "AEAD-XCHACHA20POLY1305", Category: CategoryAEAD, State: StateUnderReview, KeySize: 32, NonceSize: 24, TagSize: 16})
	r.Register(Suite{ID: SuiteMLDSA65, Name: "SIG-MLDSA65", Category: CategorySignature, State: StateApproved})
	r.Register(Suite{ID: SuiteEd25519, Name: "SIG-ED25519", Category: CategorySignature, State: StateApproved})
	r.Register(Suite{ID: SuiteHybridEd25519MLDSA65, Name: "SIG-HYBRID-ED25519-MLDSA65", Category: CategorySignature, State: StateRecommended})
	return r
}
