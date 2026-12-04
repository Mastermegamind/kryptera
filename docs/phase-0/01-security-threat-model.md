# Kryptera — Security Threat Model
Date: 2026-12-04
Status: Phase 0 draft; owner and independent review pending.
Scope: MVP Core, Keys, server, CLI, Go SDK, optional PHP remote SDK; future modes explicitly separated.
Authority: approved ADRs 0001–0011. This document does not approve implementation or certify security.

## 1. Method and objectives
Use STRIDE (spoofing, tampering, repudiation, information disclosure, denial of service, elevation of privilege), abuse cases and data-flow analysis. Protect confidentiality, integrity, availability, authenticity, tenant isolation and recoverability. Rate risks qualitatively by impact and plausible likelihood; ratings below are provisional inherent risks, not measured residual risks. Critical = catastrophic key/tenant compromise; high = substantial compromise or loss; medium = bounded impact. Unknowns remain open until evidence exists.

## 2. Scope and assumptions
MVP: local cryptographic library and managed/self-hosted software custody, REST API, PostgreSQL, CLI and SDK. Single deployment region initially. No production customer data before independent review and remediation. Future HSM, BYOK/HYOK, zero-knowledge, E2EE, cloud orchestration, messaging, plugins and air-gapped product require separate threat models before release. A compromised authorized endpoint can read its own plaintext. A compromised unsealed software custody host may expose usable keys; software custody is not an HSM. TLS protects transport, not a compromised endpoint. No guarantee of metadata confidentiality or availability against unlimited adversaries.

## 3. Assets and actors
| Asset | Required protection |
|---|---|
| Root protection material, organization keys, KEKs, DEKs, private signing keys | Confidentiality, integrity, lifecycle and availability |
| Plaintext, secrets, customer records | Confidentiality, authorized use, minimal retention |
| Ciphertext, envelopes, signatures, public keys | Integrity, authentic context, interoperability |
| Credentials, sessions, service identities | Confidentiality, scoped authorization, revocation |
| Tenant and policy metadata | Integrity, isolation, residency |
| Audit evidence, backups, recovery material | Integrity, availability, confidentiality as applicable |
| Source, dependencies, build pipeline, release keys | Integrity, provenance, restricted access |
Actors: anonymous attacker, malicious tenant, compromised customer application, stolen credential holder, malicious or compromised operator, supply-chain attacker, network adversary, future quantum-capable adversary, accidental operator error. Treat infrastructure operators and database administrators as distinct privileged roles, not inherently trusted for plaintext.

## 4. Data flows and trust boundaries
```mermaid
flowchart LR
  U[Customer application / CLI] -->|TLS authenticated API| A[API and authorization]
  A -->|authorized tenant operation| K[Key service and policy]
  K --> P[Approved crypto provider]
  P --> R[Software root custody]
  K -->|wrapped keys and metadata| D[(PostgreSQL)]
  A -->|redacted events| L[Audit sink]
  D -->|encrypted backup| B[Backup store]
  U -->|explicit local mode| C[Local SDK / provider]
  O[Operator] -->|restricted administration| A
```
Boundaries: endpoint to API; identity to authorization; tenant to tenant; API to provider; process to root custody; service to database; audit/backup to storage; operator to data plane; build to runtime. Local mode never silently calls remote API. Managed operations may process plaintext inside authorized service memory; no plaintext persistence or telemetry. Future regional control plane must not bypass residency restrictions.

