# ADR-0001 — Licensing and Intellectual Property Architecture

| Field | Value |
|---|---|
| **Decision ID** | ADR-0001 |
| **Date** | 2026-12-04 |
| **Status** | **Accepted for architecture planning — legal wording pending review** |
| **Resolves** | Decision #1 in [assessment §8](../00-architecture-feasibility-assessment.md#part-8--decisions-requiring-approval) |

## Context

Kryptera is an open-core product (master prompt §5). We must let developers trust, inspect, and
integrate the cryptographic foundation while protecting MegaMind's commercial managed/enterprise
motion from being re-hosted by a competitor. A single licence cannot do both; a tiered,
multi-licence model is required.

## Decision

A **three-tier licensing architecture**, all owned by MegaMind Technologies LTD:

| Tier | Licence | Scope |
|---|---|---|
| Open-source foundation | **Apache-2.0** | Core, SDKs, CLI, protocol specs, verification libraries, test vectors, examples, docs |
| Source-available server | **BSL 1.1 → Apache-2.0 after 4 years** | Server, Keys, Vault, Gateway, PKI, Audit |
| Proprietary / commercial | **Kryptera Commercial License** | Enterprise, Cloud, Sovereign, Drive, Backup, Connect, Shield; Sign signing *service*; IoT (dual) |

Supporting decisions:
- **BSL parameters:** Licensor = MegaMind; internal-commercial + self-hosting permitted; competing
  managed service / reselling restricted; Change Date = 4 years after each version's first public
  release; Change License = Apache-2.0. (Exact Additional Use Grant wording via counsel.)
- **License Manager:** commercial editions use **post-quantum (ML-DSA) signed licence files**;
  customers verify with a trusted public key only; online/offline/air-gapped activation; feature +
  usage entitlements. An expired licence must **never** destroy keys, lock data, or block recovery
  (master prompt §21).
- **Contributor governance:** a **CLA** (see [`CLA.md`](../../CLA.md)) lets MegaMind ship
  contributions in commercial editions while contributors retain copyright; DCO optional.
- **Trademark:** "Kryptera" and branding retained by MegaMind (see [`TRADEMARK.md`](../../TRADEMARK.md)).
- **Repository:** mixed-licence monorepo; per-directory `LICENSE`, SPDX headers,
  [`LICENSING.md`](../../LICENSING.md) authoritative.

Full parameter tables and the illustrative licence-file JSON are in [`LICENSING.md`](../../LICENSING.md)
and the source proposal.

## Alternatives considered

1. **Apache-2.0 everywhere.** Maximum adoption, OSI open source throughout. **Rejected:** lets a
   hyperscaler offer a competing managed Kryptera with no reciprocity — removes the commercial moat.
2. **AGPLv3 for the server.** Strong copyleft deters SaaS free-riding and *is* OSI open source.
   **Not chosen as primary:** AGPL deters some enterprise adoption and internal use; BSL gives a
   cleaner "internal use free, competing SaaS restricted, converts to Apache later" story. AGPL
   remains a fallback if BSL proves unworkable.
3. **Fully proprietary / closed core.** **Rejected:** contradicts the open-core vision and the
   trust/auditability that cryptographic infrastructure needs.
4. **BSL for the whole stack including Core/SDK.** **Rejected:** the Core and SDKs must be true
   open source (Apache) so developers can embed them in proprietary apps without restriction — that
   is the adoption engine.

## Technical justification

- Apache-2.0 provides a **patent grant** and permissive embedding — a bank can use the Go SDK in a
  proprietary app. Standard for infrastructure libraries; drives adoption and contributions.
- BSL 1.1 is the proven "source-available, converts to OSS" pattern (HashiCorp, MariaDB,
  CockroachDB) that keeps the server auditable while restricting competing hosting for a window.
- ML-DSA-signed licence files reuse Kryptera's own PQC primitives and work offline/air-gapped,
  matching the Sovereign/Embedded deployment models.

## Security implications

- The open Core/verify libraries being auditable **strengthens** trust in the cryptography.
- License Manager signing keys are high-value; signing keys must live in the key-custody boundary
  (ADR-0002), and licence validation must fail safe **without** destroying customer data (§21).
- "Source-available" (BSL) must not be marketed as "open source" — a messaging/compliance risk.

## Commercial implications

- Protects the managed/enterprise revenue motion for the BSL conversion window.
- After the Change Date, the converted Apache-2.0 version cannot be withheld from competitors.
- Requires maintaining three licence texts, a CLA bot, SPDX hygiene, and the License Manager —
  ongoing governance cost.

## Known limitations

- **OI-1:** "Sign = Commercial" conflicts with the master prompt's open **public verification
  libraries / APIs / offline verification** (§5.1, §6.4) and the public `kryptera-verify` repo
  (§23). **Resolution:** Sign's *verification* side stays Apache-2.0; only the signing
  *service/orchestration* is BSL/Commercial.
- **OI-2:** Kryptera Audit (CBOM) is positioned as a free developer onramp; consider Apache-2.0 for
  the CBOM generator CLI specifically.
- **OI-3:** Repo is **public** (owner's explicit choice, 2026-12-04). Licence files added in this
  governance PR are **DRAFT**; terms are not finalized.
- **OI-4:** BSL covenant requires a GPL-compatible Change License; Apache-2.0 is GPLv3- but not
  GPLv2-compatible — counsel must confirm. All BSL/CLA/Commercial wording needs legal review.

## Dependencies

- Qualified licensing counsel (BSL Additional Use Grant, CLA, Commercial Licence, trademark).
- ADR-0002 (custody of License Manager signing keys).
- A CLA signing mechanism (bot) before accepting code contributions.

## Acceptance criteria

- [ ] `LICENSE`, `LICENSING.md`, `LICENSES/*`, `NOTICE`, `CLA.md`, `TRADEMARK.md` present and
      consistent. *(Done in the governance PR, as DRAFT.)*
- [ ] Per-directory `LICENSE` + SPDX headers exist for each component when created.
- [ ] Legal review completed and DRAFT banners removed before any component is distributed under
      BSL/Commercial terms.
- [ ] OI-1 reflected wherever Sign is described.

## Conditions for future reconsideration

- Legal advice that BSL/Apache-change-licence is unworkable → revisit AGPLv3 or MPL-2.0.
- Market/competitive shift making a competing-SaaS restriction unnecessary → consider Apache for
  the server.
- Adoption data showing BSL deters the target developer segment → re-evaluate the open/closed line.
