# Kryptera — Acceptance Criteria and Release Strategy

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: All Phase 0 documents. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Stage gates separate architecture approval, implementation, synthetic pilot, real-data pilot and public/commercial release. Draft documentation completion is not production readiness.

## 2. Proposed model and contracts
Phase 0: reviewed 30-document package, ADRs, threat model, exact suites/providers, custody and formats, risk owners, reviewer budget, licence and repository controls. Phase 1–3: tested Core/server/SDK, vectors and recovery. Phase 5: independent review/remediation.

## 3. Operational workflow
Release candidate → evidence review → signed artifacts/SBOM → approval → controlled rollout → monitoring/rollback. Version compatibility, migration and revocation safety required. Public source release only after legal approval.

## 4. Security invariants and failure behavior
No unresolved critical findings, false certification, unapproved publication/deployment or rollback that restores revoked policy. Licence expiry cannot prevent authorized recovery.

## 5. Verification and acceptance evidence
Checklist with named approver, evidence links, test results, security findings, recovery drill, release digest and residual risks. No gates marked passed without evidence.

## 6. Unresolved decisions and review gates
Exact acceptance thresholds, approvers, reviewer, release cadence, support policy and legal clearance.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
