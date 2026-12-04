// SPDX-License-Identifier: Apache-2.0
// Package software wraps standard-library primitives for synthetic-data experiments.
package software

import (
 "crypto/aes"
 "crypto/cipher"
 "errors"
)

const MaxMessage = 1 << 20
var ErrInvalid = errors.New("invalid input or authentication failure")

// AESGCM is a prototype, not a persistent key or nonce lifecycle manager.
type AESGCM struct{}
func newAEAD(key []byte) (cipher.AEAD,error) {
 if len(key)!=32 { return nil,ErrInvalid }
 b,e:=aes.NewCipher(key); if e!=nil {return nil,e}
 return cipher.NewGCMWithRandomNonce(b)
}
// Seal uses the standard library's random nonce framing. Not a Kryptera wire format.
// Caller must enforce a lifetime limit of fewer than 2^32 encryptions per key.
func (AESGCM) Seal(key,plaintext,aad []byte)([]byte,error){
 if len(plaintext)>MaxMessage || len(aad)>MaxMessage{return nil,ErrInvalid}
 a,e:=newAEAD(key);if e!=nil{return nil,e}
 return a.Seal(nil,nil,plaintext,aad),nil
}
// Open returns no plaintext on authentication failure.
func (AESGCM) Open(key,sealed,aad []byte)([]byte,error){
 if len(sealed)>MaxMessage+28 || len(aad)>MaxMessage{return nil,ErrInvalid}
 a,e:=newAEAD(key);if e!=nil{return nil,e}
 if len(sealed)<a.Overhead(){return nil,ErrInvalid}
 p,e:=a.Open(nil,nil,sealed,aad);if e!=nil{return nil,ErrInvalid};return p,nil
}
