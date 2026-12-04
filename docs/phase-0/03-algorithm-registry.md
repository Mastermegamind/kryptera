# Kryptera Algorithm Registry Specification
Date: 2026-12-04
Status: Phase 0 draft for review; no wire identifiers, suites or implementations approved.
Dependencies: ADR-0003, 0005, 0007, 0008; [threat model](01-security-threat-model.md); [cryptographic architecture](02-cryptographic-architecture.md).
Threat coverage: T06–T10, T12, T18, T21.

## 1. Purpose and boundaries
The registry is a trusted, versioned catalogue of primitive parameter sets and complete operation suites. It is not a provider, authorization engine, key store, certificate authority or arbitrary plugin loader. Recognition is not approval; approval is not availability; availability is not permission. Effective authorization is evaluated for every operation against trusted policy and key context. No registry entry can bypass mandatory platform constraints.

## 2. Identity model
Separate namespaces for primitive/parameter-set ID, complete suite ID, provider ID, format version, policy version and key reference/version. Stable canonical ASCII identifiers are case-sensitive; human display names and import aliases are not security identifiers. Candidate names below are illustrative, not assigned wire IDs. Freeze the namespace and encoding in the format specification. Once published, identifiers are immutable, never recycled or repurposed. Changes to cryptographic semantics require a new identifier; editorial corrections may update metadata without changing semantics. Reject unknown identifiers and ambiguous aliases in security-sensitive parsing. Do not use enum ordinal, provider name, user input or display label as a wire algorithm identifier. External OIDs/IANA/COSE/JOSE identifiers must be explicitly mapped by protocol and parameter set, never assumed equivalent.

## 3. Conceptual records
| Record | Required fields |
|---|---|
| Primitive | canonical ID, family, parameter set, standard/revision, allowed primitive operations, key types and size bounds, nonce/tag/signature/ciphertext bounds as applicable, security assumptions, lifecycle, provenance |
| Suite | canonical ID, operation family, exact primitive IDs, reviewed construction reference, context/encoding rules, KDF and domain separation where applicable, usage limits, compatibility constraints, lifecycle |
| Provider capability | provider ID/version/build, primitive or suite ID, operation, key origin/custody/export rules, limits, environment, validation evidence, health/availability |
| Policy | immutable version, profile, allowed/denied operations and suites, minimum requirements, provider constraints, legacy/recovery exceptions |
| Registry snapshot | schema version, revision, content digest, provenance, effective date, compatibility floor, change record |
Key sizes distinguish public, private, seed, expanded, encoded and opaque representations. Bounds are representation-specific, not interchangeable. Security strength is contextual: distinguish classical and quantum assumptions, NIST PQ category where applicable, and symmetric key length; never equate a PQ category with an exact bit-strength claim. Provider validation is scoped to module/version/environment/operation, not inherited from primitive metadata.

## 4. Candidate primitive catalogue
All entries are candidates pending standards, provider and independent review. Names are illustrative canonical labels, not final wire identifiers.
| Candidate | Family | Intended use | Planning priority |
|---|---|---|---|
| aes-256-gcm | AEAD | Default authenticated encryption | MVP |
| xchacha20-poly1305 | AEAD | Extended random nonce alternative | MVP |
| chacha20-poly1305 | AEAD | Protocol interoperability | As needed |
| aes-256-gcm-siv | AEAD | Reviewed misuse-resistant alternative | Future |
| ml-kem-512 | KEM | Explicit compatibility | Optional |
| ml-kem-768 | KEM | Proposed PQ default | MVP |
| ml-kem-1024 | KEM | Higher parameter set | MVP |
| x25519 | Agreement | Classical/standardized hybrid | MVP |
| ecdh-p256 / ecdh-p384 | Agreement | Interoperability | As needed |
| ml-dsa-44 / ml-dsa-65 / ml-dsa-87 | Signature | PQ signatures; 65 proposed default | Provider review |
| ed25519 | Signature | Classical signing | MVP |
| ecdsa-p256 / ecdsa-p384 | Signature | Classical interoperability; exact hash/encoding in suite | As needed |
| slh-dsa parameter sets | Signature | Future stateless hash-based signatures; each exact set separately registered | Future |
| rsa-pss / rsa-oaep parameter sets | Signature / encryption | Explicit compatibility; exact modulus/hash/MGF/salt/label in suite | Restricted |
| sha-256 / sha-384 / sha-512 | Hash | Purpose-specific hashing | MVP |
| sha3-256 / sha3-384 / sha3-512 | Hash | Purpose-specific hashing | As needed |
| shake128 / shake256 | XOF | Explicit output length and purpose | As needed |
| hkdf-sha256 / hkdf-sha384 | KDF | Reviewed key derivation | MVP |
| hmac-sha256 / hmac-sha384 | MAC | Reviewed authentication | MVP |
| argon2id / pbkdf2 parameter sets | Password KDF | Versioned calibrated parameters | MVP / policy |
| os-csprng | Randomness capability | OS-backed entropy; not a wire algorithm | MVP |
No new MD5, SHA-1, raw RSA or unauthenticated encryption operations. Legacy recognition does not imply permission. XChaCha is not nonce-misuse resistant; GCM-SIV still has usage limits. ML-KEM is not bulk encryption.

