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
// suite as carried in the authenticated envelope header.
type SuiteID uint16

// Provisional suite identifiers (docs/02 §2.3, §9 [OPEN] — not yet frozen).
const (
	SuiteUnknown           SuiteID = 0
	SuiteAES256GCM         SuiteID = 1
	SuiteXChaCha20Poly1305 SuiteID = 2 // reserved; not yet implemented
)

// Suite describes a vetted bundle of parameters for an authenticated-encryption
// suite.
type Suite struct {
	ID        SuiteID
	Name      string
	State     State
	KeySize   int // key length in bytes
	NonceSize int // nonce/IV length in bytes
	TagSize   int // authentication tag length in bytes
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
// and is not yet implemented.
func Default() *Registry {
	r := NewRegistry()
	r.Register(Suite{ID: SuiteAES256GCM, Name: "AEAD-AES256GCM", State: StateApproved, KeySize: 32, NonceSize: 12, TagSize: 16})
	r.Register(Suite{ID: SuiteXChaCha20Poly1305, Name: "AEAD-XCHACHA20POLY1305", State: StateUnderReview, KeySize: 32, NonceSize: 24, TagSize: 16})
	return r
}
