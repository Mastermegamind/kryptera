# Kryptera — Architecture & Feasibility Assessment

**A product of MegaMind Technologies LTD**
*Cryptography for a New Era.*

| | |
|---|---|
| **Document** | Initial Architecture & Feasibility Assessment (response to master prompt §32) |
| **Status** | Draft for review — **no production code should be written until §8 decisions are approved** |
| **Date** | 2026-12-04 |
| **Scope** | Parts 1–8 of the First Assignment |
| **Verified against** | Go 1.24 & **Go 1.27** release notes, NIST FIPS 203/204/205, Cloudflare CIRCL, Trail of Bits PQ-Go (Nov 2025) |
| **Revision** | r2 (2026-12-04) — updated for Go 1.27 `crypto/mldsa` (stdlib ML-DSA) and PHP SDK framing |

> **How to read this document.** Statements are tagged for honesty per master-prompt §31:
> **[CONFIRMED]** = stated as a requirement in the master prompt or a verified external fact.
> **[RECOMMENDATION]** = my proposal, open to rejection.
> **[ESTIMATE]** = effort/cost/time figures that are inherently uncertain.
> **[ASSUMPTION]** = something I inferred and need you to confirm.
> **[RISK]** = a hazard to track in the risk register.
>
> I have **not** written any implementation code. This is a research and decision document, as §32 requires.

---

## Part 1 — Project understanding

### 1.1 What Kryptera is

Kryptera is a **crypto-agile cryptographic infrastructure platform**: one coherent system that lets ordinary software teams adopt classical, hybrid, and post-quantum cryptography through standardized, audited building blocks — without becoming cryptographers themselves. It is explicitly **not** a single library or a demo. The defining idea is *crypto-agility*: every encrypted object and signature carries authenticated metadata (algorithm, key id, version, suite, provider) so that algorithms and keys can be rotated, migrated, and deprecated without rewriting applications. That is the feature that makes the "New Era" slogan real rather than decorative.

The honest one-line positioning: **"Vault + a KMS + a signing/PKI service, but PQC-native and crypto-agile from the first byte, open-core, and deployable from a laptop to an air-gapped sovereign installation."**

### 1.2 Target customers

Two distinct motions, which matters for the whole architecture:

1. **Developers / self-hosters (bottom-up, open-source).** Independent devs, startups, SMEs, educational institutions. They adopt the Community edition — Core, SDKs, CLI, local operations. They cost little, create the ecosystem, and feed the funnel. Value: "add real crypto to my app in an afternoon, and don't get stuck on RSA when the world moves to ML-KEM."
2. **Organizations with compliance and custody needs (top-down, commercial).** Healthcare, finance, government/defence, telecoms, large enterprises. They buy Cloud, Enterprise, or Sovereign. Value: centralized key custody, auditability, tenant isolation, HSM integration, and a credible *migration path* off RSA/ECC ahead of "harvest now, decrypt later" and future quantum threats.

MegaMind's own products (CBT, MEOS, etc.) are the **pilot customer** — a controlled, friendly first deployment before any public release. This is a genuine strategic advantage: Kryptera has a real workload to harden against before it faces strangers.

### 1.3 Core value proposition

- **PQC made boring (in the good way).** Standardized ML-KEM / ML-DSA / SLH-DSA behind a high-level API that steers developers to secure defaults.
- **Crypto-agility as a first-class property.** Versioned, self-describing formats; algorithm lifecycle states; downgrade resistance. Migrating a fleet from "classical" to "hybrid" to "PQC" becomes a policy change plus re-encryption, not a rewrite.
- **One trust fabric, many deployment shapes.** The same core runs as managed SaaS, self-hosted, on-prem, offline, and air-gapped. Few competitors cover that whole spectrum credibly.
- **Open-core trust.** The cryptographic core, formats, and verification libraries are open and auditable; the money is in managed infrastructure and enterprise governance — not in hiding the crypto.

### 1.4 How the products relate

Everything sits on **Kryptera Core** (the engine) and the **Provider + Algorithm registries** (agility layer). On top:

```
                         ┌───────────────────────────────┐
                         │  Dashboard / APIs / SDKs / CLI │  (access surfaces)
                         └───────────────┬───────────────┘
   control plane ───────────────────────┼──────────────────────── data plane
  Tenancy · Auth · Authz · Policy ·      │   Keys · Vault · Sign · PKI · Trust
  Billing · Usage · Audit · Admin        │   Gateway · Audit(scan) · Transfer ·
                                         │   Drive · Backup · IoT · Shield · Connect
                         ┌───────────────┴───────────────┐
                         │          KRYPTERA CORE          │
                         │  providers · algorithms · AEAD  │
                         │  KEM · signatures · KDF · RNG    │
                         │  versioned self-describing fmt   │
                         └─────────────────────────────────┘
```

- **Core** → the primitives and formats. Pure library, no server dependency. [CONFIRMED §10: core must not depend on dashboard/billing/cloud.]
- **Keys** → key lifecycle + envelope encryption; the first *service* built on Core.
- **Vault** → secrets (static + dynamic), built on Keys.
- **Sign / PKI / Trust** → signatures, certificate lifecycle, identity — a family sharing key custody from Keys.
- **Gateway / Transfer / Drive / Backup / IoT / Shield / Connect** → application-level products that *consume* Core + Keys + Sign. These are later-phase and demand-gated.
- **Audit (scan)** → a different animal: a discovery/CBOM tool, largely standalone, authorized-assessment only.

