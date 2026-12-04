# ADR-0004 — Repository Governance and Development Workflow

| Field | Value |
|---|---|
| **Decision ID** | ADR-0004 |
| **Date** | 2026-12-04 |
| **Status** | **Accepted** |
| **Scope** | How the Kryptera repository is governed and how changes are made |

## Context

Kryptera will mix open-source, source-available, and proprietary code, be worked on by AI agents
and humans, and carry security-critical cryptography. It needs enforced guardrails before any
implementation begins, while not blocking a project that may start with a single maintainer.

## Decision

1. **Protected `main`** — no direct pushes; all changes via pull request; force pushes and branch
   deletion disabled; linear history; **squash merge** as the merge strategy.
2. **Required status checks** once CI exists (build, `go vet`, `staticcheck`, `govulncheck`, tests,
   secret scanning); **required conversation resolution**.
3. **Single-maintainer accommodation** — required approving reviews = **0** while there is one
   active maintainer, so the maintainer is not locked out; raise to ≥1 (and require a
   crypto-competent reviewer on security paths) when the team grows. Administrator bypass is
   restricted beyond that accommodation.
4. **Independent, qualified security review** for security-critical components before production
   release (see [security-review-policy](../governance/security-review-policy.md)).
5. **Governance documents** — [`AGENTS.md`](../../AGENTS.md), [`CONTRIBUTING.md`](../../CONTRIBUTING.md),
   [`SECURITY.md`](../../SECURITY.md), [`.github/CODEOWNERS`](../../.github/CODEOWNERS), PR + issue
   templates, and `docs/governance/*`.
6. **AGENTS.md is binding on all AI coding agents** — architectural-approval, security, testing, and
   documentation rules.
7. **Private vulnerability reporting** — security issues go through a private channel, never public
   issues.
8. **Decision register** (`docs/decisions/`) and **risk register** (`docs/risks/`) are maintained.

## Alternatives considered

1. **No branch protection yet (move fast).** **Rejected:** security-critical crypto project; cheap
   to add guardrails now, costly to retrofit discipline.
2. **Require 1–2 approvals immediately.** **Rejected for now:** would block a solo maintainer;
   adopted later as the team grows.
3. **Enforce admins with no bypass.** **Rejected for now:** would lock out the solo maintainer;
   revisit with more maintainers.

## Technical justification

Branch protection + templates + CODEOWNERS + required checks are the standard, low-cost mechanisms
that make review and CI reliable. Squash + linear history keeps `main` bisectable.

## Security implications

- Prevents unreviewed direct changes to `main`, including to crypto and governance files.
- Secret scanning and `govulncheck` gates reduce the chance of leaked secrets / vulnerable deps.
- Private disclosure prevents zero-day exposure via public issues.

## Commercial implications

- Demonstrable governance supports future SOC 2 / ISO 27001 and enterprise trust.
- Minimal ongoing overhead; mostly one-time setup.

## Known limitations

- **GitHub plan constraints:** branch protection / rulesets availability depends on repository
  visibility and plan. The exact settings applied (and anything unsupported) are reported in the
  governance PR and project report — unsupported settings are **not** claimed as enabled.
- With required approvals = 0, a careless solo maintainer can still self-merge; discipline + CI are
  the compensating controls until more reviewers exist.

## Dependencies

- GitHub repository admin access (owner).
- CI workflows (to turn "required checks" from planned into enforced).

## Acceptance criteria

- [ ] `main` protected: PR required, force-push and deletion blocked, linear history, squash merge.
- [ ] Conversation resolution required; required checks wired once CI exists.
- [ ] Required approvals = 0 during single-maintainer phase; documented.
- [ ] Governance docs and templates present.
- [ ] Private vulnerability reporting documented (and enabled on the repo before public release).

## Conditions for future reconsideration

- Additional maintainers join → raise required approvals; enforce crypto/security reviewers.
- CI matures → make status checks required/blocking.
- Repository visibility/plan changes → re-evaluate rulesets.