## 5. Suites and composition
A suite is a complete reviewed construction, not an arbitrary list of algorithms. Distinguish direct AEAD, envelope/key wrapping, KEM-based recipient encryption, signature and transport suites. Specify exact parameter sets, encoding, KDF/domain separation, authenticated context, key purpose, nonce strategy, limits and failure semantics. Do not create custom hybrid combiners or assign suite IDs before review. TLS groups are protocol-specific external identifiers, not application envelope suites. Hybrid verification must enforce every component required by the selected construction. Never infer suite from key length or ciphertext shape.

## 6. Lifecycle and operation matrix
| Lifecycle | New protect (encrypt/sign/encapsulate) | Historical decrypt/verify | Isolated testing |
|---|---|---|---|
| Experimental | Deny | Deny | Explicit non-production only |
| Under review | Deny | Deny | Explicit non-production only |
| Approved | Policy permits | Policy permits | Yes |
| Recommended | Policy permits; preferred | Policy permits | Yes |
| Restricted | Deny by default; narrowly approved compatibility exception | Explicit policy only | Yes |
| Deprecated | Deny | Explicit migration policy only | Yes |
| Disabled | Deny | Deny by default; separately reviewed recovery only | Controlled |
| Revoked | Deny | Deny by default; separately reviewed safe recovery only | Controlled |
Key generation, import, export, wrapping, decapsulation, hashing and derivation require their own operation rules; do not infer from this simplified matrix. Revocation of a key, provider or suite is distinct from primitive lifecycle. Recovery never re-enables ordinary operations or silently treats revoked signatures as trusted. Historical verification may report mathematical validity separately from trust status under explicit policy. Lifecycle is not a linear progression: emergency restriction/revocation can occur from any state. Promotion requires evidence, review and recorded approval; reinstatement requires explicit security review, not automatic rollback.

## 7. Policy resolution
For each operation: validate bounded input and canonical identifiers; resolve trusted key and context; authenticate/authorize at server boundary; resolve immutable registry and policy snapshot; intersect platform, tenant, application, key, operation and provider restrictions; check lifecycle and exact suite compatibility; enforce usage limits; dispatch only to explicitly eligible provider; return typed outcome and redacted audit evidence. Deny overrides allow; unknown or missing required metadata fails closed. Custom profiles cannot weaken platform constraints. No provider fallback unless explicitly permitted within the same approved suite and custody boundary; no automatic retry of nonce-consuming or non-idempotent operations. Recheck policy for long-running jobs and destructive operations according to reviewed concurrency semantics. Do not expose sensitive failure distinctions to untrusted callers.

## 8. Versioning and distribution
MVP proposal: reviewed built-in registry snapshot distributed with signed software releases; no network dependency for local/offline operations. Future signed registry updates require trusted signing keys, canonical serialization, signature verification, monotonic revision/anti-rollback, atomic activation, compatibility checks and recovery procedures. Exact signing/update protocol remains gated. A stale snapshot cannot silently bypass revocation policy: define offline freshness and explicit recovery behavior before release. Preserve historical metadata for parsing/migration without restoring permission. Audit revision, policy version, suite/provider IDs and outcome; never keys, shared secrets or plaintext. Emergency revocation must invalidate cached permissions; in-flight behavior requires explicit design. No tenant-defined arbitrary algorithms or executable registry entries.

## 9. Migration
Inventory affected keys, data and dependencies; stop new use under policy; plan authorized decrypt/re-encrypt or re-sign where appropriate; preserve original signature evidence and distinguish new attestations; verify integrity and recovery before retiring old keys; record migration outcomes without plaintext. Never overwrite original data before verified recovery. A registry change cannot make historical ciphertext decryptable without its original key and supported construction. No automatic destructive migration or weakening of policy.

## 10. Provider evidence and validation
Record exact toolchain/library/build, supported operations, key representations, limits, test evidence, licence, provenance, environment and applicable module certificate. Verify actual Go APIs and external provider versions before implementation. FIPS-restricted policy requires evidence for the precise module boundary, environment and operation; no assumption from NIST-standard algorithms. Provider health and policy eligibility are separate. Remote/HSM handles cannot be silently converted into software keys.

## 11. Acceptance tests
- Unique immutable IDs; reject duplicates, aliases, unknown IDs, wrong family and incompatible suite/format.
- Lifecycle matrix including emergency revocation, historical migration and denied new operations.
- Deny precedence, tenant/key scope, unsupported provider, FIPS evidence mismatch, custody mismatch.
- No downgrade, no unauthorized fallback, no stale-policy bypass; concurrent snapshot activation.
- Known-answer vectors, cross-provider/language interoperability, malformed and oversized input fuzzing.
- Signed update tampering, rollback, interrupted activation and offline behavior when future update feature exists.
- Redacted audit, deterministic registry serialization and reproducible build evidence.
No tests executed: this is a specification, not implementation.

## 12. Open gates
Finalize wire namespace/encoding and exact parameter sizes from authoritative standards; verify Go and provider versions; approve complete suites, nonce budgets, KDF parameters and format semantics; define policy matrix, provider interface, registry update trust and offline freshness; assign risk owners and independent reviewer. No production code or registry publication until Phase 0 and licensing approval. Reference baseline: NIST FIPS 203/204/205, SP 800-38D, SP 800-57, RFC 5869, RFC 8439, RFC 8452, RFC 8032, relevant current protocol registries; verify revisions before implementation.
