# ADR-0002 — Root-Key Custody and Provider Architecture

| Field | Value |
|---|---|
| **Decision ID** | ADR-0002 |
| **Date** | 2026-12-04 |
| **Status** | **Accepted for architecture planning — custody implementation pending threat model & review** |
| **Resolves** | Decision #5 in [assessment §8](../00-architecture-feasibility-assessment.md#part-8--decisions-requiring-approval) |

## Context

Kryptera's key hierarchy is rooted in a **Root Protection Key (RPK)** that wraps per-tenant
Organization Master Keys, which wrap KEKs, which wrap DEKs (assessment §3.5). How the RPK itself is
protected differs across deployments: a developer laptop, a self-hosted server, an HSM-backed
enterprise, and an air-gapped sovereign install have very different trust assumptions. We need one
architecture that spans all of them without a redesign.

## Decision

Adopt a **provider-based, pluggable root-key custody architecture** from day one, with a
**software-protected RPK for the MVP**.

**Custody providers, by implementation priority:**

| Provider | Priority |
|---|---|
| Software-protected root key (KDF/passphrase-derived, sealed at rest) | **MVP** |
| Passphrase-protected key storage | **MVP** |
| OS secure key store (Keychain / DPAPI / Secret Service) | Early expansion |
| TPM 2.0 | Future |
| PKCS#11 | Future |
| Hardware Security Module (HSM) | Enterprise |
| External cloud KMS (AWS/GCP/Azure) as external KEK | Enterprise |
| Customer-controlled key custody | Enterprise |
| Offline / air-gapped custody (e.g. shard-based) | Sovereign |

**Required lifecycle operations** (behind the provider interface): secure initialization, sealing,
unsealing, rotation, recovery, backup, destruction, and controlled/audited emergency access.

**Invariants:**
- **Never** store unprotected root keys in config files, environment variables, databases, or logs.
- Key export disabled by default; destruction auditable; rotation must not orphan existing data
  (old key versions retained for decrypt/verify).
- Hardware-backed keys stay within the hardware boundary.
- **Do not claim** software-protected keys offer the same guarantees as hardware-backed,
  non-exportable keys — label the protection level explicitly on every key.

## Alternatives considered

1. **Hardware (HSM/TPM) required from MVP.** Strongest, but blocks laptop/self-host/air-gap MVP use
   and slows the pilot. **Rejected for MVP**, supported as a provider later.
2. **External cloud KMS required for the RPK.** Good custody, but breaks offline/air-gapped and
   couples the data plane to a cloud dependency. **Rejected as a requirement**, offered as a provider.
3. **Single hard-coded software scheme (no abstraction).** Simplest now. **Rejected:** introducing
   hardware later would force a platform redesign — the exact failure this ADR prevents.

## Technical justification

- A provider interface lets the same Core/Keys code run from laptop to HSM to air-gap by swapping
  the custody backend — directly serves the "full deployment spectrum" differentiator.
- Software custody is adequate for a reviewed pilot threat model and unblocks the MVP; the interface
  guarantees no redesign when hardware is added.

## Security implications

- The RPK is the apex secret; its compromise compromises everything beneath it. Custody design must
  undergo threat modelling and independent review **before coding** (see
  [security-review-policy](../governance/security-review-policy.md)).
- Sealing/unsealing, recovery, and emergency access are the highest-risk flows — define and audit
  them explicitly; emergency access must be controlled and logged (master prompt §12).
- Software custody cannot protect against a fully compromised host with memory access; Go also
  cannot guarantee memory zeroization. State these limits plainly.

## Commercial implications

- Hardware-backed, customer-controlled, and external-KMS custody are **enterprise** differentiators
  and pricing levers (assessment §21).
- The License Manager signing key (ADR-0001) is a custody consumer and must live in this boundary.

## Known limitations

- Software RPK ≠ hardware non-exportable key — documented, not hidden.
- Offline revocation (incl. for licences and certificates) cannot be instantaneous → rely on expiry
  + controlled revocation-list updates.
- The precise key hierarchy and custody implementation are **not** finalized here; they require a
  threat model and architecture review before implementation.

## Dependencies

- Threat model (Phase 0 deliverable) and independent review before implementation.
- ADR-0003 (FIPS profiles) for the FIPS-restricted custody/provider configuration.
- Provider abstraction in Kryptera Core (assessment §3.3).

## Acceptance criteria

- [ ] A documented `KeyCustodyProvider` interface with the lifecycle operations above.
- [ ] MVP software provider: initialize/seal/unseal/rotate/recover/backup/destroy, all audited.
- [ ] No unprotected root key is ever written to config/env/DB/logs (verified by tests + scanning).
- [ ] Each key records and exposes its protection level (software / hardware / external / customer).
- [ ] Threat model and independent review completed before production/pilot use.

## Conditions for future reconsideration

- A pilot threat model that requires hardware backing from day one → promote HSM/TPM earlier.
- New platform secure-enclave capabilities → add as providers.
