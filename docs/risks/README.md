# Kryptera Risk Register

Living record of project and security risks. Likelihood/Impact: Low / Medium / High.
Update as risks change; link mitigations to ADRs, policies, and the assessment.

| ID | Risk | Likelihood | Impact | Mitigation | Owner | Status |
|---|---|---|---|---|---|---|
| R-001 | **Scope ambition vs. small-team capacity** — attempting too many products at once. | High | High | Trunk-first (Core→Keys→SDK); demand-gate branches; MVP = first 3 of 5 products. (Assessment §1.5, §6) | Owner | Open |
| R-002 | **PQC maturity / external-dependency risk** — ML-DSA/SLH-DSA libs and standards still evolving. | Medium | High | ML-KEM+ML-DSA via Go stdlib; SLH-DSA behind a provider; register PQC as Under review until independent review. (ADR-0003, assessment §3.3) | Crypto lead | Open |
| R-003 | **Root-key compromise** — RPK is the apex secret. | Low | Critical | Pluggable custody; software RPK reviewed; threat model + independent review before coding; never store unprotected. (ADR-0002) | Security | Open |
| R-004 | **Cross-tenant data leakage.** | Medium | Critical | Isolation at app/DB(RLS)/storage/crypto layers; separate key hierarchies; negative-authz + isolation tests. (Assessment §4, §11) | Eng | Open |
| R-005 | **Downgrade / algorithm confusion.** | Medium | High | Authenticated format headers; policy-enforced minimum algorithms; downgrade-resistance tests. (Assessment §3.4, §8) | Crypto lead | Open |
| R-006 | **False compliance claims (FIPS/"quantum-proof").** | Medium | High | AGENTS.md ban; security-review-policy; evidence required. (ADR-0003) | Security | Open |
| R-007 | **Licensing/legal exposure** — BSL change-licence GPL compatibility; "competing service" wording; CLA validity. | Medium | Medium | DRAFT banners; legal review before distribution. (ADR-0001 OI-4) | Owner | Open |
| R-008 | **Public repo before terms finalized** — repo is public with DRAFT licence terms. | Low | Medium | DRAFT markers; no implementation/source yet; option to revert to private. (ADR-0001 OI-3) | Owner | Open |
| R-009 | **Secret leakage via commits/logs.** | Medium | High | `.gitignore`, secret scanning in CI, AGENTS.md rules, no secrets in logs. | Eng | Open |
| R-010 | **Supply-chain / build-pipeline compromise.** | Low | High | Dependency pinning, `govulncheck`, SBOM+CBOM, signed releases, reproducible builds where feasible. (Assessment §4.2) | DevSecOps | Open |
| R-011 | **Independent security review on critical path** — review lead time delays pilot/release. | Medium | Medium | Identify & budget reviewer in Phase 0. (Decision #10) | Owner | Open |
| R-012 | **Single-maintainer bus factor / self-merge of security code.** | Medium | Medium | CI gates + security-review-policy; raise required approvals as team grows. (ADR-0004) | Owner | Open |

## Adding a risk

Append a row with the next `R-0NN` id, set Status `Open`, and link its mitigation to an ADR,
policy, or assessment section. Close risks with a note rather than deleting them.
