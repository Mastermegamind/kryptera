# Kryptera — Risk Register and Acceptance

Date: 2026-12-04
Status: Phase 0 draft for owner and independent review; not implementation authorization.
Dependencies: 01; ADRs; existing risk register. See [Phase 0 index](README.md), [decision register](../decisions/README.md), [risk register](../risks/README.md).

## 1. Purpose and scope
Maintain canonical risks in docs/risks/README.md and threat register T01–T24; this document defines governance rather than duplicating live status.

## 2. Proposed model and contracts
Risk fields: ID, asset, scenario, inherent impact/likelihood, control, owner, evidence, residual rating, status, review date and acceptance authority. Existing R01–R10 remain open.

## 3. Operational workflow
Identify → assess → assign → mitigate → verify → reassess → accept/avoid/transfer. Review at each phase gate and after material change. Escalate critical risk immediately.

## 4. Security invariants and failure behavior
No assumed residual reduction without evidence. No production with unresolved critical findings; high risk acceptance documented and legally permissible. Risk owners not assigned yet.

## 5. Verification and acceptance evidence
Trace every critical threat to owner/control/test/review; verify overdue actions and acceptance expiry.

## 6. Unresolved decisions and review gates
Named owners, scoring rubric, acceptance authority, review cadence and residual evidence.

No implementation, test execution, legal approval or independent audit is claimed. Changes to approved directions require an ADR; exact standards and provider capabilities must be verified before implementation.