The right mental model: **Core + Keys + Sign are the trunk; everything else is branches.** Build the trunk extremely well; grow branches only on validated demand (§9 Phase 9 agrees).

### 1.5 Recommended starting direction — the first five products

Although the master prompt covers the entire future ecosystem, the near-term focus is **five products**, built on the open-source Core and rolled out in sequence (not simultaneously):

```mermaid
graph TD
    CORE["<b>KRYPTERA CORE</b><br/>Open-source foundation"]
    KEYS["Kryptera Keys<br/>Key management"]
    SDK["Kryptera SDK<br/>Developer integration"]
    SIGN["Kryptera Sign<br/>Digital trust"]
    CLOUD["Kryptera Cloud<br/>Commercial services"]

    CORE --> KEYS
    CORE --> SDK
    KEYS --> SIGN
    SDK --> CLOUD

    classDef core fill:#1f7a3d,stroke:#0f3d1f,color:#ffffff,font-weight:bold;
    classDef prod fill:#0d1f14,stroke:#1f7a3d,color:#e8f5ec;
    class CORE core;
    class KEYS,SDK,SIGN,CLOUD prod;
```

*A product of MegaMind Technologies LTD.*

**Read this as a sequence, not a parallel build.** It maps onto the roadmap (§7) as follows, so the dependency order is explicit:

| Product (diagram) | Covers | Phase (§7) | In first MVP? |
|---|---|---|---|
| **Kryptera Core** | Crypto engine, formats, registries | Phase 1 | **Yes** |
| **Kryptera Keys** | Key lifecycle, envelope encryption | Phase 2 | **Yes** |
| **Kryptera SDK** | Go + PHP SDKs, CLI, developer integration | Phases 2–3 | **Yes** (Go SDK + CLI core; PHP per §8.7) |
| **Kryptera Sign** | Digital signatures, verification, digital trust | Phase 4 | No — follows the MVP |
| **Kryptera Cloud** | Managed multi-tenant commercial services | Phase 7 | No — follows public release |

So the **MVP (§6) is the first three** of these five (Core, Keys, SDK/CLI); **Sign and Cloud are the next two steps** after the MVP is built and independently reviewed. Keeping the sequence visible prevents the most common failure mode for a project this size: trying to build all five at once with a small team.

---

## Part 2 — Competitive analysis

### 2.1 Landscape by category

| Category | Incumbents | What they do well | Where Kryptera can differentiate |
|---|---|---|---|
| **Secrets / KMS (self-hostable)** | HashiCorp Vault, OpenBao | Mature secrets engines, dynamic secrets, broad integrations | Vault is *not* PQC-native and its agility story is bolt-on; OpenBao is young. Kryptera: PQC + crypto-agile formats native. |
| **Cloud KMS** | AWS KMS, Google Cloud KMS, Azure Key Vault | Deep cloud integration, HSM backing, compliance | Cloud-locked, closed, limited PQC, no self-host/air-gap. Kryptera: portable across SaaS↔air-gapped, open core. |
| **PQC libraries** | Open Quantum Safe (liboqs), PQShield, Go CIRCL | Reference PQC primitives | These are *libraries*, not infrastructure. Kryptera wraps them in KMS/signing/PKI with lifecycle + policy. |
| **PKI / certificates** | DigiCert, Keyfactor, Entrust, Sectigo | CA operations, cert lifecycle at scale | Heavy, expensive, classical-first. Kryptera: private PKI + hybrid/PQC migration, developer-friendly, open verify libs. |
| **Signing / supply chain** | Sigstore, Google Tink | Modern signing UX, keyless signing, good primitives | Tink is a library; Sigstore is OSS-signing-focused. Kryptera: general signing (docs, firmware, academic certs) + managed custody + offline verify. |
| **PQC migration / discovery** | IBM Quantum Safe, QuSecure, Cloudflare | CBOM, discovery, quantum-safe networking | Enterprise-priced, often consulting-led. Kryptera Audit: open CBOM generator as a developer onramp. |
| **Networking / PQ transport** | Cloudflare, WireGuard ecosystem | PQ TLS at scale | Kryptera Shield/Gateway should *integrate*, not reinvent (prompt agrees — no bespoke VPN). |

### 2.2 Honest competitive reality

- **This is a crowded, well-funded field.** Vault/OpenBao, the three hyperscaler KMSs, and the PKI incumbents are entrenched. Kryptera will **not** win on feature parity against any one of them in year one. [RISK: scope ambition vs. small-team capacity — the single biggest project risk.]
- **The defensible wedge is the *intersection*:** PQC-native **and** crypto-agile **and** open-core **and** deployable across the full SaaS→air-gapped spectrum **and** developer-first. No incumbent occupies all five at once. Vault isn't PQC-native; the cloud KMSs aren't portable; the PKI vendors aren't developer-first or open; the PQC libraries aren't infrastructure.
- **Regional advantage.** A credible, data-sovereign, Nigeria/Africa-headquartered trust platform with Paystack/Flutterwave billing and NDPA-aware design is a real market gap. "Sovereign crypto infrastructure you don't have to route through a US hyperscaler" is a genuine pitch for African governments, banks, and universities. This is arguably Kryptera's strongest near-term go-to-market angle and deserves weight in prioritization.

