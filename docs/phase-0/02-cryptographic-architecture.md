# Kryptera Cryptographic Architecture Specification
Date: 2026-12-04
Status: Phase 0 draft for owner and independent review. No implementation authorization.
Dependencies: ADR-0002, 0003, 0005, 0007–0011; [Threat Model](01-security-threat-model.md).

## 1. Scope and invariants
Core is an independent Go-first library with no server, database, billing or network dependency for local operations. Server and SDKs consume Core through explicit operation and custody boundaries. Use reviewed standardized primitives and constructions; never invent algorithms, combiners or wire protocols. Fail closed on unavailable capability, denied policy, invalid input or authentication failure. No implicit algorithm, provider, key or local/remote fallback. Future hardware, remote custody and advanced privacy modes are not MVP commitments.

## 2. Logical architecture
```mermaid
flowchart TD
  L[Local SDK / CLI] --> F[High-level crypto facade]
  S[Authorized server operation] --> F
  F --> V[Input and context validation]
  V --> P[Policy evaluator]
  P --> R[Algorithm and suite registry]
  R --> B[Approved provider dispatcher]
  B --> G[Go software provider]
  B -. future .-> H[Hardware / external custody]
  F --> E[Reviewed envelope / signature codec]
```
Facade owns orchestration and typed errors; registry owns immutable identifiers and lifecycle metadata; policy owns allowed operations; providers own primitive execution and custody capability; codecs own bounded canonical parsing. Server owns identity, tenant authorization, key persistence and audit. Core receives explicit context, not ambient tenant state. Remote custody adapters require explicit network configuration and cannot be selected by untrusted ciphertext.

## 3. Candidate primitive inventory
These are design candidates, not verified implementation availability or approved wire suites.
| Family | Candidate | Role / priority |
|---|---|---|
| AEAD | AES-256-GCM | General default, MVP |
| AEAD | XChaCha20-Poly1305 | MVP alternative, reviewed provider |
| AEAD | ChaCha20-Poly1305 | Interoperability as needed |
| AEAD | AES-256-GCM-SIV | Future misuse-resistant option, not unlimited reuse |
| KEM | ML-KEM-768, ML-KEM-1024 | PQ key establishment; 768 proposed default |
| KEM | ML-KEM-512 | Optional compatibility subject to policy |
| Agreement | X25519, approved ECDH curves | Classical or standardized hybrid |
| Signatures | ML-DSA-44/65/87 | PQ signatures; 65 proposed default subject to review |
| Signatures | Ed25519, ECDSA P-256/P-384 | Classical interoperability |
| Signatures | SLH-DSA | Future reviewed provider |
| Legacy | RSA-PSS, RSA-OAEP | Explicit compatibility policy only; no new default |
| Hash | SHA-256/384/512, SHA-3, SHAKE | Purpose-specific hashing |
| KDF/MAC | HKDF, HMAC, approved password KDFs | Domain-separated derivation/authentication |
| Password | Argon2id, PBKDF2 where required | Versioned calibrated parameters and salts |
| RNG | OS-backed cryptographic RNG | Fail closed; no application PRNG for keys |
Do not use MD5/SHA-1 for new security operations, unauthenticated encryption, raw RSA, or deprecated padding as a default. Hashing is not encryption. Password verification and root wrapping are distinct use cases.

## 4. Provider contract (conceptual)
Use narrow capability interfaces rather than a single interface forcing unsupported methods. Operations: AEAD seal/open; KEM generate/encapsulate/decapsulate; signature generate/sign/verify; hash/MAC/KDF; random generation; custody generate/import/resolve/destroy where supported. Each declares provider ID/version, supported algorithm IDs, key origin, export policy, operation limits, hardware/remote boundary and validation evidence. Key references are opaque typed handles bound to provider, purpose, tenant where applicable and version. No private bytes returned by non-exportable operations. Context cancellation and resource limits are explicit. Provider registration is trusted configuration/build-time approval, not arbitrary runtime plugin loading. Verify provider compatibility before startup and operation; reject unsupported combinations. No automatic retry of non-idempotent key generation, signing or nonce-consuming operations. No raw shared-secret remote API by default.

## 5. Registry and policy
Stable identifiers must never be recycled. Separate primitive IDs, complete suite IDs, format versions and provider IDs. Registry entries record standards reference, parameter set, key/nonce/tag/signature sizes or bounds, permitted operations, lifecycle, provider evidence and migration guidance. Lifecycle: experimental, under review, approved, recommended, restricted, deprecated, disabled, revoked. New encryption/signing requires approved policy; historical decrypt/verify may be explicitly permitted for restricted/deprecated entries, never silently enabled. Revoked or disabled operations deny unless a separately approved recovery policy explicitly permits a safe operation. Unknown identifiers and critical extensions reject.
Profiles: Standard, Post-Quantum, Hybrid, FIPS-restricted, Legacy, Custom. Effective permissions are intersection of platform constraints, tenant policy, application purpose, key policy, provider capabilities and operation. Custom cannot weaken mandatory restrictions. FIPS-restricted fails closed absent verified exact module, environment, operation and certificate evidence; algorithm standardization is not validation. Version policy and audit decisions without secret material. Define precedence and emergency recovery in policy specification.

