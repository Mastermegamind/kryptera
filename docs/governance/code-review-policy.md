# Code Review Policy

**A product of MegaMind Technologies LTD.**

## Goals

Catch defects and security issues early; keep the architecture coherent; ensure every change is
understood by more than its author (as the team grows).

## Who reviews

| Change area | Required reviewer |
|---|---|
| Docs / governance | A maintainer |
| General code | A maintainer |
| **Cryptography, key handling, formats, auth, tenant isolation** | A **crypto-competent** maintainer; plus the security-review process before production release |
| Licensing / IP / trademark | Repository owner (MegaMind) |

During the single-maintainer phase, required *approvals* are relaxed in branch protection (see
[development-workflow](development-workflow.md)), but the author must still self-review against
this policy and the [`AGENTS.md`](../../AGENTS.md) checklist, and must seek independent review for
security-critical changes before any production use.

## What reviewers check

- **Correctness:** logic, error handling, edge/failure paths tested as thoroughly as success.
- **Security:** no secrets/keys committed or logged; `crypto/rand` for randomness; no novel
  crypto; secure defaults; fail-closed behavior; no unsupported compliance claims.
- **Crypto specifics:** standardized algorithms via approved providers; authenticated format
  metadata; downgrade/confusion resistance; nonce uniqueness; KATs/NIST vectors present.
- **Architecture:** respects module boundaries and the control/data-plane split; Core stays free
  of server/dashboard/billing dependencies; changes needing an ADR have one.
- **Tests:** present, meaningful, and **actually executed** (output shown).
- **Docs & licensing:** public APIs documented; SPDX headers and `LICENSE` files correct.

## Merge requirements

- CI green (once configured); all conversations resolved; squash merge; linear history.
- Security-critical changes: not merged to a release branch without the review in
  [security-review-policy](security-review-policy.md).

## Reviewer conduct

Be specific, kind, and timely. Prefer blocking only on correctness/security; style issues should
be automated where possible.
