// SPDX-License-Identifier: Apache-2.0
package software

import "crypto/mlkem"

// KEM768RoundTrip exercises the native ML-KEM API with ephemeral keys only.
// Shared secrets are never returned or persisted by this experiment.
func KEM768RoundTrip() (bool,error) {
 k,e:=mlkem.GenerateKey768();if e!=nil{return false,e}
 secret,ct:=k.EncapsulationKey().Encapsulate()
 defer clear(secret)
 recovered,e:=k.Decapsulate(ct);if e!=nil{return false,e}
 defer clear(recovered)
 return equalSecrets(secret,recovered),nil
}
