// SPDX-License-Identifier: Apache-2.0
package software
import "crypto/subtle"
func equalSecrets(a,b []byte) bool {return subtle.ConstantTimeCompare(a,b)==1}
