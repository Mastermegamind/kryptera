# ADR-0001 — Kryptera Licensing and Intellectual Property Architecture

| | |
|---|---|
| **Status** | **Accepted — pending legal review** (binding once a qualified licensing lawyer signs off the BSL grant, CLA, and trademark terms) |
| **Date** | 2026-12-04 |
| **Deciders** | MegaMind Technologies LTD (owner) |
| **Resolves** | Decision #1 (Server licence model) in `docs/00-architecture-feasibility-assessment.md` §8 |
| **Supersedes** | The open question in assessment §5.3 |

## Context

Kryptera is an open-core product (master prompt §5). We must let developers trust, inspect,
and integrate the cryptographic foundation while protecting MegaMind's commercial managed/
enterprise motion from being re-hosted by a competitor. A single licence cannot do both;
a tiered, multi-licence model is required. This ADR records the chosen model. It extends and
makes concrete the recommendation in assessment §8.1 (Apache core + source-available server).

## Decision

A **three-tier licensing architecture**, all owned by MegaMind Technologies LTD:

| Tier | Licence | Scope |
|---|---|---|
| **Open-source foundation** | **Apache License 2.0** | Core, SDKs, CLI, protocol specs, verification libraries, test vectors |
| **Source-available server** | **Business Source License 1.1** | Self-hosted cryptographic server, key-management service infrastructure, selected services — usage-restricted, **converting to Apache-2.0 four (4) years after each release** |
| **Proprietary / commercial** | **Kryptera Commercial License** / proprietary | Enterprise, Cloud, Sovereign, advanced governance, billing, commercial integrations |

### Per-product licence allocation (proposed)

| Product | Licence |
|---|---|
| Kryptera Core, SDKs, CLI, Protocol, Verify, Test Vectors | **Apache 2.0** |
| Kryptera Server, Keys, Vault, Gateway, PKI, Audit | **BSL 1.1** (→ Apache-2.0 after 4 yrs) |
| Kryptera Sign | **Commercial** — *see Open Issue OI-1: the verification half must stay Apache* |
| Kryptera Cloud | Proprietary |
| Kryptera Enterprise, Sovereign, Drive, Backup, Connect, Shield | Commercial |
| Kryptera IoT | Dual licensing |

> Allocations are **proposed** and adjustable as products mature.

### BSL 1.1 parameters (proposed — exact wording via the Additional Use Grant, lawyer-reviewed)

| Parameter | Value |
|---|---|
| Licensor | MegaMind Technologies LTD |
| Licensed work | Kryptera Server and selected services |
| Personal / educational / internal-commercial use / self-hosting | **Allowed** (under defined terms) |
| Offering a **competing managed/hosted service** or reselling the server | **Restricted** |
| Change date | **4 years** after the applicable release |
| Change licence | **Apache 2.0** |
| Commercial exceptions | Available from MegaMind |

Acknowledged limitation: after the change date, the converted version is Apache-2.0 and
competitors' commercial use of *that* version cannot be prevented.

### Commercial licence activation — "Kryptera License Manager"

Enterprise deployments use **post-quantum signed licence files** (ML-DSA, e.g. ML-DSA-87):
the customer's server verifies with a trusted **public** key only — no MegaMind private key,
no permanent internet connection required. Supports online/offline/air-gapped activation,
per-org and per-deployment licences, subscription/perpetual/trial, feature + usage
entitlements, renewal, revocation, optional hardware binding, grace periods, signed files.

**Hard rule [CONFIRMED master prompt §21]:** an expired licence must **never** destroy customer
keys, permanently lock encrypted data, or block legitimate data recovery. Offline revocation
is not instantaneous → rely on expiry dates + controlled revocation-list updates.
The illustrative licence-file JSON is retained in the source proposal; production must use an
unambiguous standardized signing representation, trusted issuer keys, key rotation, strict validation.

### Contributor & trademark governance

- **CLA required** (DCO optional/complementary). The CLA must grant MegaMind the rights to
  include community contributions in **commercial** editions **without** forcing contributors
  to assign copyright. Patent grants included where appropriate.
- MegaMind-owned code stays MegaMind property; contributors retain copyright unless assigned.
- **Trademark** ("Kryptera", branding) retained by MegaMind (separate from the code licences).

### Repository layout (mixed-licence monorepo)

Root `LICENSE`, `LICENSING.md`, `NOTICE`, `SECURITY.md`, `CONTRIBUTING.md`, `CLA.md`,
`TRADEMARK.md`; a `LICENSES/` folder holding `Apache-2.0.txt`, `BSL-1.1.txt`, `Commercial.txt`;
and a **per-directory `LICENSE`** under `core/ sdk/ cli/ protocol/ server/ enterprise/ cloud/`.
Use **SPDX** identifiers in source headers. `LICENSING.md` explains which licence applies where.

## Open issues / deviations to resolve before this is binding

- **OI-1 — "Kryptera Sign = Commercial" conflicts with the open-source commitment.** The master
  prompt makes **public verification libraries**, **public verification APIs**, and **offline
  verification** open-source (§5.1, §6.4) and lists `kryptera-verify` as a **public** repo (§23);
  assessment §1.5/§6 also treat Sign as a near-term product with an open verify path.
  **Resolution:** split Sign — the **verification side** (`kryptera-verify`, offline/QR verify
  libraries, public verify APIs) stays **Apache-2.0**; the **signing *service*/orchestration**
  (issuer management, managed custody, workflows) may be **BSL/Commercial**. Do not ship Sign
  as fully Commercial. *(Recommend adopting this split.)*
- **OI-2 — Kryptera Audit as a developer onramp.** Assessment Part 2.3 positions the CBOM/discovery
  tool as a free top-of-funnel. BSL still allows free self-hosted use, so the onramp largely
  survives, but consider Apache-2.0 for the **CBOM generator CLI** specifically if adoption is the goal.
- **OI-3 — Repository visibility vs. this ADR.** This proposal (and prudence) say keep the repo
  **private until terms are finalized**; the repo was made **public** on 2026-12-04 at the owner's
  explicit request. It currently has **no LICENSE file**, so everything is "all rights reserved"
  by default. Decide: (a) revert to private until legal review, or (b) stay public and add
  `LICENSE` + `LICENSING.md` promptly so the Apache-licensed parts are actually usable. There is
  no implementation source in the repo yet, so exposure is currently low.
- **OI-4 — Legal review scope.** BSL Additional Use Grant wording, "competing service" definition,
  change-date mechanics, the Commercial Licence text, and the CLA all require a qualified
  licensing lawyer before adoption.

## Consequences

- Developers can embed the Apache-2.0 Core/SDK in proprietary applications (e.g. a bank's internal
  app) with a patent grant and no copyleft obligation — maximizes adoption.
- The server is source-available and auditable but protected from competing-SaaS re-hosting for
  4 years, then becomes Apache-2.0 — the HashiCorp/MariaDB/Cockroach pattern.
- BSL is **not** OSI-recognized "open source" until conversion — messaging must say
  "source-available," not "open source," for BSL components.
- Requires maintaining three licence texts, per-directory LICENSE files, SPDX headers, a CLA bot,
  and (for commercial editions) the License Manager — ongoing governance cost.
