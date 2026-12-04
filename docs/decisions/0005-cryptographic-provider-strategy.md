# ADR-0005 — Cryptographic Provider Strategy

| Field | Value |
|---|---|
| **Decision ID** | ADR-0005 |
| **Date** | 2026-12-04 |
| **Status** | **Accepted** |
| **Resolves** | Decision #2 in [assessment §8](../00-architecture-feasibility-assessment.md#part-8--decisions-requiring-approval) |

## Context

Kryptera must be crypto-agile and not tied to one library. Primitives come from several possible
sources (Go stdlib, external Go libraries, HSMs, PKCS#11, TPM, cloud KMS). We need a default that
is trustworthy and maintained, plus a way to add others without redesign.

## Decision

**Go standard library first, with approved pluggable providers behind a `Provider` interface.**

- **Default (`SoftwareProvider`):** Go stdlib — `crypto/mlkem` (ML-KEM, FIPS 203), `crypto/mldsa`
  (ML-DSA, FIPS 204, Go 1.27+), AES-256-GCM, SHA-2/3, HKDF/HMAC, Ed25519/ECDSA/X25519/RSA; plus
  `golang.org/x/crypto` for Argon2id and XChaCha20-Poly1305.
- **External providers, only where stdlib does not reach or where justified:** SLH-DSA (FIPS 205)
  via **CIRCL** or **Trail of Bits** behind `SLHSignProvider`; PKCS#11, TPM 2.0, HSM, and cloud KMS
  providers added per the roadmap.
- Build on **Go 1.27+**. Each algorithm/provider is listed in the versioned algorithm registry with
  a lifecycle state; experimental items disabled in production by default.

## Alternatives considered

1. **CIRCL as the primary PQC source (the original r1 recommendation).** Superseded now that ML-KEM
   and ML-DSA are in the Go stdlib — stdlib is maintained and review-backed. CIRCL retained only for
   SLH-DSA / extra functionality.
2. **OpenSSL/liboqs via cgo as default.** Rejected as default: cgo complexity, build/portability and
   supply-chain cost; may be offered as a provider where justified.
3. **Single hard-coded library.** Rejected: defeats crypto-agility.

## Technical justification

Go stdlib gives constant-time, maintained implementations and the FIPS 140-3 module path; the
provider interface keeps HSM/KMS/PKCS#11 and SLH-DSA swappable without touching callers.

## Security implications

- Prefer vetted stdlib/reviewed libraries over hand-rolled crypto (reduces side-channel risk).
- SLH-DSA via an external lib carries maturity risk → register as **Under review** until reviewed.
- stdlib `crypto/mldsa` is **unavailable under the FIPS 140-3 module v1.0.0** (see ADR-0003).

## Commercial implications

- HSM/PKCS#11/cloud-KMS providers are enterprise differentiators and pricing levers.

## Known limitations

- Provider parity (not every algorithm on every provider) must be surfaced honestly via the registry.

## Dependencies

- Provider + algorithm registry in Kryptera Core (assessment §3.3, §7.10); ADR-0002; ADR-0003.

## Acceptance criteria

- [ ] `Provider` interface with a stdlib `SoftwareProvider` passing NIST KATs/vectors.
- [ ] External PQC (SLH-DSA) isolated behind its own provider, pinned, registered Under review.
- [ ] Algorithm registry reports per-provider support and lifecycle state.

## Conditions for future reconsideration

- Go stdlib adds SLH-DSA → drop the external dependency.
- A provider is deprecated/compromised → swap via the interface.
