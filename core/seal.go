// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

// Package core provides Kryptera's high-level, secure-by-default authenticated
// encryption built on the crypto-agile, self-describing envelope format.
//
// The entire envelope header is bound as AEAD associated data, so tampering with
// the suite id, key id, nonce, or any other header field causes Open to fail
// (downgrade- and confusion-resistance; see docs/02 §4.3).
//
// Status: EXPERIMENTAL, pre-independent-review. Not production-ready. Security-
// critical code must not be relied upon before the independent review required by
// ADR-0011. Numeric suite identifiers and the wire format are PROVISIONAL.
package core

import (
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/Mastermegamind/kryptera/core/aead"
	"github.com/Mastermegamind/kryptera/core/algorithm"
	"github.com/Mastermegamind/kryptera/core/format"
)

// FlagAADExt marks that caller-supplied associated data is present (docs/02 §4.2).
const FlagAADExt uint16 = 1 << 3

// Errors returned by Seal/Open.
var (
	ErrUnknownSuite   = errors.New("kryptera: unknown suite")
	ErrSuiteNotUsable = errors.New("kryptera: suite not usable for this operation")
	ErrKeySize        = errors.New("kryptera: invalid key size for suite")
)

// Seal encrypts plaintext under key using the suite identified by suiteID and
// returns a marshaled KryptEnvelope. keyID/keyVersion identify the key for later
// rotation and audit; aadExt is optional caller context bound into the envelope.
//
// A fresh random nonce is generated with crypto/rand. The caller never supplies
// nonces, which structurally prevents nonce reuse at this layer (docs/02 §4.4).
func Seal(reg *algorithm.Registry, suiteID algorithm.SuiteID, key []byte, keyID [16]byte, keyVersion uint32, plaintext, aadExt []byte) ([]byte, error) {
	suite, ok := reg.Lookup(suiteID)
	if !ok {
		return nil, ErrUnknownSuite
	}
	if !suite.State.UsableForNewOps() {
		return nil, fmt.Errorf("%w: suite %s is %s", ErrSuiteNotUsable, suite.Name, suite.State)
	}
	if len(key) != suite.KeySize {
		return nil, ErrKeySize
	}

	a, err := newAEAD(suiteID, key)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, suite.NonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	h := format.Header{
		Type:       format.TypeEnveloped,
		Version:    format.Version1,
		SuiteID:    suiteID,
		KeyID:      keyID,
		KeyVersion: keyVersion,
		Nonce:      nonce,
		AADExt:     aadExt,
	}
	if len(aadExt) != 0 {
		h.Flags |= FlagAADExt
	}

	headerBytes, err := h.Marshal()
	if err != nil {
		return nil, err
	}
	ciphertext, err := a.Seal(nonce, plaintext, headerBytes)
	if err != nil {
		return nil, err
	}
	return format.Envelope{Header: h, Ciphertext: ciphertext}.Marshal()
}

// Open parses and decrypts a marshaled KryptEnvelope using key. It returns the
// plaintext and the parsed header. Authentication (including the whole header)
// is verified before any plaintext is returned.
func Open(reg *algorithm.Registry, key []byte, envelope []byte) ([]byte, format.Header, error) {
	env, headerBytes, err := format.Parse(envelope)
	if err != nil {
		return nil, format.Header{}, err
	}
	suite, ok := reg.Lookup(env.Header.SuiteID)
	if !ok {
		return nil, env.Header, ErrUnknownSuite
	}
	if !suite.State.UsableForDecrypt() {
		return nil, env.Header, fmt.Errorf("%w: suite %s is %s", ErrSuiteNotUsable, suite.Name, suite.State)
	}
	if len(key) != suite.KeySize {
		return nil, env.Header, ErrKeySize
	}

	a, err := newAEAD(env.Header.SuiteID, key)
	if err != nil {
		return nil, env.Header, err
	}
	plaintext, err := a.Open(env.Header.Nonce, env.Ciphertext, headerBytes)
	if err != nil {
		return nil, env.Header, err
	}
	return plaintext, env.Header, nil
}

// newAEAD constructs the AEAD for a suite. Only implemented suites are wired;
// registered-but-unimplemented suites (e.g. XChaCha20-Poly1305) return an error.
func newAEAD(id algorithm.SuiteID, key []byte) (aead.AEAD, error) {
	switch id {
	case algorithm.SuiteAES256GCM:
		return aead.NewAES256GCM(key)
	default:
		return nil, fmt.Errorf("%w: suite %d not implemented", ErrSuiteNotUsable, id)
	}
}
