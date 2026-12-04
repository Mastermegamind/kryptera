// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

// Package aead provides Kryptera's authenticated-encryption primitives.
//
// Implementations wrap vetted standard-library primitives only; Kryptera does
// not implement novel cryptography (AGENTS.md §3). AES-256-GCM is backed by
// crypto/aes + crypto/cipher.
//
// Status: experimental, pre-independent-review.
package aead

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
)

// Errors returned by AEAD implementations.
var (
	ErrKeySize   = errors.New("kryptera/aead: invalid key size")
	ErrNonceSize = errors.New("kryptera/aead: invalid nonce size")
	ErrOpen      = errors.New("kryptera/aead: authentication failed")
)

// AEAD is the authenticated-encryption-with-associated-data interface Kryptera
// providers implement.
type AEAD interface {
	// Seal encrypts and authenticates plaintext, authenticates aad, and returns
	// the result (ciphertext concatenated with the authentication tag).
	Seal(nonce, plaintext, aad []byte) ([]byte, error)
	// Open authenticates aad and ciphertext and, on success, returns the
	// decrypted plaintext. It returns ErrOpen on authentication failure.
	Open(nonce, ciphertext, aad []byte) ([]byte, error)
	// NonceSize returns the required nonce length in bytes.
	NonceSize() int
	// Overhead returns the authentication-tag length in bytes.
	Overhead() int
}

type gcmAEAD struct{ g cipher.AEAD }

// NewAES256GCM returns an AES-256-GCM AEAD. key must be exactly 32 bytes.
func NewAES256GCM(key []byte) (AEAD, error) {
	if len(key) != 32 {
		return nil, ErrKeySize
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return gcmAEAD{g: g}, nil
}

func (a gcmAEAD) NonceSize() int { return a.g.NonceSize() }
func (a gcmAEAD) Overhead() int  { return a.g.Overhead() }

func (a gcmAEAD) Seal(nonce, plaintext, aad []byte) ([]byte, error) {
	if len(nonce) != a.g.NonceSize() {
		return nil, ErrNonceSize
	}
	return a.g.Seal(nil, nonce, plaintext, aad), nil
}

func (a gcmAEAD) Open(nonce, ciphertext, aad []byte) ([]byte, error) {
	if len(nonce) != a.g.NonceSize() {
		return nil, ErrNonceSize
	}
	pt, err := a.g.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		// Do not leak the underlying reason (oracle risk); return a generic error.
		return nil, ErrOpen
	}
	return pt, nil
}
