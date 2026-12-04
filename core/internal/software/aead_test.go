// SPDX-License-Identifier: Apache-2.0
package software
import ("bytes";"crypto/rand";"testing")
func TestAESGCM(t *testing.T){
 key:=make([]byte,32);if _,e:=rand.Read(key);e!=nil{t.Fatal(e)}
 a:=AESGCM{}; msg:=[]byte("synthetic test");aad:=[]byte("context")
 ct,e:=a.Seal(key,msg,aad);if e!=nil{t.Fatal(e)}
 p,e:=a.Open(key,ct,aad);if e!=nil||!bytes.Equal(p,msg){t.Fatal("round trip failed")}
 if p,e=a.Open(key,ct,[]byte("wrong"));e==nil||p!=nil{t.Fatal("wrong context accepted")}
 ct[len(ct)-1]^=1
 if p,e=a.Open(key,ct,aad);e==nil||p!=nil{t.Fatal("tampering accepted")}
 if _,e=a.Seal(key[:16],msg,aad);e==nil{t.Fatal("wrong key size accepted")}
 if _,e=a.Open(key,nil,aad);e==nil{t.Fatal("truncation accepted")}
}
func TestKEM768(t *testing.T){ok,e:=KEM768RoundTrip();if e!=nil||!ok{t.Fatal("KEM round trip failed",e)}}