### 2.3 Realistic differentiation opportunities (ranked)

1. **Crypto-agile, self-describing formats + algorithm lifecycle** — the technical heart; hardest for incumbents to retrofit.
2. **Full deployment spectrum from one codebase** — laptop → self-host → air-gapped sovereign.
3. **Developer-first PQC onramp** — SDKs + CLI + open verify libs + CBOM audit tool as free top-of-funnel.
4. **Regional sovereignty + compliance posture (NDPA/GDPR)** — underserved market.
5. **Integrated signing for education/credentials** — leverages MegaMind's existing CBT/MEOS footprint as a beachhead.

---

## Part 3 — Architecture recommendations

### 3.1 Top-level shape: modular monolith first [RECOMMENDATION — aligns with §10]

Build a **single Go binary, a modular monolith**, with a **separately importable, server-independent cryptographic core library**. Clean internal module boundaries (below) make future service extraction possible without premature microservices.

- **Control plane vs data plane split from day one** (§10, §14). The crypto data-plane (encrypt/decrypt/sign/verify/wrap) must be operable without the billing/dashboard/cloud control-plane being up. This is both a security property (fail-secure) and a commercial one (local ops must not depend on a billing server — §21).
- **The Core library is published and importable on its own** (`kryptera-core`), with **zero dependency** on server, DB, or cloud code.

```
kryptera/                      (monorepo — see §5.2)
├── core/                      # pure crypto engine — no server/db imports
│   ├── aead/   kem/   sign/   kdf/   rng/   hash/   pwhash/
│   ├── format/                # versioned self-describing envelope + signature formats
│   ├── registry/              # algorithm registry + lifecycle states
│   └── provider/              # provider abstraction (iface + software provider)
├── server/                    # modular monolith
│   ├── keys/ vault/ sign/ pki/ trust/      # data-plane services
│   ├── tenancy/ auth/ authz/ policy/        # control-plane
│   ├── audit/ usage/ billing/ notify/
│   ├── storage/                             # S3/fs/pg abstraction
│   └── api/   (REST + gRPC, OpenAPI/proto)
├── cli/                       # kryptera CLI
├── sdk/go/                    # Go SDK (local + remote)
├── sdk/php/                   # PHP SDK
└── docs/  test-vectors/  examples/
```

### 3.2 Technology stack [mostly CONFIRMED by §9; my notes added]

| Layer | Choice | Note |
|---|---|---|
| Backend lang | **Go** (build on **1.27+**) | [CONFIRMED]. 1.24 gave native `crypto/mlkem`, `crypto/sha3`, `crypto/hkdf`, `crypto/pbkdf2`, and FIPS 140-3 module mode; **1.27 (Aug 2026) adds `crypto/mldsa`** (ML-DSA, FIPS 204) plus X.509 and TLS 1.3 ML-DSA support. Target 1.27+ so PQ signatures come from stdlib. |
| HTTP | **net/http (Go 1.22+ routing) or Chi** | [RECOMMENDATION] Start with stdlib routing; add Chi only if middleware ergonomics demand it. Avoid heavy frameworks. |
| Internal/external RPC | **gRPC + Protobuf** for service-to-service and perf-critical; **REST+OpenAPI** for public API | [CONFIRMED §9.1, §15]. |
| DB | **PostgreSQL** | [CONFIRMED §9.4]. Use RLS for tenant isolation defense-in-depth. Never store plaintext secrets/private keys. |
| Migrations | **`golang-migrate` or `goose`** | [RECOMMENDATION] plain SQL migrations, versioned, reversible. |
| Cache/coord | **Dragonfly / Redis-compatible** — *optional in MVP* | [CONFIRMED §9.5] but **defer**: MVP can do rate-limiting and sessions in Postgres. Never cache plaintext key material. |
| Object storage | **S3-compatible + local fs** behind one interface | [CONFIRMED §9.6]. |
| Frontend | **Next.js + React + TS + Tailwind + TanStack Query** | [CONFIRMED §9.3]. Dashboard is proprietary. Keep a **thin server-rendered admin** possible for air-gapped. |
| Rust | **Deferred** to embedded/SDK/perf phases | [CONFIRMED §9.2 "don't add Rust for complexity"]. Not in MVP. |
| Desktop/Mobile | Wails/Tauri; Flutter | Post-MVP (§9.7–9.8). |

### 3.3 Cryptographic provider strategy [RECOMMENDATION — this is the most important technical decision]

Define a **`Provider` interface** in `core/provider`. Ship these implementations in waves:

| Provider | Primitives | Source | When | Confidence |
|---|---|---|---|---|
| **SoftwareProvider (default)** | AEAD (AES-256-GCM, (X)ChaCha20-Poly1305), ML-KEM-768/1024, **ML-DSA-44/65/87**, X25519, ECDH/ECDSA, Ed25519, RSA, SHA-2/3, HKDF, HMAC, Argon2id, PBKDF2 | **Go stdlib** (`crypto/*`, `crypto/mlkem`, **`crypto/mldsa`**, `golang.org/x/crypto` for Argon2id/XChaCha20) | MVP | **High** — all in-stdlib or x/crypto as of Go 1.27. [CONFIRMED available.] |
| **SLHSignProvider** | SLH-DSA (FIPS 205) | **External Go lib** — Cloudflare CIRCL *or* Trail of Bits PQ-Go | when SLH-DSA is needed | **Medium** — still not in stdlib; see [RISK] below. |
| **PKCS11Provider** | HSM-backed keys/ops | `miekg/pkcs11` or vendor | Enterprise phase | Medium. |
| **CloudKMSProvider** | AWS/GCP/Azure KMS as external KEK | cloud SDKs | Cloud/Enterprise | Medium. |
| **TPMProvider** | TPM 2.0 | `go-tpm` | later | Low/later. |

