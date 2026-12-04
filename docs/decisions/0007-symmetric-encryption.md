# ADR-0007 — Symmetric Encryption

| Field | Value |
|---|---|
| **Decision ID** | ADR-0007 |
| **Date** | 2026-12-04 |
| **Status** | **Accepted** |
| **Resolves** | Decision #4 in [assessment §8](../00-architecture-feasibility-assessment.md#part-8--decisions-requiring-approval) |

## Context

The platform must support general-purpose authenticated encryption across varied environments
(hardware with/without AES-NI, large/streaming data) while steering users to a secure default and
remaining crypto-agile.

## Decision

**Multi-algorithm, policy-driven authenticated encryption; AES-256-GCM is the default.**

- **Default:** **AES-256-GCM** for general-purpose enterprise encryption.
- **Supported:** **XChaCha20-Poly1305** (preferred for large/streaming data or where
  extended-nonce / misuse-resistance matters, and on platforms without AES-NI),
  ChaCha20-Poly1305 for interoperability, and other approved AEADs after review.
- Algorithm selection is **policy-driven** via the cryptographic policy profiles (ADR-0003) and the
  algorithm registry; every ciphertext carries authenticated algorithm metadata (assessment §3.4).
- Enforce **nonce uniqueness**, authenticated associated data, per-key usage limits, and secure key
  management. No user-supplied nonces by default.

## Alternatives considered

1. **ChaCha20-Poly1305 default.** Good on non-AES-NI hardware, but AES-256-GCM is the broader
   enterprise expectation and FIPS-friendly; chosen as default with XChaCha available.
2. **Single AEAD only.** Rejected: defeats agility and portability.
3. **AES-GCM-SIV / nonce-misuse-resistant default.** Considered; kept as a reviewed option rather
   than default to match ecosystem expectations and library maturity.

## Technical justification

AES-256-GCM is hardware-accelerated, FIPS-eligible, and ubiquitous; XChaCha20-Poly1305's 192-bit
nonce reduces nonce-reuse risk for high-volume/streaming cases. Policy-driven choice preserves agility.

## Security implications

- **Nonce reuse is catastrophic for GCM** → centralized nonce management, usage caps per key, and
  nonce-handling tests are mandatory.
- Policy profiles must prevent silent downgrade to weaker/deprecated AEADs.

## Commercial implications

- Minimal; broad AEAD support aids interoperability with customer ecosystems.

## Known limitations

- GCM's nonce/usage limits must be enforced in code, not left to callers.

## Dependencies

- Algorithm registry + policy profiles (ADR-0003); self-describing format (assessment §3.4).

## Acceptance criteria

- [ ] AES-256-GCM default; XChaCha20-Poly1305 selectable by policy.
- [ ] Nonce uniqueness enforced; per-key usage limits applied; KATs/vectors pass.
- [ ] Downgrade-resistance and nonce-handling tests pass.

## Conditions for future reconsideration

- A standardized nonce-misuse-resistant AEAD becomes the ecosystem norm → revisit the default.