## 5. Threat register
| ID | Threat / STRIDE | Inherent | Required controls and verification |
|---|---|---|---|
| T01 | Stolen API token/session (S,E) | High | Scoped short-lived credentials, hashed stored tokens where appropriate, rotation/revocation, rate limits; test expiry and scope |
| T02 | Cross-tenant object access (I,E,T) | Critical | Derive tenant from authenticated context; resource authorization on every operation; DB RLS defense in depth; test all CRUD, batch, export and background paths |
| T03 | Privilege escalation or confused deputy (E) | Critical | Deny default, separate admin/data roles, explicit service identities, scoped delegation; negative role matrix tests |
| T04 | Root custody compromise (I,T) | Critical | Reviewed wrapping, secure provisioning, sealed startup, no plaintext persistence, restricted host access; recovery and compromise drills; disclose unsealed-host residual risk |
| T05 | DB/storage theft or modification (I,T) | High | Envelope encryption, authenticated tenant/key/version context, integrity checks, separate recovery keys; tamper and restore tests |
| T06 | Nonce reuse or usage exhaustion (I,T) | Critical | Per-suite nonce strategy and per-key limits, crash/concurrency safety, rotation; property and restart tests |
| T07 | Downgrade, algorithm confusion, key substitution (T,S) | Critical | Authenticated suite/version/context, allowlists, trusted key resolution, no fallback; negative vectors |
| T08 | Malformed envelope or parser resource exhaustion (D,T) | High | Strict bounded parsing, reject unknown critical fields, size limits, fuzzing; no plaintext before authentication |
| T09 | Weak randomness or KDF configuration (I) | Critical | OS CSPRNG, fail closed on failure, reviewed KDF parameters, domain separation; known-answer and failure tests |
| T10 | Signature forgery, replay or wrong-context verification (S,T) | High | Approved schemes, explicit purpose/context, trusted signer/key lifecycle, replay protection where protocol requires; negative vectors |
| T11 | Network interception or impersonation (S,I,T) | High | Reviewed TLS, certificate validation, no insecure bypass, hybrid TLS where supported and policy-approved; integration tests |
| T12 | Harvest now, decrypt later (I) | High | Data lifetime inventory, approved PQ/hybrid key establishment, migration and rotation plan; distinguish legacy classical data |
| T13 | Secrets in logs, traces, errors, dumps or caches (I) | Critical | Redaction by design, no plaintext keys/tokens, restrict dumps and debug, test log/error paths |
| T14 | Audit deletion or falsification (R,T) | High | Restricted append path, independent retention, integrity evidence and alerting; tamper tests; do not claim immutability against all admins |
| T15 | Key destruction, ransomware or backup failure (D,T) | Critical | Separation of duties for destructive actions, recovery policy, encrypted backups, restore drills; define RPO/RTO before pilot |
| T16 | Dependency/build/release compromise (T,E) | Critical | Pinned reviewed dependencies, protected CI, least-privilege tokens, SBOM, signed artifacts, provenance verification |
| T17 | Crypto API abuse or denial of service (D) | High | Quotas, bounded inputs, concurrency and time limits, tenant fairness; load and failure tests |
| T18 | Provider mismatch or false FIPS claim (T) | High | Capability checks, exact version/module evidence, policy rejection; test unsupported suites |
| T19 | Side-channel or memory disclosure (I) | High | Reviewed constant-time implementations where required, minimize key lifetime, isolate processes; specialist review; no guaranteed Go zeroization |
| T20 | Unauthorized region transfer (I) | High | Region-bound storage/keys/logs/backups, explicit transfer policy; future regional deployment tests |
| T21 | Local-to-remote or trust-model downgrade (I,T) | Critical | Explicit mode and custody selection, no silent fallback, clear API semantics; cross-mode rejection tests |
| T22 | Recovery or administrative bypass (E,I) | Critical | Restricted recovery roles, approval and audit, no hidden backdoor, emergency access documented and tested |
| T23 | Licence/billing outage blocks recovery (D) | High | Separate control/data planes; preserve authorized recovery and export policy; offline grace and failure tests |
| T24 | Public repository disclosure (I) | High | Licence/access boundaries, secret scanning, no proprietary material or customer data in public repos |

## 6. Required security architecture
Authorization: deny by default, authenticate every remote request, validate tenant and resource scope, separate platform administration from key use, prevent TOCTOU on destructive actions. RLS supplements rather than replaces service authorization.
Custody: define initialization, sealing/unsealing, rotation, revocation, destruction, recovery and emergency access. Non-exportable means enforced within the stated provider boundary, not absolute resistance to host compromise. Do not invent wrapping or hybrid combiners.
Crypto: AES-256-GCM default; reviewed alternatives under policy. ML-KEM establishes keys, not bulk encryption. Define authenticated envelope metadata, nonce limits, streaming framing and signature context in separate specifications. Verify exact Go/provider capabilities and standards before selection.
Operations: fail closed on missing policy/provider or unavailable custody; distinguish transient errors from authorization denial. Avoid logging sensitive input. Restrict network and process privileges. Document audit sink failure policy and recovery objectives before pilot.
Supply chain: review dependency licences, provenance, CI permissions, release signing and update verification. No production secrets in CI or test fixtures.

## 7. Verification and release gates
Phase 0: approve threat model, data flows, custody architecture, API authorization matrix, format specification, risk owners and reviewer budget.
Core: known-answer tests, cross-provider vectors, fuzz parsers, tamper/downgrade rejection, nonce and concurrency tests.
Server: cross-tenant negative tests, credential lifecycle, recovery/restore, audit redaction, resource exhaustion, policy failure and destructive-operation authorization.
Pilot: independent qualified review of critical boundaries, remediation and retest, documented residual risk acceptance, incident response and recovery drill. No unresolved critical findings; high findings require remediation or explicit documented risk acceptance where legally and contractually permissible.
Public release: signed artifacts, SBOM, disclosure channel, release review and evidence. Major cryptographic changes require targeted re-review.
Future modes: dedicated threat models, protocol review and independent assurance before claims or production use.

## 8. Open decisions and residual risks
- Exact root provisioning/wrapping and recovery design; host compromise remains a material limitation.
- Exact provider/toolchain versions, validated module boundaries and algorithm suites.
- Nonce allocation, usage limits, envelope and streaming formats; no implementation until reviewed.
- Tenant authorization matrix, audit failure policy, retention, RPO/RTO and operator approval rules.
- Independent reviewer, budget, pilot data classification and legal obligations.
- Region selection and cross-border transfer controls; future endpoint/key directory trust for E2EE.
- Repository protection and licensing approval remain outstanding.
Risk owners and acceptance authority must be assigned before pilot. This draft is not an audit, certification, penetration test or proof of security.

## 9. Reference baseline (verify current revisions during Phase 0)
NIST FIPS 203/204/205; NIST SP 800-57 key management; NIST SP 800-38D GCM; RFC 8439 ChaCha20-Poly1305; RFC 8452 AES-GCM-SIV; OWASP ASVS and API Security; NIST SSDF SP 800-218. References are design inputs, not evidence of compliance.