**[RISK — PQC signature dependency, now MEDIUM (was HIGH) — the situation improved]**
Both PQ KEM and ML-DSA signatures are now in the Go **standard library**, which materially de-risks the trunk:
- **ML-KEM** — `crypto/mlkem` since Go **1.24** (FIPS 203). Settled.
- **ML-DSA** — `crypto/mldsa` since Go **1.27** (Aug 2026, FIPS 204): ML-DSA-44/65/87, plus `crypto/x509` and TLS 1.3 ML-DSA signature schemes. **This supersedes the earlier recommendation to depend on CIRCL for ML-DSA** — the stdlib is the maintained, review-backed choice. **Evaluate `crypto/mldsa` first.**
- **SLH-DSA (FIPS 205)** — **still not in stdlib.** If/when SLH-DSA is needed (e.g., a hash-based signature option with conservative assumptions), it requires an external audited provider — **Cloudflare CIRCL** (parts marked experimental) or **Trail of Bits PQ-Go** (Nov 2025, built with explicit side-channel care). Isolate it behind `SLHSignProvider`.

**[CAVEAT — FIPS mode]** `crypto/mldsa` is **not available under the FIPS 140-3 Go Cryptographic Module v1.0.0** — its functions return an error in that mode. So a FIPS-validated build cannot rely on stdlib ML-DSA until a later validated module adds it. This feeds Decision §8.6 (FIPS pursuit) and must be tracked.

**[RECOMMENDATION]** Use stdlib `crypto/mlkem` + `crypto/mldsa` as the default PQ provider. Keep CIRCL / Trail of Bits available behind a provider interface **only** where stdlib doesn't reach (SLH-DSA, or extra parameter sets/functionality). Register ML-KEM and ML-DSA as **Recommended** once an independent review covers Kryptera's *integration and formats* (the standardized primitives themselves are stdlib-backed); keep SLH-DSA **Under review** until its external library is reviewed. **Still do not represent any PQC feature as production-grade before independent review** [CONFIRMED §25].

### 3.4 Self-describing format & agility layer [CONFIRMED §8 — the core differentiator]

Every ciphertext and signature is a **versioned, self-describing envelope** whose header is **authenticated** (AAD for AEAD; signed-attributes for signatures):

```
KryptEnvelope v1  (conceptual)
┌────────────────────────────────────────────────────────────┐
│ magic | format_ver | suite_id | alg_id | key_id | key_ver    │  ← authenticated header
│ provider_id | nonce/iv | kem_encapsulation? | purpose_bind   │
├────────────────────────────────────────────────────────────┤
│ ciphertext … | auth_tag                                       │
└────────────────────────────────────────────────────────────┘
```

Properties required [CONFIRMED §8]: algorithm migration, re-encryption, legacy decryption, **downgrade & algorithm-confusion resistance**, no leakage of unnecessary sensitive metadata, purpose/context binding. Formats get a **spec + test vectors** (`kryptera-test-vectors`) so every SDK interoperates and NIST KATs validate the primitives.

### 3.5 Key hierarchy [RECOMMENDATION — validate against threat model, §13]

```
Root Protection Key (RPK)      ← software (passphrase/KDF) | KMS | HSM | air-gap shards
   └─ Organization Master Key (OMK)   ← one per tenant; wrapped by RPK
        └─ Project/App Key-Encryption Key (KEK)
             └─ Data Encryption Key (DEK)   ← envelope encryption; DEKs wrap data
```

Envelope encryption throughout. DEKs never persist in plaintext; private keys protected at rest; key export disabled by default; key destruction auditable; rotation must not orphan existing data (old key versions retained for decrypt/verify). [All CONFIRMED §13.] **[CONFIRMED honesty rule]:** do **not** claim reliable memory zeroization in Go — Go's GC and value copying make guaranteed zeroization impossible; document this limitation plainly.

### 3.6 Deployment approach [CONFIRMED §20]

- **One binary, config-driven edition.** Community = library+CLI+local; self-hosted server = same binary with server mode; air-gapped = offline licence + signed packages + local RPK (shard-based).
- **MVP ships:** single-binary + Docker + Docker Compose (Postgres). **Defer** Kubernetes/Helm to the self-host/enterprise phase.
- **Fail-secure** (§20): if authorization or key integrity can't be established, security-sensitive operations must fail closed, not open.

---

## Part 4 — Security analysis

### 4.1 Trust boundaries

1. **Client ↔ API** — authn/authz, TLS (hybrid X25519MLKEM768 where supported), request validation.
2. **Control plane ↔ data plane** — admins must **not** auto-gain plaintext/private-key access (§12); separate authorization domains.
3. **Service ↔ key custody** — the RPK boundary. In hardware-backed mode, key material stays inside the HSM/TPM boundary (§13).
4. **Tenant ↔ tenant** — isolation enforced at app, DB (RLS), storage, *and* crypto (separate key hierarchies) layers (§11).
5. **Kryptera ↔ customer plaintext** — in zero-knowledge/local modes, plaintext and decryption keys stay outside MegaMind infrastructure (§14). Managed mode is explicitly *not* zero-knowledge and must never be described as such.

