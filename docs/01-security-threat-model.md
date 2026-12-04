# Kryptera — Security Threat Model

**A product of MegaMind Technologies LTD.** *Cryptography for a New Era.*

| | |
|---|---|
| **Document** | Security Threat Model (master prompt §19; §30 deliverable #5) |
| **Version** | v0.1 — DRAFT for review |
| **Date** | 2026-12-04 |
| **Scope** | MVP: Kryptera Core, Keys, API server, auth/authz, CLI, Go SDK — managed + local trust models |
| **Status** | **Living document.** Required to be complete and independently reviewed **before** security-critical implementation ([ADR-0011](decisions/0011-security-assurance.md), [ADR-0002](decisions/0002-root-key-custody-and-provider-architecture.md)). |
| **References** | [Assessment](00-architecture-feasibility-assessment.md) · ADR-0002/0005/0007/0009 · [Risk register](risks/) |

> **Honesty tags** (per master prompt §31): **[CONFIRMED]** requirement/fact · **[ASSUMPTION]**
> to validate · **[RESIDUAL]** risk not fully mitigated · **[OPEN]** unresolved, tracked.
>
> This is an **architecture-phase** threat model for the MVP. It is a draft to be refined against
> the detailed design and completed before coding security-critical components. It does not by
> itself authorize implementation.

---

## 1. Purpose & methodology

Identify what Kryptera must protect, who/what threatens it, where the trust boundaries are, how we
mitigate each threat, and what risk remains. We combine:

- **STRIDE** (Spoofing, Tampering, Repudiation, Information disclosure, Denial of service, Elevation
  of privilege) as the per-boundary lens.
- The **explicit threat list in master prompt §19** (enumerated in §9 below), to ensure coverage.
- **Data-flow / trust-boundary analysis** (§4) and **asset classification** (§3).

Likelihood and impact are rated **Low / Medium / High / Critical** as planning estimates, not
measurements. Mitigations link to the approved ADRs and assessment sections. Hazards are mirrored in
the [risk register](risks/).

## 2. Scope

**In scope (MVP):**
- **Kryptera Core** — primitives (AEAD, ML-KEM, ML-DSA, hashing, KDF, RNG), the versioned
  self-describing format, provider + algorithm registry ([ADR-0005](decisions/0005-cryptographic-provider-strategy.md), [ADR-0007](decisions/0007-symmetric-encryption.md)).
- **Kryptera Keys** — key lifecycle, envelope encryption, RPK→OMK→KEK→DEK hierarchy, software
  custody ([ADR-0002](decisions/0002-root-key-custody-and-provider-architecture.md)).
- **API server** — REST API, request validation, rate limiting.
- **Auth/authz** — email+password (Argon2id), scoped API credentials, RBAC, short-lived tokens.
- **Tenant isolation** — Org→Project→App→Resource; PostgreSQL + RLS; separate key hierarchies.
- **Audit logging**, **CLI**, **Go SDK** (local + remote — [ADR-0008](decisions/0008-sdk-architecture.md)).
- **Trust models:** **managed** and **local** only ([ADR-0009](decisions/0009-security-trust-models.md)).

**Out of scope for this version (future threat models required):** dashboard, billing, Vault
dynamic secrets, PKI/CA, Trust, Gateway, Transfer, Drive, Backup, IoT, Shield, Connect; HSM/PKCS#11/
cloud-KMS providers; **zero-knowledge and end-to-end** models; multi-region; mobile/desktop.

## 3. Assets

| ID | Asset | Classification | Why it matters |
|---|---|---|---|
| A-1 | **Root Protection Key (RPK)** | Critical | Apex secret; wraps all tenant master keys. Compromise = total compromise. |
| A-2 | Organization/Project/App keys (OMK/KEK) & Data Encryption Keys (DEK) | Critical | Protect customer data; per-tenant isolation root. |
| A-3 | Customer private keys (signing/KEM) under management | Critical | Forgery / decryption if exposed. |
| A-4 | Customer plaintext (in managed-mode operations) | High | Confidentiality of customer data in transit through managed ops. |
| A-5 | Secrets/credentials (future Vault; MVP: API credentials, passwords) | High | Account/system takeover. |
| A-6 | Authentication material (password hashes, tokens, API keys) | High | Impersonation, privilege escalation. |
| A-7 | Audit logs | High | Integrity needed for forensics/non-repudiation. |
| A-8 | Key & crypto metadata (algorithm, key ids, policies) | Medium | Integrity binds agility; some confidentiality. |
| A-9 | Tenant data boundaries (isolation state) | Critical | Cross-tenant leakage is catastrophic. |
| A-10 | Software supply chain (deps, build, releases, signing keys) | High | Compromise poisons all downstream. |
| A-11 | Availability of crypto data-plane | Medium–High | Outage blocks customer operations. |
| A-12 | License Manager signing key (future) | High | Forged licences; must live in custody boundary ([ADR-0001](decisions/0001-licensing-and-ip-architecture.md)). |

## 4. System overview & trust boundaries

Control plane (tenancy, auth, authz, policy, audit, billing) is separated from the crypto data plane
(encrypt/decrypt/sign/verify/wrap) [CONFIRMED assessment §10, §14]. Kryptera Core has no dependency
on server/dashboard/billing/cloud.

```
   [Client app / CLI / SDK]
        │  (TB-1: Client ↔ API — TLS, authn/authz)
        ▼
   ┌─────────────────── API server ───────────────────┐
   │  control plane            │   data plane          │
   │  auth · authz · policy ·  │   Keys · crypto ops    │
   │  tenancy · audit          │   (Core library)       │
   └───────┬───────────────────┴───────────┬───────────┘
   (TB-2: control ↔ data plane)   (TB-3: service ↔ key custody / RPK)
           │                                │
           ▼                                ▼
     [PostgreSQL + RLS]              [Key custody provider]
     (TB-4: tenant ↔ tenant)         (software RPK for MVP)
           │
           ▼
     [Object storage (ciphertext only)]
```

**Trust boundaries:**
- **TB-1 Client ↔ API** — untrusted clients; authn/authz, TLS (hybrid X25519MLKEM768 where
  supported), strict request validation.
- **TB-2 Control plane ↔ data plane** — admins must **not** auto-gain plaintext/private keys (§12).
- **TB-3 Service ↔ key custody (RPK)** — the custody boundary; in hardware mode (future) material
  stays in-boundary.
- **TB-4 Tenant ↔ tenant** — enforced at app, DB (RLS), storage, and **crypto** (separate key
  hierarchies) layers [CONFIRMED §11].
- **TB-5 Kryptera ↔ customer plaintext** — managed mode handles plaintext transiently; **not**
  zero-knowledge/E2E and never described as such ([ADR-0009](decisions/0009-security-trust-models.md)).
- **TB-6 Build/release ↔ artifacts** — supply-chain boundary (deps, CI, signing).

## 5. Threat actors

| Actor | Capability | Motivation |
|---|---|---|
| External network attacker | Reach the API; attempt auth bypass, injection, DoS | Data theft, disruption |
| Malicious/compromised tenant | Valid low-priv account; attempts cross-tenant access, abuse | Data theft, escalation |
| Malicious insider / compromised admin | Privileged control-plane access | Exfiltration, sabotage |
| Compromised customer application/endpoint | Holds valid API credentials | Abuse of delegated access |
| Supply-chain attacker | Inject into deps / build pipeline | Broad, stealthy compromise |
| Passive harvester (HNDL) | Capture ciphertext now, decrypt later with a quantum computer | Long-term confidentiality break |
| Future cryptanalytic adversary | Quantum or classical advances | Break classical / weak crypto |

## 6. Security assumptions

- [ASSUMPTION] The host OS, PostgreSQL, and the Go toolchain are patched and not already compromised
  at install time. Software custody cannot protect against a fully compromised host.
- [ASSUMPTION] TLS is correctly terminated with validated certificates; clock is reasonably synced.
- [CONFIRMED] All cryptographic randomness comes from `crypto/rand`.
- [CONFIRMED] Only standardized, reviewed primitives are used; no bespoke crypto ([ADR-0005](decisions/0005-cryptographic-provider-strategy.md)).
- [ASSUMPTION] Operators follow the documented initialization/sealing procedures for the RPK.
- [RESIDUAL] Go cannot guarantee memory zeroization; key material may persist in memory.

## 7. Threat analysis

STRIDE codes: S/T/R/I/D/E. L=Likelihood, I=Impact (planning estimates).

### 7.1 Client ↔ API (TB-1)

| Threat | STRIDE | L | I | Mitigations | Residual |
|---|---|---|---|---|---|
| Credential/token theft; replay of requests | S,E | M | High | Short-lived tokens, scoped API creds, mTLS option, TLS, idempotency + nonce/timestamp on sensitive ops, anti-replay; bind tokens to audience/scope | [RESIDUAL] stolen live token valid until expiry → keep TTL short, support revocation |
| Authn bypass / weak passwords | S,E | M | Critical | Argon2id (benchmarked params), MFA/passkeys (post-MVP), lockout/rate limit, no user enumeration | Medium |
| Injection / malformed input (incl. parser abuse on format) | T,I,D | M | High | Strict validation, parameterized SQL, **fuzzing on all parsers** [CONFIRMED ADR-0011], safe decoders | [RESIDUAL] unknown parser bugs → fuzz + memory-safe Go |
| Information leak via errors | I | M | Medium | Consistent, non-revealing error responses; no secrets/impl detail in messages [CONFIRMED §15] | Low |
| TLS downgrade / weak cipher | T,I | L | High | Modern TLS only; hybrid X25519MLKEM768 where supported; HSTS | Low |

### 7.2 Control plane ↔ data plane (TB-2) & privilege

| Threat | STRIDE | L | I | Mitigations | Residual |
|---|---|---|---|---|---|
| Malicious insider / compromised admin reads plaintext or private keys | I,E | L | Critical | **Admins do not auto-gain plaintext/key access** [CONFIRMED §12]; separate authz domains; multi-person approval for sensitive key ops; audited, controlled emergency access; least privilege | [RESIDUAL] a sufficiently privileged insider with custody access remains a risk → separation of duties, auditing, (future) HSM |
| Privilege escalation via RBAC flaws | E | M | High | Resource-level + fine-grained crypto-op permissions; **negative-authz tests** [CONFIRMED ADR-0011]; deny-by-default | Medium |
| Repudiation of privileged actions | R | M | Medium | Structured audit of actor/op/resource/keyid/result/request-id [CONFIRMED §18]; tamper-evident log (limits documented) | [RESIDUAL] compromised writer can mislead pre-detection |

### 7.3 Key custody / RPK (TB-3)

| Threat | STRIDE | L | I | Mitigations | Residual |
|---|---|---|---|---|---|
| RPK compromise (A-1) | I,E | L | Critical | Software RPK sealed at rest; **never in config/env/DB/logs** [CONFIRMED ADR-0002]; reviewed init/seal/unseal; pluggable to HSM later | [RESIDUAL] host compromise can expose software RPK → documented; HSM in Enterprise |
| Unauthorized key export | I | L | High | **Export disabled by default** [CONFIRMED §13]; export gated + audited; non-exportable hardware keys (future) | Low–Medium |
| Key recovery abuse | E,I | L | High | Explicit, audited recovery policies; multi-person approval; separation of duties | Medium |
| Key substitution / confusion | T,S | M | High | Authenticated key metadata (keyid/version/alg) bound in format; purpose binding; registry checks | Low |
| Key destruction abuse / accidental loss | D | L | High | Auditable destruction; rotation **non-destructive** (old versions retained for decrypt/verify) [CONFIRMED §13]; backup keys protected separately | [RESIDUAL] genuine destruction is irreversible by design |

### 7.4 Tenant ↔ tenant (TB-4)

| Threat | STRIDE | L | I | Mitigations | Residual |
|---|---|---|---|---|---|
| Cross-tenant data access (A-9) | I,E | M | Critical | Isolation at app + **DB RLS** + storage + **separate key hierarchies** [CONFIRMED §11]; **cross-tenant isolation tests** [CONFIRMED ADR-0011]; tenant id bound in every query/authz check | [RESIDUAL] logic bug could bypass one layer → defense-in-depth + tests |
| Cross-tenant via shared cache/DEK reuse | I | L | High | No plaintext key caching without reviewed design [CONFIRMED §9.5]; per-tenant key derivation/domain separation | Low |
| Resource exhaustion affecting other tenants | D | M | Medium | Per-tenant rate limits and quotas; bounded work on expensive ops | Medium |

### 7.5 Cryptographic threats (Core)

| Threat | STRIDE | L | I | Mitigations | Residual |
|---|---|---|---|---|---|
| **Nonce reuse** (esp. AES-GCM) | I,T | M | Critical | Centralized nonce management; **no user nonces by default**; per-key usage limits; XChaCha for high-volume; **nonce-handling tests** [CONFIRMED ADR-0007, ADR-0011] | Low if enforced |
| **Weak RNG** | I | L | Critical | `crypto/rand` only; lint/ban `math/rand` for crypto | Low |
| **Downgrade / algorithm confusion** | T,S | M | High | Authenticated format headers; policy-enforced minimum algorithms; refuse deprecated algs for new ops; **downgrade-resistance tests** [CONFIRMED §8, ADR-0011] | Low |
| Side-channel / timing | I | L | High | Constant-time stdlib/reviewed libs; prefer stdlib over hand-rolled [CONFIRMED ADR-0005] | [RESIDUAL] external SLH-DSA lib side-channels → review before Recommended |
| Immature PQC lib / standard change | T,I | M | High | ML-KEM/ML-DSA via Go stdlib; SLH-DSA behind provider, **Under review**; registry lifecycle states | [RESIDUAL] PQC youth → crypto-agility enables migration |
| Format/parsing memory-safety bug | T,I,D | M | High | Memory-safe Go; fuzzing; strict length checks; versioned format | Low–Medium |
| **Harvest-now-decrypt-later** | I | M | High | Hybrid/PQC KEM for data in transit and long-lived data at rest | [RESIDUAL] data encrypted with classical-only before migration |

### 7.6 Data stores & backups

| Threat | STRIDE | L | I | Mitigations | Residual |
|---|---|---|---|---|---|
| Database compromise | I | M | High | Only **wrapped keys + ciphertext + metadata** at rest; **no plaintext secrets/private keys in PostgreSQL** [CONFIRMED §9.4]; RLS | [RESIDUAL] metadata exposure → minimize sensitive metadata |
| Object storage compromise | I | M | Medium | Ciphertext only; client-side/customer-managed keys where applicable | Low |
| Backup compromise | I | M | High | Encrypted, **separately keyed** backups; integrity verification; restoration tests [CONFIRMED §19, ADR-0011] | Medium |

### 7.7 Supply chain & build (TB-6)

| Threat | STRIDE | L | I | Mitigations | Residual |
|---|---|---|---|---|---|
| Dependency vulnerability / malicious dep | T,E | M | High | Dependency pinning, **`govulncheck`**, licence review, minimal deps [CONFIRMED §24] | Medium |
| Build-pipeline compromise | T,E | L | High | Secure CI, least-priv tokens, **signed releases**, reproducible builds where feasible, **SBOM+CBOM** [CONFIRMED §24, ADR-0011] | Medium |
| Secret leakage in repo/CI/logs | I | M | High | `.gitignore`, **secret scanning**, no secrets in logs, AGENTS.md rules | [RESIDUAL] human error → scanning + review |
| Release signing key compromise | S,T | L | High | Signing key in custody boundary; rotation; (future) hardware backing | Medium |

### 7.8 Availability

| Threat | STRIDE | L | I | Mitigations | Residual |
|---|---|---|---|---|---|
| DoS / crypto resource exhaustion | D | M | Medium–High | Rate limits, quotas, bounded Argon2id params, size/time limits on expensive ops; **fail secure** (fail closed on authz/key-integrity failure) [CONFIRMED §20] | Medium |
| Loss of key service availability | D | L | High | HA/replication/failover (post-MVP); secure recovery of key services; graceful degradation that still fails closed for security-sensitive ops | [RESIDUAL] MVP is single-node |

### 7.9 Out-of-scope-but-noted (future threat models required)

Firmware compromise (IoT), gateway TLS-termination misrepresentation as E2E (§6.7), zero-knowledge/
E2E trust violations (Connect), HSM/PKCS#11 provider threats, multi-region data-residency threats,
dashboard/billing threats. [OPEN] — each requires its own analysis before that component ships.

## 8. Cross-cutting mitigations (summary)

1. **Secure defaults & fail-closed** everywhere security-sensitive [CONFIRMED §20].
2. **Crypto-agility**: authenticated, versioned, self-describing formats; algorithm lifecycle;
   downgrade/confusion resistance ([ADR-0007](decisions/0007-symmetric-encryption.md), assessment §3.4, §8).
3. **Least privilege & separation of duties**; admins can't read plaintext/keys [CONFIRMED §12].
4. **Defense-in-depth tenant isolation** (app/DB/storage/crypto) [CONFIRMED §11].
5. **No secrets/keys in logs**; structured, tamper-evident audit [CONFIRMED §18].
6. **Supply-chain hardening**: pinning, `govulncheck`, secret scanning, signed releases, SBOM+CBOM.
7. **Assurance**: continuous tests + **independent review before pilot and release** [CONFIRMED ADR-0011].

## 9. Coverage of master prompt §19 threat list

External attackers (§7.1) · malicious insiders / compromised admins (§7.2) · compromised customer
apps/endpoints (§7.1, delegated-credential abuse) · cross-tenant (§7.4) · API credential theft
(§7.1) · supply-chain + dependency vulns (§7.7) · database/storage/backup compromise (§7.6) ·
memory disclosure (§6 assumptions, §7.3 residual) · side-channel + timing (§7.5) · replay (§7.1) ·
downgrade + algorithm confusion (§7.5) · nonce reuse + weak RNG (§7.5) · key substitution (§7.3) ·
unauthorized key export + key recovery abuse (§7.3) · DoS + crypto resource exhaustion (§7.8) ·
build-pipeline compromise (§7.7) · harvest-now-decrypt-later + future quantum (§7.5) · firmware
compromise (§7.9, out of scope for MVP). **All §19 items are addressed or explicitly deferred.**

## 10. Residual risks & open items

- [RESIDUAL] Software RPK cannot match hardware guarantees; host compromise exposes it → HSM/TPM in
  Enterprise; label protection level on every key.
- [RESIDUAL] Go memory zeroization is not guaranteed.
- [RESIDUAL] Classical-only data encrypted before PQC migration remains HNDL-exposed.
- [RESIDUAL] Single-node MVP has limited availability guarantees.
- [OPEN] Detailed data-flow diagrams per endpoint, and the final key hierarchy, pending the
  Cryptographic Architecture + Key Management specs (next Phase 0 deliverables).
- [OPEN] Emergency-access and recovery procedures to be fully specified (ADR-0002).
- [OPEN] Independent security review to be scheduled/budgeted in Phase 0 (ADR-0011, Decision #10).

## 11. Maintenance

Update this model whenever the architecture, trust boundaries, or threat landscape change; before
each security-critical component is implemented; and after any incident. Mirror new hazards into the
[risk register](risks/). This model must be **complete and independently reviewed before
security-critical implementation begins** — it does not authorize implementation on its own.
