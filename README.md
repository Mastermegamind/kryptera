# Kryptera

**Cryptography for a New Era.**
*A product of MegaMind Technologies LTD.*

Kryptera is a crypto-agile cryptographic infrastructure platform — classical, hybrid, and
post-quantum cryptography, key management, secrets, digital signatures, and digital trust —
designed to be adopted by ordinary software teams without requiring deep cryptographic
expertise. It is built to run from a developer laptop to a self-hosted server to an
air-gapped sovereign deployment.

> **Status: pre-implementation.** This repository currently holds the project's founding
> master prompt and the initial architecture & feasibility assessment. **No implementation
> code has been written yet**, and none should be until the open decisions in the assessment
> are reviewed and approved. See [`docs/00-architecture-feasibility-assessment.md`](docs/00-architecture-feasibility-assessment.md).

## Contents

| Path | What it is |
|---|---|
| [`kryptera.md`](kryptera.md) | The master project development prompt (requirements source of truth). |
| [`docs/00-architecture-feasibility-assessment.md`](docs/00-architecture-feasibility-assessment.md) | Architecture & feasibility assessment: vision, competitive analysis, architecture, security, open-core strategy, MVP, roadmap, and decisions. |
| [`docs/01-security-threat-model.md`](docs/01-security-threat-model.md) | Security threat model (v0.1 draft): assets, trust boundaries, threat analysis, mitigations, residual risks. |
| [`docs/02-cryptographic-architecture-and-format-spec.md`](docs/02-cryptographic-architecture-and-format-spec.md) | Cryptographic architecture + data format spec (v0.1 draft): providers, registry, key hierarchy, `KryptEnvelope`/`KryptSignature` formats. |
| [`docs/03-key-management-architecture.md`](docs/03-key-management-architecture.md) | Key management architecture + key lifecycle (v0.1 draft): hierarchy, key-wrapping, rotation, custody, access control, storage. |
| [`docs/phase-0/`](docs/phase-0/) | Supplementary Phase 0 deliverables (drafts): PRD, SRS, system architecture, MVP scope, tech stack, API spec, database + ERD, authn/authz, multi-tenancy, deployment, DR, repo/module architecture, testing, audit strategy, dependency inventory, cost, acceptance/release. |
| [`docs/decisions/`](docs/decisions/) | Decision register and Architecture Decision Records (ADRs). |
| [`docs/governance/`](docs/governance/) | Development workflow, code-review and security-review policies. |
| [`docs/risks/`](docs/risks/) | Risk register. |
| [`AGENTS.md`](AGENTS.md) | Binding operating rules for AI coding agents (and humans) on Kryptera. |
| [`LICENSING.md`](LICENSING.md) · [`CONTRIBUTING.md`](CONTRIBUTING.md) · [`SECURITY.md`](SECURITY.md) | Licensing map, contribution guide, security policy. |

## Working here

`main` is protected; changes land via pull request (see [`docs/governance/development-workflow.md`](docs/governance/development-workflow.md)).
All contributors — human and AI — follow [`AGENTS.md`](AGENTS.md).

## Principles

Security & privacy by design · secure defaults · crypto-agility · post-quantum readiness ·
developer-first · open cryptographic standards · vendor neutrality · data sovereignty.

Kryptera uses established, standardized, independently reviewed cryptographic implementations.
It never invents proprietary cryptographic algorithms, and it makes no claim to be
"quantum-proof", "unhackable", NIST-certified, or FIPS-validated.

## Licensing

Kryptera uses a **multi-licence open-core** model (approved for planning in
[ADR-0001](docs/decisions/0001-licensing-and-ip-architecture.md); **legal wording pending review**):

- **Apache-2.0** — Core, SDKs, CLI, protocol specs, verification libraries, test vectors, docs
  (root [`LICENSE`](LICENSE)).
- **BSL 1.1 → Apache-2.0 after 4 years** — server and selected key-management services (DRAFT).
- **Commercial / proprietary** — Enterprise, Cloud, Sovereign, and premium components.

See [`LICENSING.md`](LICENSING.md) for the authoritative component→licence map and the open legal
questions. BSL and Commercial terms in this repo are **DRAFT, not yet in effect**. "Kryptera" and
branding are trademarks of MegaMind Technologies LTD ([`TRADEMARK.md`](TRADEMARK.md)).

---

© 2026 MegaMind Technologies LTD. See [`LICENSING.md`](LICENSING.md) — components are licensed under
Apache-2.0, BSL 1.1 (draft), or the Kryptera Commercial License as noted.