### 4.2 Critical threats (subset of §19, prioritized)

| Threat | Priority | Primary mitigation |
|---|---|---|
| Cross-tenant access | **Critical** | Isolation at every layer + separate key hierarchies + negative-authz tests. |
| Compromised admin / insider | **Critical** | Split control/data plane; admins can't read plaintext; multi-person approval for key ops; audited emergency access. |
| Downgrade / algorithm confusion | **Critical** | Authenticated format headers; policy-enforced minimum algorithms; refuse deprecated algs for new ops. |
| Nonce reuse / weak RNG | **Critical** | Central RNG via `crypto/rand`; nonce-management discipline + usage limits per key; no user-supplied nonces by default. |
| Key export / recovery abuse | High | Export disabled by default; recovery policies explicit + audited; separation of duties. |
| DB / storage / backup compromise | High | Only wrapped keys + ciphertext at rest; backups separately keyed. |
| Harvest-now-decrypt-later | High | Hybrid/PQC KEM for data-in-transit and long-lived data-at-rest. |
| Supply-chain / build-pipeline | High | Dependency pinning, SBOM+CBOM, signed releases, reproducible builds where feasible. |
| Side-channel / timing | Medium | Constant-time primitives from vetted libs; this is a reason to prefer stdlib + reviewed PQC libs over hand-rolled code. |
| DoS / crypto resource exhaustion | Medium | Rate limits, work bounds on expensive ops (Argon2id params, large signatures). |

### 4.3 Key protection requirements (summary)

Private keys encrypted at rest; key ops access-controlled and audited; export off by default; no key material in logs; destruction auditable; rotation non-destructive to existing data; hardware-backed keys stay in-boundary; usage bound to purpose. [All CONFIRMED §13.]

### 4.4 Cryptographic limitations to state honestly [CONFIRMED §4, §31 anti-hype rules]

- **Not** quantum-proof, unhackable, NIST-certified, or FIPS-validated merely by using standardized algorithms.
- PQC algorithms are young; parameter/standard changes remain possible. ML-KEM and ML-DSA are now in the Go stdlib (`crypto/mlkem` 1.24, `crypto/mldsa` 1.27); **SLH-DSA is not yet stdlib** and, where used, carries external-dependency maturity risk. Note stdlib `crypto/mldsa` is unavailable under the current FIPS 140-3 module.
- Go cannot guarantee memory zeroization.
- Managed mode ≠ zero-knowledge ≠ end-to-end; a terminating gateway is not E2E (§6.7).
- Tamper-evident logs have limits (a fully compromised writer can still mislead before detection) — document them (§18).

### 4.5 Independent audit requirements [CONFIRMED §25, §26]

- **No production/pilot use of any crypto feature without independent security review.**
- Required before public release: third-party review of Core (formats, agility, key hierarchy), the PQC provider dependency, and the multi-tenant isolation boundaries.
- Establish responsible disclosure policy, security advisory process, incident response plan before Phase 6 (public release).
- FIPS 140-3: achievable *path* via Go's FIPS 140-3 module mode, but **validation is a formal, costly process** — claim nothing until completed. This is a §8 decision (pursue or not, and when).

---

## Part 5 — Open-core strategy

### 5.1 Public vs proprietary boundary [CONFIRMED §5]

**Open-source (Apache-2.0 proposed):** Core, provider interfaces, encryption/signature **formats**, test vectors, SDKs, CLI, **public verification libraries**, protocol specs, integration examples, developer docs, basic local crypto ops, interop specs.

**Proprietary (MegaMind):** managed cloud, enterprise dashboard, orchestration, billing/subscriptions, advanced governance/compliance reporting, advanced analytics, enterprise integrations, managed cert services, deployment automation, white-label, enterprise support, sovereign deployment management.

**Hard rule [CONFIRMED §5.2]:** basic security protections are **never** deliberately weakened or withheld from community users. The open/closed line is drawn around *operational convenience and scale* (managed hosting, governance, support), **not** around security strength.

### 5.2 Repository strategy [RECOMMENDATION — differs slightly from §23, flagged for approval]

§23 lists many repos but also says "evaluate whether an initial monorepo is more practical" and "don't create unnecessary repositories before stable module boundaries." **I strongly recommend starting with a single monorepo** and splitting out public SDK/verify repos only when boundaries are stable:

- `kryptera` (monorepo, mixed licensing via directory-level LICENSE files): `core/` + `cli/` + `sdk/go/` + `sdk/php/` + `test-vectors/` + `examples/` + `docs/` under **Apache-2.0**; `server/` control-plane proprietary modules under a **separate licence** (see §8).
- Split public packages into their own repos (`kryptera-core`, `kryptera-verify`, `kryptera-sdk-*`, `kryptera-test-vectors`) at **Phase 6** (public release), once the format spec is frozen.
- Keep proprietary `kryptera-cloud/enterprise/sovereign/dashboard/billing` private from the start.

**[RISK/decision]** Mixed-licence monorepo needs clear per-directory licensing and a CLA/DCO. Legal review required before any public push (§31.27 — explicit authorization needed to publish).

### 5.3 Licensing [CONFIRMED proposal = Apache-2.0, subject to legal review]

