// SPDX-License-Identifier: Apache-2.0
// Package policy implements a deliberately restricted prototype allowlist.
package policy

import (
 "errors"
 "github.com/Mastermegamind/kryptera/core/internal/registry"
)

var ErrDenied = errors.New("operation denied")
type Profile string
const (
 Standard Profile = "standard"
 PostQuantum Profile = "post-quantum"
)

// Check denies unknown profiles, algorithms and operation pairs.
// This is not tenant authorization or the final policy engine.
func Check(p Profile, a registry.Algorithm, o registry.Operation) error {
 if !registry.Supports(a,o) { return ErrDenied }
 switch p {
 case Standard: return nil
 case PostQuantum:
  if a == registry.MLKEM768 || a == registry.MLKEM1024 || a == registry.AES256GCM { return nil }
 }
 return ErrDenied
}
