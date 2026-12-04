# Phase 0 — Research & Architecture (supplementary deliverables)

**Status:** drafts for owner + independent review. **No production implementation is authorized.**
All ten planning ADRs are accepted (see the [decision register](../decisions/README.md)).

This folder holds the broader §30 architecture deliverables (product/system/platform/governance).
The **core cryptographic deliverables live at the top of `docs/`** in the canonical structure; the
table below maps every §30 item to where it lives so there is a single source of truth.

> **Note on in-doc references.** Some documents here carry informal `Dependencies: NN` notes using the
> original Phase 0 numbering (01–09). Those numbers map to the canonical documents as shown below
> (our `docs/02` consolidates 02–07; `docs/03` consolidates 08–09). These notes are advisory, not links.

## Document map

| # (§30) | Document | Location |
|---|---|---|
| 01 | Security Threat Model | [`../01-security-threat-model.md`](../01-security-threat-model.md) ✅ canonical |
| 02–07 | Cryptographic Architecture, Algorithm Registry, Provider Interface, Policy Engine, Encrypted Data Format, Signature Format | [`../02-cryptographic-architecture-and-format-spec.md`](../02-cryptographic-architecture-and-format-spec.md) ✅ canonical (consolidated) |
| 08–09 | Key Management Architecture, Key Lifecycle | [`../03-key-management-architecture.md`](../03-key-management-architecture.md) ✅ canonical (consolidated) |
| 10 | Product Requirements Document | [10-product-requirements.md](10-product-requirements.md) |
| 11 | Software Requirements Specification | [11-software-requirements.md](11-software-requirements.md) |
| 12 | System Architecture | [12-system-architecture.md](12-system-architecture.md) |
| 13 | MVP Scope Specification | [13-mvp-scope.md](13-mvp-scope.md) |
| 14 | Technology Stack Specification | [14-technology-stack.md](14-technology-stack.md) |
| 15 | API Specification | [15-api-specification.md](15-api-specification.md) |
| 16 | Database Architecture | [16-database-architecture.md](16-database-architecture.md) |
| 17 | Entity Relationship Model | [17-entity-relationship-diagram.md](17-entity-relationship-diagram.md) |
| 18 | Authentication Architecture | [18-authentication-architecture.md](18-authentication-architecture.md) |
| 19 | Authorization Architecture | [19-authorization-architecture.md](19-authorization-architecture.md) |
| 20 | Multi-Tenancy Architecture | [20-multi-tenancy.md](20-multi-tenancy.md) |
| 21 | Deployment Architecture | [21-deployment-architecture.md](21-deployment-architecture.md) |
| 22 | Disaster Recovery Architecture | [22-disaster-recovery.md](22-disaster-recovery.md) |
| 23 | Repository & Module Architecture | [23-repository-module-architecture.md](23-repository-module-architecture.md) |
| 24 | Licensing Architecture | [`../../LICENSING.md`](../../LICENSING.md) + [ADR-0001](../decisions/0001-licensing-and-ip-architecture.md) ✅ canonical |
| 25 | Testing Strategy | [25-testing-strategy.md](25-testing-strategy.md) |
| 26 | Security Audit Strategy | [26-security-audit-strategy.md](26-security-audit-strategy.md) |
| 27 | Risk Register | [`../risks/README.md`](../risks/README.md) ✅ canonical |
| 28 | Dependency & Licence Inventory | [28-dependency-licence-inventory.md](28-dependency-licence-inventory.md) |
| 29 | Operational Cost Estimate | [29-operational-cost-estimate.md](29-operational-cost-estimate.md) |
| 30 | Acceptance Criteria & Release Strategy | [30-acceptance-release-strategy.md](30-acceptance-release-strategy.md) |

## Provenance

Documents 10–30 here were ported from a parallel drafting effort (closed PR #3) into the established
structure, with the overlapping items (01–09, 24, 27) dropped in favour of the canonical versions
above. They are **initial specifications, not final wire/API/DDL contracts**, and are subject to the
same review and implementation gates as the rest of Phase 0.

## Review sequence

Review 10–14 for scope; 15–22 for platform boundaries; 23, 25, 26, 28–30 for governance and release
evidence. The canonical crypto/custody documents (`docs/01`–`03`) and the ADRs remain authoritative;
resolve the open items in each before implementation approval.