> ✅ **This is now decided — see [ADR-0001 — Licensing and IP Architecture](decisions/0001-licensing-and-ip-architecture.md)** (Accepted, pending legal review). Summary below; the ADR is authoritative.

- **Apache-2.0** for Core/SDK/CLI/protocol/verify/test-vectors — good patent grant, permissive, maximizes adoption, lets a bank embed the SDK in a proprietary app.
- **BSL 1.1 (→ Apache-2.0 after 4 years)** for the server and service infrastructure (Keys, Vault, Gateway, PKI, Audit) — source-available and auditable, but competing managed/hosted re-hosting is restricted for the conversion window (the HashiCorp/MariaDB/Cockroach pattern). BSL is "source-available," **not** OSI "open source," until conversion.
- **Commercial/proprietary** for Enterprise, Cloud, Sovereign, and the premium products.
- Plus a post-quantum **signed License Manager** (ML-DSA licence files, offline/air-gapped capable) and a **CLA** that lets MegaMind ship contributions in commercial editions without copyright assignment.
- **Open issue OI-1:** Kryptera Sign's **verification** side (verify libraries, offline/QR verify, public verify APIs) must remain **Apache-2.0** per §5.1/§6.4/§23, even though the signing *service* may be BSL/Commercial.

### 5.4 Contributor governance [CONFIRMED §26]

DCO or CLA; code-review requirements; CODEOWNERS; security-sensitive code requires crypto-competent review; semantic versioning; signed releases; SBOM+CBOM published per release.

---

## Part 6 — MVP definition

### 6.1 MVP scope [CONFIRMED §29, lightly sequenced by me]

The MVP is the **first three of the five starting-direction products** (§1.5): **Core**, **Keys**, and the **SDK/CLI** developer surface. Sign and Cloud follow in later phases. A small team can realistically build and *maintain* this. In priority order:

1. **Kryptera Core** — SoftwareProvider on Go **1.27+**: AES-256-GCM + XChaCha20-Poly1305; ML-KEM-768/1024 (`crypto/mlkem`); **ML-DSA-44/65/87 (`crypto/mldsa`)**; Ed25519/ECDSA/X25519/RSA; SHA-2/3, HKDF, HMAC, Argon2id; `crypto/rand`. Algorithm registry + lifecycle states. Versioned self-describing format. NIST KATs + interop test vectors.
2. **PQ signatures** — ML-DSA via **stdlib `crypto/mldsa`** (no external dependency). SLH-DSA deferred until needed (external provider behind `SLHSignProvider`). Register ML-DSA as **Recommended** only after the integration review; otherwise **Under review**.
3. **Kryptera Keys** — generate/rotate/version/revoke/disable/enable/destroy; envelope encryption; software-protected RPK→OMK→KEK→DEK; key metadata in Postgres (wrapped only).
4. **Server** — REST API (OpenAPI) for the §15 core endpoints (keys + crypto encrypt/decrypt/sign/verify/wrap/unwrap/hash + health); request validation; consistent errors; rate limiting.
5. **Auth & authz** — email+password (Argon2id) **and** scoped API credentials for machines; RBAC + resource-level permissions; short-lived tokens. (Passkeys/SSO/OIDC → later.)
6. **Tenant isolation** — Org→Project→App→Resource; separate key hierarchies; Postgres RLS; cross-tenant negative tests.
7. **Audit logging** — structured, never logging secrets/keys; actor/op/resource/keyid/version/alg/result/request-id.
8. **Kryptera CLI** — `init, login, status, encrypt, decrypt, sign, verify, hash, key generate|list|rotate|revoke, algorithms list, policy validate, version`. No secrets via argv/history/logs.
9. **Kryptera Go SDK** — local ops + remote API.
10. **Kryptera PHP SDK** — a **compatibility SDK** for *existing* PHP applications, talking to the remote API (no local PQC in PHP). It is **not** a dependency of Kryptera Core or of the Go-based roadmap — Core and CBT/MEOS are Go-first; PHP exists to let already-deployed PHP apps integrate. Given the planned Go-based CBT architecture, PHP can ship alongside the Go SDK if an existing PHP app needs it, or slip to Phase 3 proper otherwise — it is never on the critical path.
11. **Deployment** — single binary + Docker Compose (Postgres); self-hosted + local modes only.
12. **Docs** — quick-start, API reference (OpenAPI), security guidance, format spec, migration notes.
13. **Automated security testing** — unit, KAT/NIST vectors, negative-authz, cross-tenant isolation, nonce-handling, downgrade-resistance, fuzz on parsers, race detection.

### 6.2 Explicitly **out** of MVP [CONFIRMED §29 "no unnecessary enterprise features"]

Dashboard, billing, Vault dynamic secrets, PKI/CA, Trust, Gateway, Audit-scan, Transfer, Drive, Backup, IoT, Shield, Connect, HSM/PKCS#11, cloud KMS providers, Kubernetes/Helm, SSO/SAML/passkeys, Dragonfly, Rust, mobile/desktop, multi-region. All are post-MVP.

### 6.3 MVP acceptance posture [CONFIRMED §29, §25]

"Suitable for controlled pilot use **after appropriate security review**." The MVP is a pilot candidate for MegaMind CBT/MEOS — **not** a public production claim.

---

## Part 7 — Implementation roadmap

