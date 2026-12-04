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
> code has been written yet**, and none should begin until Phase 0 architecture and threat-model deliverables are approved.
> All ten planning decisions are accepted; see [decision register](docs/decisions/README.md). See [`docs/00-architecture-feasibility-assessment.md`](docs/00-architecture-feasibility-assessment.md).

## Contents

| Path | What it is |
|---|---|
| [`kryptera.md`](kryptera.md) | The master project development prompt (requirements source of truth). |
| [`docs/00-architecture-feasibility-assessment.md`](docs/00-architecture-feasibility-assessment.md) | Architecture & feasibility assessment: vision, competitive analysis, architecture, security, open-core strategy, MVP, roadmap, and accepted planning decisions. |

## Principles

Security & privacy by design · secure defaults · crypto-agility · post-quantum readiness ·
developer-first · open cryptographic standards · vendor neutrality · data sovereignty.

Kryptera uses established, standardized, independently reviewed cryptographic implementations.
It never invents proprietary cryptographic algorithms, and it makes no claim to be
"quantum-proof", "unhackable", NIST-certified, or FIPS-validated.

## Licensing

Licensing is **not yet finalized** and is subject to legal review. The proposed model is
open-core: an Apache-2.0 open-source core (cryptographic engine, formats, SDKs, CLI,
verification libraries, test vectors) with a BSL 1.1 source-available server (pending legal review) and proprietary managed-cloud and enterprise
components. See the assessment (§5, §8) for the open questions.

---

© MegaMind Technologies LTD. All rights reserved pending the adoption of an open-source license.
