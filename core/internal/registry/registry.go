// SPDX-License-Identifier: Apache-2.0
// Package registry contains provisional internal capability identifiers, not wire IDs.
package registry

type Algorithm string
type Operation string

const (
 AES256GCM Algorithm = "aes-256-gcm"
 Ed25519 Algorithm = "ed25519"
 MLKEM768 Algorithm = "ml-kem-768"
 MLKEM1024 Algorithm = "ml-kem-1024"
 Encrypt Operation = "encrypt"
 Decrypt Operation = "decrypt"
 Sign Operation = "sign"
 Verify Operation = "verify"
 Encapsulate Operation = "encapsulate"
 Decapsulate Operation = "decapsulate"
)

// Supports reports recognized operation pairs, not authorization.
func Supports(a Algorithm, o Operation) bool {
 switch a {
 case AES256GCM: return o == Encrypt || o == Decrypt
 case Ed25519: return o == Sign || o == Verify
 case MLKEM768, MLKEM1024: return o == Encapsulate || o == Decapsulate
 default: return false
 }
}