> Effort figures are **[ESTIMATE]s** and assume a **small team: ~3–4 engineers** (2 Go, 1 crypto-literate reviewer, 1 part-time frontend later) plus access to an **independent security reviewer**. Calendar time assumes some parallelism. These are planning aids, not commitments.
>
> The phases below deliver the five starting-direction products (§1.5) in dependency order: **Core** (Phase 1) → **Keys** (Phase 2) → **SDK/CLI** (Phases 2–3) → **Sign** (Phase 4) → **Cloud** (Phase 7). Do not build them in parallel.

| Phase | Deliverables | Depends on | Acceptance criteria | Effort [ESTIMATE] |
|---|---|---|---|---|
| **0 — Research & architecture** (§30 deliverables) | The 30 architecture docs (PRD, SRS, threat model, crypto arch, key mgmt, format spec, API spec, DB arch/ERD, authn/authz, tenancy, licensing, testing, DR, ADRs, risk register, dependency+licence inventory, cost estimate, acceptance criteria, release strategy). | This assessment approved | Docs reviewed & signed off; §8 decisions resolved; threat model complete | 4–7 weeks |
| **1 — Kryptera Core** | Providers, algorithm registry+lifecycle, RNG, AEAD, ML-KEM, signatures, versioned format, serialization, policies, test vectors, interop tests | Phase 0 | NIST KATs pass; format spec frozen v1; downgrade/confusion tests pass; fuzz clean | 8–12 weeks |
| **2 — Keys + server** | Key lifecycle, envelope encryption, secure storage, authn, authz, tenant isolation, audit, REST API, Docker Compose deploy, admin CLI | Phase 1 | Cross-tenant isolation tests pass; fail-secure verified; API contract tests pass; no secrets in logs | 10–14 weeks |
| **3 — Developer ecosystem** | Go SDK, PHP SDK, CLI, docs, examples, public verify lib | Phase 2 | Cross-language interop vectors pass; quick-start reproducible from clean machine | 6–10 weeks (SDKs parallelizable) |
| **4 — Kryptera Sign** | Document/file signing, verification, issuer mgmt, verification portal, revocation, QR, academic-cert integration | Phase 3 + PQ sign maturity | Offline verification works; revocation enforced; signature KATs pass | 8–12 weeks |
| **5 — Internal pilot** | Integrate CBT, MEOS, academic certs, result verification, software signing | Phase 4 + **independent review** | Pilot runs on real workload; security review findings remediated | 6–10 weeks + review lead time |
| **6 — Public OSS release** | Public repos, licences, security policy, contribution guidelines, docs, **signed releases**, test vectors, disclosure channel, public roadmap | Phase 5 + **explicit authorization (§31.27)** | External party can build+verify from source; disclosure process live | 4–6 weeks |
| **7 — Kryptera Cloud** | Multi-tenant cloud, dashboard, managed APIs, usage metering, subscriptions (Paystack/Flutterwave/Stripe), monitoring, onboarding | Phase 6 | Billing isolation from crypto ops verified (§21); tenant data isolation audited | 12–20 weeks |
| **8 — Enterprise** | Vault, advanced key mgmt, HSM/PKCS#11, governance, HA, on-prem, compliance reporting | Phase 7 + demand | HSM keys stay in-boundary; HA failover tested; fail-secure under partition | 16–24+ weeks |
| **9 — Expanded ecosystem** | Trust, PKI, Gateway, Audit, Transfer, Drive, Backup, IoT, Shield, Connect — **demand-gated, not simultaneous** | validated demand | per-product | open-ended |

**Rough path to a reviewable MVP (Phases 0–3): ~7–11 months** with the assumed team. [ESTIMATE — wide bars; crypto work and security review lead times dominate the uncertainty.] Public release realistically **12–18 months** out given the mandatory independent review before pilot and release.

---

## Part 8 — Decisions requiring approval

Each has my recommended option and why. **No production implementation should start until these are resolved (§32).**

1. **Server licence model.** ✅ **RESOLVED → see [ADR-0001](decisions/0001-licensing-and-ip-architecture.md)** (Accepted, pending legal review). Three tiers: **Apache-2.0** (Core/SDK/CLI/protocol/verify/test-vectors), **BSL 1.1 → Apache after 4 yrs** (server, Keys, Vault, Gateway, PKI, Audit), **Commercial/proprietary** (Enterprise, Cloud, Sovereign, etc.), plus a post-quantum (ML-DSA) signed **License Manager** and a **CLA**. *Open items tracked in the ADR:* OI-1 Sign's verification libraries must stay Apache (not fully Commercial); OI-3 repo visibility; OI-4 legal review of the BSL grant/CLA.

2. **PQC signature provider.** *Updated r2 — the landscape changed:* ML-DSA is now in the Go stdlib (`crypto/mldsa`, Go 1.27). **→ Recommend stdlib-first:** use `crypto/mlkem` (KEM) and `crypto/mldsa` (signatures) as the default provider; retain **CIRCL or Trail of Bits behind a provider interface only** for **SLH-DSA** (not in stdlib) or extra functionality. Reason: the stdlib is maintained and review-backed; it removes the earlier CIRCL dependency from the critical path. *Caveat to confirm:* stdlib `crypto/mldsa` is **unavailable under the current FIPS 140-3 module v1.0.0** — if a FIPS-validated build is required (see §8.6), the ML-DSA path needs a separate plan.

