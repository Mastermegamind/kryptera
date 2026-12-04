# Phase 0 — Research and Architecture

Status: started; all ten planning ADRs accepted. No production implementation authorized.

| Deliverable | Status | Dependency |
|---|---|---|
| [Security Threat Model](01-security-threat-model.md) | Draft for review | ADRs |
| [Cryptographic architecture](02-cryptographic-architecture.md) | Draft for review | Threat model |
| [Algorithm registry](03-algorithm-registry.md) | Draft for review | Crypto architecture |
| [Provider interface](04-provider-interface.md) | Draft for review | Algorithm registry |
| Cryptographic policy engine | Pending | Registry and provider interface |
| Encrypted data and signature formats | Pending | Registry and provider review |
| Key management architecture | Pending | Threat model, crypto design |
| API and authorization specification | Pending | Key architecture |
| Remaining Phase 0 deliverables | Pending | Reviewed foundational specifications |

Review threat model before approving cryptographic formats or custody design. Track unresolved risks in ../risks/README.md. Independent reviewer and budget remain pending.
