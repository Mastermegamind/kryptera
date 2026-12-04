// SPDX-License-Identifier: Apache-2.0
package policy
import ("testing";"github.com/Mastermegamind/kryptera/core/internal/registry")
func TestCheck(t *testing.T){
 if Check(Standard,registry.AES256GCM,registry.Encrypt)!=nil{t.Fatal("expected allow")}
 for _,p:=range []Profile{"", "fips", "hybrid"}{if Check(p,registry.AES256GCM,registry.Encrypt)==nil{t.Fatal("unknown profile allowed")}}
 if Check(PostQuantum,registry.Ed25519,registry.Sign)==nil{t.Fatal("classical signature allowed")}
 if Check(Standard,registry.AES256GCM,registry.Sign)==nil{t.Fatal("wrong operation allowed")}
 if Check(Standard,"unknown",registry.Encrypt)==nil{t.Fatal("unknown algorithm allowed")}
}
