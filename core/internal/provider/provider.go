// SPDX-License-Identifier: Apache-2.0
// Package provider defines prototype capability contracts; no persistence or wire format.
package provider

// AEAD supports bounded in-memory operations. Nonce framing is provider-local.
type AEAD interface {
 Seal(key, plaintext, aad []byte) ([]byte,error)
 Open(key, sealed, aad []byte) ([]byte,error)
}
