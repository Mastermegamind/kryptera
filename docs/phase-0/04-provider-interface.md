# Kryptera Provider Interface Specification
Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; no production code or API freeze.
Dependencies: ADR-0002, 0003, 0005, 0007, 0008; [Threat model](01-security-threat-model.md), [Cryptographic architecture](02-cryptographic-architecture.md), [Algorithm registry](03-algorithm-registry.md).

## 1. Purpose and invariants
Core uses native Go first and explicitly approved external implementations when necessary. Providers execute primitives or reviewed complete constructions; they do not decide tenant authorization, lifecycle exceptions or policy. Core remains independent of server, database and billing. Local software operations have no network dependency. Remote adapters are explicitly configured and never selected by untrusted envelope fields. No custom primitives, unrestricted runtime executable plugins, silent algorithm/custody downgrade or claims of hardware isolation for software keys.

## 2. Boundaries and responsibilities
Facade validates requests, obtains trusted key/context, evaluates policy and registry, selects an eligible provider, reserves usage budget where applicable, dispatches and records outcome. Server authenticates and authorizes tenant/resource access before invoking Core. Provider validates its own input and handle ownership, enforces capability and custody constraints, and reports typed outcomes. Registry defines algorithm semantics; codecs define encoding; custody service owns persistent key lifecycle. Provider must not persist plaintext or emit sensitive telemetry by default. Provider-specific errors are sanitized before crossing public API boundaries.

## 3. Capability interfaces
Conceptual contracts below are not final Go signatures. Each interface is optional and advertises exact operation support. Avoid a monolithic interface with dummy methods.
| Capability | Operations | Required semantics |
|---|---|---|
| Descriptor | Describe, capabilities | Immutable identity/build evidence and operation limits |
| Health | Check readiness | Bounded, no sensitive diagnostics; health does not grant authorization |
| AEAD | Seal, Open | Explicit suite, key handle, nonce and AAD; authenticated plaintext only |
| KEM | Generate, Encapsulate, Decapsulate | Exact parameter set, standard failure semantics, secret handle or scoped local secret |
| Agreement | Generate, Agree | Approved peer key validation and standard shared-secret handling |
| Signature | Generate, Sign, Verify | Exact scheme, encoding, context/prehash mode; trusted key resolved outside provider |
| Hash/XOF | Digest, bounded output | Explicit algorithm and output length |
| MAC | Compute, Verify | Constant-time comparison where applicable |
| KDF | Derive | Explicit reviewed parameters, context and output purpose |
| Password KDF | Derive, verify where supported | Salt and bounded calibrated parameters; no logging |
| RNG | Fill | OS-backed or approved provider RNG; failure is fatal to operation |
| Custody | Generate, Import, Resolve, PublicKey, Destroy | Opaque handles, capability checks, explicit export policy |
| Key wrapping | Wrap, Unwrap | Reviewed wrapping scheme, purpose/context binding where supported |
| Streaming | Future reviewed suite | No unauthenticated chunk release or ad hoc framing |
Complete reviewed suite capability may be necessary for hardware/remote operations where raw primitives cannot safely compose across custody boundaries. Never export a shared secret merely to fit a software interface.

## 4. Descriptor and capability metadata
Provider ID, version, build digest, implementation origin, supported registry revision, operation/primitive/suite IDs, key representations and size bounds, nonce/tag/signature bounds, usage and concurrency limits, supported key origins, import/export restrictions, custody boundary, network dependency, environment constraints, licence/provenance, evidence references and validation scope. Separate static capabilities from runtime readiness. FIPS evidence must identify exact module, certificate, operating environment, approved mode and operation; no provider-wide boolean implies validation. Descriptors originate from trusted registration and reviewed evidence, not user input or self-attestation alone.

## 5. Key handles and sensitive material
Opaque handles bind provider identity, key type, purpose, version, custody origin and trusted tenant/resource context where applicable. Handles are not bearer authorization and must be resolved through trusted key metadata. Reject foreign, stale, destroyed, wrong-purpose and incompatible handles. Never deserialize arbitrary pointers or provider objects from wire data. Public key export is distinct from private export. Private import/export requires explicit policy, provider support and audit; default deny export. Non-exportable keys remain within documented provider boundary. Local transient secrets require explicit ownership/lifetime and minimal copies; best-effort cleanup is not guaranteed Go memory zeroization. Do not place secrets in strings, errors, logs, traces or generic serialization. Exact handle persistence and wrapping are deferred to custody specification.

