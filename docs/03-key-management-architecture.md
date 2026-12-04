# Kryptera — Key Management Architecture & Key Lifecycle

**A product of MegaMind Technologies LTD.** *Cryptography for a New Era.*

| | |
|---|---|
| **Document** | Key Management Architecture + Key Lifecycle Specification (§30 deliverables #8, #9) |
| **Version** | v0.1 — DRAFT for review |
| **Date** | 2026-12-04 |
| **Scope** | MVP: key hierarchy, key-wrapping, lifecycle, rotation, custody integration, access control, storage |
| **Status** | **Draft.** Must be reviewed (incl. independent review) before implementation ([ADR-0011](decisions/0011-security-assurance.md)). Resolves open items from the [format spec](02-cryptographic-architecture-and-format-spec.md) §9. |
| **References** | [Assessment §3.5, §13](00-architecture-feasibility-assessment.md) · [Threat model](01-security-threat-model.md) · [Format spec](02-cryptographic-architecture-and-format-spec.md) · ADR-0002 (custody) · ADR-0005 (providers) · ADR-0007 (AEAD) |

> **Honesty tags:** **[NORMATIVE]** binding rule · **[DECISION]** a choice to confirm · **[DRAFT]** ·
> **[OPEN]**. RFC 2119 keywords apply to [NORMATIVE] statements. This document does **not** authorize
> implementation; the custody design in particular requires threat modelling + independent review
> before coding [CONFIRMED ADR-0002].

---

## 1. Goals

1. Protect key material at rest and in use, rooted in a custody provider ([ADR-0002](decisions/0002-root-key-custody-and-provider-architecture.md)).
2. Strong **per-tenant isolation** via separate key hierarchies (threat model TB-4).
3. **Non-destructive rotation** and clean algorithm migration (crypto-agility).
4. Explicit, auditable **lifecycle**; export off by default; destruction auditable.
5. Never persist plaintext key material; never log keys [NORMATIVE, §13, §18].

## 2. Key hierarchy

```
 RPK  — Root Protection Key        (custody provider; software for MVP — ADR-0002)
  │      • not stored by Kryptera in plaintext; sealed/unsealed via provider
  ▼
 OMK  — Organization Master Key    (one per tenant/organization)
  │      • wrapped by RPK; the per-tenant isolation root
  ▼
 KEK  — Key-Encryption Key         (per project/application/purpose)
  │      • wrapped by OMK
  ▼
 DEK  — Data Encryption Key        (per data unit / short-lived)
         • wrapped by KEK; encrypts data via KryptEnvelope (format spec §4)
```

| Key | Scope | Algorithm (default) | Wrapped by | Persisted form |
|---|---|---|---|---|
| RPK | Deployment | Provider-defined (software: AEAD over a KDF/passphrase-derived key; or HSM/KMS later) | custody provider | never in plaintext; provider-sealed |
| OMK | Organization | AES-256 (wrapping key) | RPK | wrapped blob + metadata |
| KEK | Project/App/purpose | AES-256 (wrapping key) | OMK | wrapped blob + metadata |
| DEK | Data unit | AEAD data key (AES-256-GCM / XChaCha20) | KEK | wrapped blob stored with/next to ciphertext |

[NORMATIVE] Plaintext OMK/KEK/DEK and the RPK MUST NOT be written to config, environment, database,
object storage, or logs. They exist in memory only for the duration of an operation (with the Go
zeroization caveat, [RESIDUAL]).

### 2.1 Why this depth

- **DEK per data unit** limits blast radius and enables rekey without re-encrypting everything.
- **KEK per project/app** aligns access control and rotation to a tenant's structure.
- **OMK per org** is the cryptographic tenant boundary — compromising one tenant's OMK must not
  affect another (separate hierarchies, no shared KEK/DEK across tenants) [NORMATIVE].
- **RPK** is the single apex protected by the strongest available custody (hardware later).

## 3. Key wrapping [DECISION — resolves format-spec §9 open item]

**[DECISION] Default DEK/KEK/OMK wrapping = AEAD key-wrap using AES-256-GCM**, encoded as a
`KryptEnvelope` with `type = 0x03 (wrapped-key)`:

- The wrapped key's authenticated header binds `wrapped_key_id`, `wrapping_key_id`,
  `wrapping_key_version`, and purpose — giving the same downgrade/substitution resistance as data
  envelopes (format spec §4.3). Nonce rules per format spec §4.4.
- **FIPS-restricted profile ([ADR-0003](decisions/0003-fips-and-cryptographic-compliance-strategy.md)):** use **AES Key Wrap with Padding (AES-KWP, RFC 5649)**
  — deterministic, no nonce management, FIPS-approved — as the wrapping mechanism in that profile.

Rationale: AEAD-GCM wrap reuses the vetted AEAD path and authenticated metadata; AES-KWP covers the
deterministic/FIPS case. [OPEN] Confirm this split in review; alternative is AES-KWP everywhere.

## 4. Key lifecycle

### 4.1 States (align with the algorithm/registry lifecycle, format spec §2.2)

`Pending → Active → (Rotated/Deprecated) → (Suspended) → (Expired) → (Revoked) → Destroyed`

| State | Meaning | New encrypt/sign? | Decrypt/verify/unwrap? |
|---|---|---|---|
| **Pending** | Generated, not yet usable | No | No |
| **Active** | Current primary version | **Yes** | Yes |
| **Deprecated** | Superseded by a newer version (post-rotation) | No | **Yes** (migration) |
| **Suspended** | Temporarily disabled (incident/hold) | No | No (until resumed) |
| **Expired** | Past `expires_at` | No | Yes (policy-dependent) |
| **Revoked** | Compromised/withdrawn | No | **No** (hard stop) |
| **Destroyed** | Key material irrecoverably removed | No | No |

[NORMATIVE] Transitions MUST be audited (actor, time, reason, key id/version). `Revoked` and
`Destroyed` are terminal for use. Destruction is explicit, authorized, and auditable (§13).

### 4.2 Operations

Generate · Activate · Rotate · Deprecate · Suspend/Resume · Set expiry · Revoke · Recover · Destroy ·
Alias · Re-wrap. Each is an access-controlled, audited control-plane operation.

## 5. Rotation & migration [NORMATIVE]

- **Non-destructive:** rotating creates a new `key_version` (Active); the prior version becomes
  `Deprecated` and is retained so existing objects still decrypt/verify (threat model §7.3).
- **Re-wrapping (cheap):** rotating a KEK/OMK re-wraps the keys beneath it (wrap-only), **without**
  touching data ciphertext — fast, since only wrapped DEKs change.
- **Re-encryption (expensive, optional):** data may be re-encrypted to a new DEK/suite lazily (on
  next access) or by a background job, for algorithm migration.
- **RPK rotation:** re-wrap all OMKs under the new RPK via the custody provider; a planned,
  audited, reversible-until-committed operation.
- Rotation MUST NOT orphan data: the system MUST verify all dependent objects remain decryptable
  before marking an old version destroyed.

## 6. Custody & RPK operations (integrates ADR-0002)

- RPK lives behind the `KeyCustodyProvider`. MVP = software provider (passphrase/KDF-derived,
  sealed); future TPM/PKCS#11/HSM/cloud-KMS/customer/offline.
- **Initialization:** generate RPK inside the provider; seal; record non-secret metadata only.
- **Unsealing:** required to start key operations; MUST fail closed if it cannot complete.
- **Recovery:** explicit, policy-defined; for air-gapped/Sovereign (future), Shamir/shard-based
  recovery with M-of-N operators [OPEN — detail later].
- **Backup:** RPK/OMK backups are encrypted and **separately keyed**; stored and restored under
  audit; restoration tested (threat model §7.6).
- [NORMATIVE] Do not claim software custody equals hardware non-exportable custody; each key records
  its `protection_level` (software/hardware/external/customer).

## 7. Access control for key operations

- RBAC + resource-level + **fine-grained crypto-operation** permissions (e.g. `key:encrypt` vs
  `key:export`) [CONFIRMED §12].
- **Key export disabled by default**; enabling it is a policy + audited action [NORMATIVE, §13].
- **Separation of duties** and **multi-person approval** for high-impact ops (revoke, destroy,
  export, RPK rotation) — configurable M-of-N (threat model §7.3).
- **Emergency access:** a controlled, time-boxed, heavily-audited break-glass path; MUST NOT grant
  platform admins silent access to plaintext/private keys [CONFIRMED §12].

## 8. Storage model [NORMATIVE]

- PostgreSQL stores **wrapped key blobs + metadata only** — never plaintext key material
  [CONFIRMED §9.4]. Row-level security enforces tenant isolation.
- **Key metadata (non-secret):** `key_id` (opaque), `key_version`, tenant/org/project scope, purpose,
  algorithm/suite, `protection_level`, lifecycle state, `created_at`, `activated_at`, `expires_at`,
  `rotated_from`, aliases, usage counters (for AEAD limits), audit refs.
- DEKs are typically stored **wrapped alongside the ciphertext** (in the envelope's encapsulation or
  adjacent record), not centrally, to reduce a central honeypot.

## 9. Imported & external keys (future, noted)

BYOK (import customer key material, wrapped in transit), HYOK/customer-managed, and external-KMS
backed keys are **Enterprise** features behind the same provider/lifecycle model (assessment §6.2).
Out of MVP scope; listed so the model accommodates them without redesign.

## 10. Security considerations (see [threat model](01-security-threat-model.md))

- RPK compromise = total compromise → strongest custody, strict access, audit (§7.3).
- Wrapping authenticated to resist substitution/downgrade (§3).
- Per-tenant hierarchies prevent cross-tenant key reuse (TB-4).
- Rotation non-destructive to avoid data loss; destruction irreversible by design.
- Subscription/licence expiry MUST NOT destroy customer keys or block recovery [CONFIRMED §21].
- Go zeroization not guaranteed [RESIDUAL].

## 11. Open items

- [OPEN] Confirm key-wrap decision (§3): AEAD-GCM default + AES-KWP for FIPS, vs AES-KWP everywhere.
- [OPEN] Exact RPK sealing scheme for the software provider; unseal UX for self-hosted/offline.
- [OPEN] Shamir/shard recovery parameters (M-of-N) for air-gapped/Sovereign.
- [OPEN] AEAD per-key usage-limit thresholds and the rotation trigger policy.
- [OPEN] DEK storage layout (in-envelope vs adjacent record) finalization.
- [OPEN] Independent review of custody + hierarchy before implementation (ADR-0002, ADR-0011).

## 12. Acceptance criteria

- [ ] Documented hierarchy with per-key algorithms, wrapping, and persisted forms.
- [ ] Lifecycle states + transitions implemented and audited; `Revoked`/`Destroyed` enforced.
- [ ] Non-destructive rotation verified (old versions decrypt; no orphaned data) by tests.
- [ ] No plaintext key material in DB/config/env/logs (verified by tests + secret scanning).
- [ ] Export disabled by default; multi-person approval on revoke/destroy/export/RPK-rotation.
- [ ] Custody provider interface with MVP software provider; protection level labelled per key.
- [ ] Independent review completed before implementation.

## 13. Maintenance

Living document; update with the custody design, the format freeze, and any incident. Mirror hazards
into the [risk register](risks/).