3. **Repository strategy.** *Options:* full multi-repo now vs **monorepo first, split at Phase 6.** **→ Recommend monorepo first.** Matches §23's own caution against premature repos; split once the format spec is frozen.

4. **Default symmetric AEAD.** §7.5 names **AES-256-GCM** as the proposed general-purpose default. **→ Recommend confirming AES-256-GCM default, with XChaCha20-Poly1305 as the preferred choice where large/streaming nonces or misuse-resistance matter.** Confirm this is acceptable (vs. a ChaCha-first default on platforms without AES-NI).

5. **Root Protection Key custody for MVP.** ✅ **RESOLVED → see [ADR-0002](decisions/0002-root-key-custody-and-provider-architecture.md).** Pluggable `KeyCustodyProvider` architecture from day one; **software-protected RPK for the MVP**; OS keystore/TPM/PKCS#11/HSM/cloud-KMS/customer/offline added later. Custody implementation requires threat modelling + independent review before coding; software ≠ hardware guarantees (labelled explicitly).

6. **FIPS 140-3 pursuit.** ✅ **RESOLVED → see [ADR-0003](decisions/0003-fips-and-cryptographic-compliance-strategy.md).** "FIPS-conscious, validation deferred": build on Go's FIPS 140-3 module mode, implement **versioned policy profiles** (Standard/Post-Quantum/Hybrid/FIPS-restricted/Legacy/Custom), make **no compliance claims** without evidence. Caveat captured: stdlib `crypto/mldsa` is unavailable under the FIPS module v1.0.0, so a FIPS-restricted profile can't currently offer stdlib ML-DSA.

7. **PHP SDK role.** *Updated r2.* **→ Recommend treating PHP as a *compatibility SDK* for existing PHP applications**, not a dependency of Kryptera Core or the Go-first roadmap. Since CBT/MEOS are planned Go-based, PHP is for already-deployed PHP apps and is never on the critical path: ship it alongside the Go SDK if an existing app needs it, otherwise Phase 3. Confirm whether any current PHP app must integrate at MVP.

8. **Zero-knowledge / E2E scope.** *Options:* exclude from MVP / design a reviewed ZK mode now. **→ Recommend excluding ZK and E2E (and Kryptera Connect) from MVP** entirely; they require separate dedicated security design and review (§6.13, §14). Confirm the pilot needs only managed/local modes.

9. **Primary market & data-residency emphasis.** Where should Phase 7 host, and which compliance regime leads — NDPA-first (Nigeria/Africa sovereignty angle) or GDPR/SOC2-first (global/EU)? This shapes hosting region, billing provider priority (Paystack/Flutterwave vs Stripe), and compliance roadmap. **→ Recommend NDPA + sovereignty as the lead narrative** given MegaMind's base and the market gap identified in Part 2, with GDPR/SOC2 as fast-follow. Needs business sign-off.

10. **Independent security reviewer engagement.** Who/when/budget for the mandatory review before pilot (Phase 5) and release (Phase 6)? **→ Recommend identifying and budgeting the reviewer during Phase 0**, since review lead time is on the critical path and §25/§26 make it non-optional. Needs budget approval.

---

## What I did not do (and will not until approved)

- No implementation code (§32).
- No invented cryptographic constructions, no custom key combiners, no bespoke VPN/messaging protocols (§4, §7.4, §6.12).
- No claims of quantum-proof / unhackable / certified / validated status (§4, §31).
- No repository publication, deployment, or external infrastructure change (§31.27).

## Immediate next step (pending your review)

On approval of the §8 decisions, I propose to begin **Phase 0** by producing the highest-leverage architecture deliverables first, in this order: (1) Security Threat Model, (2) Cryptographic Architecture + Data Format Specification, (3) Key Management Architecture, (4) API Specification, (5) the Risk Register and ADR log — then the remaining §30 documents. I will keep the decision log and risk register live throughout.

---

### Sources (external facts verified for this assessment)

- [Go 1.24 Release Notes](https://go.dev/doc/go1.24) — `crypto/mlkem`, `crypto/sha3`, `crypto/hkdf`, `crypto/pbkdf2`, FIPS 140-3 module.
- [`crypto/mlkem` package docs](https://pkg.go.dev/crypto/mlkem) — ML-KEM-768/1024, FIPS 203.
- [Go 1.27 Release Notes](https://go.googlesource.com/website/+/refs/heads/master/_content/doc/go1.27.md) — new `crypto/mldsa`, X.509 + TLS 1.3 ML-DSA support (Aug 2026).
- [`crypto/mldsa` package docs](https://pkg.go.dev/crypto/mldsa) — ML-DSA-44/65/87, FIPS 204; requires Go ≥1.26; unavailable under FIPS 140-3 module v1.0.0.
- [Cloudflare CIRCL — PQC support](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-support/) and [CIRCL README](https://github.com/cloudflare/circl) — ML-KEM-512/768/1024, ML-DSA-44/65/87, SLH-DSA (parts experimental).
- [Trail of Bits — pure-Go ML-DSA/SLH-DSA, Nov 2025](https://blog.trailofbits.com/2025/11/14/how-we-avoided-side-channels-in-our-new-post-quantum-go-cryptography-libraries/).
- NIST **FIPS 203** (ML-KEM), **FIPS 204** (ML-DSA), **FIPS 205** (SLH-DSA), finalized Aug 2024.