## 6. Registration and selection
Register only trusted build-time or administrator-approved configured adapters; no arbitrary code loading. Validate descriptor against registry and approved provider manifest at startup. For each operation resolve trusted key and policy snapshot, check exact suite/operation, key origin, custody, environment, limits and validation evidence, then select deterministic eligible provider using configured priority. Existing key handles constrain selection. No silent fallback; explicit policy may permit equivalent provider only for compatible keys and same reviewed suite/custody, with auditable selection before dispatch. Remote/HSM keys cannot become software keys automatically. Unavailable required capability fails closed. Untrusted ciphertext cannot choose a network endpoint, plugin or provider. Cache capability metadata only with bounded freshness and invalidation.

## 7. Operation semantics and errors
All potentially blocking operations accept cancellation/deadline and bounded input. Cancellation does not prove a remote operation was not executed. Define typed categories: invalid input, unsupported capability, policy denied (facade), invalid handle, authentication/verification failure, unavailable, resource exhausted, canceled, internal failure, indeterminate outcome. Public API maps sensitive distinctions to uniform errors where oracle risk exists. ML-KEM decapsulation follows standard implicit-rejection semantics; do not expose secret-dependent validity. AEAD Open never returns unauthenticated plaintext. Signature mathematical validity is distinct from signer trust. Do not retry nonce-consuming, signing, generation or destructive operations automatically; remote idempotency and reconciliation require explicit protocol. On uncertain outcome preserve usage accounting conservatively. Provider must not invent nonce allocation; ownership and limits defined by suite/custody specification.

## 8. Concurrency and lifecycle
Declare thread safety and session limits; avoid shared mutable secret state. Bound queues, sessions, input and output allocations. Initialization validates configuration and evidence; readiness checks do not expose keys. Shutdown drains or cancels according to documented semantics, closes sessions and performs best-effort cleanup. Provider removal must not orphan keys: inventory dependent handles, plan migration or authorized recovery, disable new use, verify recovery before retirement. Version changes require compatibility tests and review. Emergency revocation invalidates eligibility; in-flight operations and policy races require explicit policy-engine rules. No automatic key destruction on shutdown, licence expiry or provider outage.

## 9. Provider roadmap
| Provider | Scope | Priority |
|---|---|---|
| Go software | Native primitives and reviewed Go libraries | MVP primary |
| External Go | Missing approved capabilities | MVP only when justified |
| Rust | Reviewed native/embedded or performance needs | Future |
| OpenSSL | Interoperability or approved native capability | Future |
| PKCS#11/HSM | Hardware custody and supported operations | Enterprise |
| TPM | Device-bound custody, supported operations only | Future |
| External KMS | Remote key handles and service-supported operations | Enterprise |
| Customer-controlled adapter | Explicit sovereign custody boundary | Future |
Exact Go APIs, library versions, hardware mechanisms and validation claims must be verified. No assumption every HSM supports PQ algorithms. External adapters require dependency/licence review, bounded FFI and memory ownership, ABI/version checks, process isolation where justified, and independent review. Remote adapters require authenticated TLS, endpoint allowlists, scoped credentials, residency and outage/indeterminate-result handling. TPM is not a general-purpose bulk encryption engine.

## 10. Proposed package boundaries
core/provider: descriptors, capability contracts, handles, errors, registration/dispatch; core/provider/software: Go implementation; external adapters in separately reviewed modules with licensing/access boundaries. core/registry and core/policy remain separate; avoid dependency cycles. Server owns persistence and remote authentication. Do not freeze exported Go interfaces until threat model, registry, policy and custody contracts reviewed. No C ABI, dynamic plugin ABI or remote wire protocol is approved by this draft.

## 11. Verification and acceptance
Known-answer and cross-provider vectors; unsupported capability and wrong key purpose; foreign/stale handle; non-exportable key enforcement; malformed input and fuzzing; AEAD tamper and no plaintext on failure; KEM standard failure behavior; signature encoding/context; nonce budget and concurrent usage; cancellation and indeterminate remote outcomes; no unauthorized fallback; provider outage and session exhaustion; lifecycle/rotation/revocation; audit redaction; FIPS evidence mismatch; dependency provenance and licence checks. Test adapters independently and through facade; use synthetic keys and isolated deterministic test RNG only. Benchmark latency/throughput without bypassing policy. Independent review before production pilot.

## 12. Open decisions and gates
Finalize exact Go toolchain and providers from authoritative documentation; define typed Go contracts and key handle representation; approve policy resolution and in-flight revocation; define nonce ownership, usage accounting, key wrapping and custody recovery; choose complete reviewed suites and formats; define remote adapter protocol and idempotency only when needed; assign reviewer and risk owners. No production implementation, provider certification or test execution claimed.