## 6. Encryption and key establishment
Use AEAD with authenticated associated data for immutable context. AES-GCM requires unique nonces per key and bounded usage; random 96-bit nonces require explicit collision budget and limits. XChaCha's 192-bit nonce reduces accidental random collision risk but does not tolerate reuse. Establish crash-safe/concurrent nonce allocation and rotation before implementation. Do not release unauthenticated plaintext. Large files require a separately reviewed streaming construction binding chunk order, length/finality and context; no ad hoc chunk concatenation. Envelope encryption separates DEKs and KEKs; exact wrapping and hierarchy deferred to custody specification. ML-KEM establishes shared secrets, not bulk encryption. Use approved KEM-based encryption constructions with domain-separated derivation and authenticated recipient/context binding; no custom KEM+AEAD protocol. Decapsulation failure handling must follow standard/provider semantics and avoid distinguishable oracle behavior.

## 7. Hybrid cryptography
Prefer standardized interoperable hybrid constructions and reviewed protocol implementations. For TLS, evaluate standardized X25519/ML-KEM groups supported by the exact TLS stack; do not implement TLS independently. For application encryption and signatures, select complete reviewed constructions with explicit suite identifiers, downgrade protection, transcript/context binding and defined failure semantics. Do not concatenate secrets or signatures and claim hybrid security without a reviewed specification. Hybrid verification requirements must be explicit; no accepting one component when both are required. Hybrid application suites remain gated until protocol and interoperability review.

## 8. Signatures and verification
Separate signing keys from encryption/agreement keys. Bind signature purpose, format/version, signer identity or trusted key reference and application context using reviewed formats. Define canonical encoding, prehash mode and domain separation per selected standard; never silently prehash or reinterpret raw messages. Verification must establish trusted key provenance and applicable revocation/time policy; mathematical validity alone is not identity or legal validity. Offline verification documents trust anchors, freshness limitations and revocation availability. Timestamping and long-term validation are separate future designs. Reject malformed signatures and wrong-purpose keys.

## 9. Data format requirements (not a wire specification)
Envelope and signature formats need versioned, bounded canonical encoding; suite and key version; nonce/encapsulation where applicable; authenticated context; ciphertext/tag or signature; explicit critical extension semantics. Authenticate all security-relevant metadata, prevent key substitution, reject duplicates and ambiguous encodings. Treat unauthenticated routing metadata as untrusted until verified. Never trust embedded tenant or provider identifiers for authorization. Define maximum sizes, error behavior, migration, test vectors and cross-language parsing before freezing formats. No numeric IDs or serialization format assigned in this draft.

## 10. Key custody and memory
Software custody MVP follows ADR-0002; no plaintext root in environment, config, DB or logs. Separate root protection, organization, KEK and DEK purposes; exact hierarchy, wrapping, seal/unseal and recovery remain open. Minimize plaintext lifetime and copies, restrict dumps/debug and process access. Go cannot guarantee complete memory zeroization; disclose host compromise residual risk. Future HSM/TPM/KMS must enforce capability and non-exportability within documented boundaries. Local SDK never sends plaintext remotely without explicit caller choice.

## 11. Interoperability and testing
Publish reviewed format specifications and non-secret deterministic test vectors under approved licensing. Use NIST known-answer vectors, cross-provider and cross-language round trips, negative vectors, fuzzing, race/concurrency and restart tests. Test nonce limits, tampering, wrong key/context, unknown suite, policy denial, provider failure, malformed input, downgrade, resource exhaustion and signature trust failures. Deterministic RNG only in isolated tests. Benchmark bounded workloads without relaxing security. Record exact dependency versions, licences, provenance and validation evidence. Independent cryptographic review and remediation before production pilot.

## 12. Implementation gates and open decisions
1. Verify actual Go toolchain and native ML-KEM/ML-DSA APIs; verify external providers, standards revisions and FIPS evidence. No version claim made here.
2. Approve algorithm registry identifiers, complete suites, policy matrix and provider contract.
3. Approve nonce allocation/usage budgets, KDF parameters, envelope and signature formats and streaming design.
4. Approve root custody, key hierarchy, recovery and destruction.
5. Assign risk owners and independent reviewer/budget; approve threat model and MVP scope.
6. Establish CI and protected branches; no production implementation until Phase 0 approval.
References for verification: NIST FIPS 203/204/205, SP 800-38D, SP 800-57, RFC 5869, RFC 8439, RFC 8452, RFC 8446, relevant current hybrid TLS and KEM construction standards. References are candidate design inputs, not evidence of compliance.
