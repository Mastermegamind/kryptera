// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

package core

import (
	"crypto/sha512"
	"errors"
	"fmt"

	"github.com/Mastermegamind/kryptera/core/algorithm"
	"github.com/Mastermegamind/kryptera/core/format"
	"github.com/Mastermegamind/kryptera/core/sign"
)

// Errors returned by Sign/Verify (in addition to ErrUnknownSuite /
// ErrSuiteNotUsable shared with Seal/Open).
var (
	ErrNotSignatureSuite = errors.New("kryptera: suite is not a signature suite")
	ErrSuiteKeyMismatch  = errors.New("kryptera: signature suite does not match the key")
	ErrDetachedNoMessage = errors.New("kryptera: detached signature requires the message to verify")
)

// Sign produces a KryptSignature over message using priv. The suite is taken
// from the key. keyID/keyVersion identify the signing key; signedAttrs is
// optional caller context bound into the signature. If detached is true the
// message is not embedded in the output (the verifier supplies it).
//
// The signature covers a canonical encoding binding the suite and key identity
// to the message hash (docs/02 §5.1), giving algorithm- and key-substitution
// resistance. The suite must be a signature suite usable for new operations.
func Sign(reg *algorithm.Registry, priv sign.PrivateKey, keyID [16]byte, keyVersion uint32, message, signedAttrs []byte, detached bool) ([]byte, error) {
	suite := priv.Suite()
	s, ok := reg.Lookup(suite)
	if !ok {
		return nil, ErrUnknownSuite
	}
	if s.Category != algorithm.CategorySignature {
		return nil, fmt.Errorf("%w: %s", ErrNotSignatureSuite, s.Name)
	}
	if !s.State.UsableForNewOps() {
		return nil, fmt.Errorf("%w: suite %s is %s", ErrSuiteNotUsable, s.Name, s.State)
	}

	h := sha512.Sum512(message)
	tbs := format.SignatureTBS(suite, keyID, keyVersion, signedAttrs, h[:])
	sig, err := priv.Sign(tbs)
	if err != nil {
		return nil, err
	}

	flags := uint16(0)
	if detached {
		flags |= format.SigFlagDetached
	}
	if sign.IsHybrid(suite) {
		flags |= format.SigFlagHybrid
	}
	obj := format.Signature{
		Header: format.SignatureHeader{
			Type:        format.SigTypeSignature,
			Version:     format.Version1,
			SuiteID:     suite,
			Flags:       flags,
			KeyID:       keyID,
			KeyVersion:  keyVersion,
			SignedAttrs: signedAttrs,
		},
		Signature: sig,
	}
	if !detached {
		obj.Message = message
	}
	return obj.Marshal()
}

// Verify checks a KryptSignature with pub. For a detached signature, pass the
// message in detachedMessage; for an embedded one, pass nil (the embedded message
// is used). It returns the parsed header on success.
//
// Verification fails closed: the suite must be a known signature suite usable for
// verify (Disabled/Revoked refused), and pub's suite MUST match the signature's
// suite (key-substitution resistance). Authentication is checked before the
// header is returned as trusted.
func Verify(reg *algorithm.Registry, pub sign.PublicKey, signature, detachedMessage []byte) (format.SignatureHeader, error) {
	obj, err := format.ParseSignature(signature)
	if err != nil {
		return format.SignatureHeader{}, err
	}
	suite := obj.Header.SuiteID
	s, ok := reg.Lookup(suite)
	if !ok {
		return obj.Header, ErrUnknownSuite
	}
	if s.Category != algorithm.CategorySignature {
		return obj.Header, fmt.Errorf("%w: %s", ErrNotSignatureSuite, s.Name)
	}
	if !s.State.UsableForDecrypt() {
		return obj.Header, fmt.Errorf("%w: suite %s is %s", ErrSuiteNotUsable, s.Name, s.State)
	}
	if pub.Suite() != suite {
		return obj.Header, fmt.Errorf("%w: key is %d, signature is %d", ErrSuiteKeyMismatch, pub.Suite(), suite)
	}

	message := obj.Message
	if obj.Header.Detached() {
		if detachedMessage == nil {
			return obj.Header, ErrDetachedNoMessage
		}
		message = detachedMessage
	}

	h := sha512.Sum512(message)
	tbs := format.SignatureTBS(suite, obj.Header.KeyID, obj.Header.KeyVersion, obj.Header.SignedAttrs, h[:])
	if err := pub.Verify(tbs, obj.Signature); err != nil {
		return obj.Header, err
	}
	return obj.Header, nil
}
