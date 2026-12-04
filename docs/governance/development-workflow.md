# Development Workflow

**A product of MegaMind Technologies LTD.** This document defines how changes are made to
Kryptera. It applies to all contributors, human and AI (see [`AGENTS.md`](../../AGENTS.md)).

## Branching model

- **`main` is protected.** No direct pushes. All changes land via pull request.
- Branch from `main` using a descriptive prefix:
  - `feat/…` new capability · `fix/…` bug fix · `docs/…` documentation
  - `chore/…` tooling/governance · `refactor/…` · `test/…`
- Keep branches focused and short-lived.

## Commits

- **Conventional commits** (`feat:`, `fix:`, `docs:`, `chore:`, `test:`, `refactor:`).
- **Signed commits are recommended** (GPG/SSH/`gitsign`). Signing may be required before public
  release.
- Never commit secrets or key material (git-ignored; enforced by secret scanning).

## Pull requests

1. Open a PR to `main`; complete the PR template.
2. CI must pass once configured (build, `go vet`, `staticcheck`, `govulncheck`, tests, secret
   scan). Required status checks are added as they are configured.
3. **Resolve all review conversations** before merge.
4. **Squash merge**; keep a **linear history** (no merge commits).
5. Delete the branch after merge.

## Reviews and the single-maintainer phase

- CODEOWNERS requests review on matching paths (see [`.github/CODEOWNERS`](../../.github/CODEOWNERS)).
- **While there is only one active maintainer**, branch protection does **not** require an
  approving review (required approvals = 0) so the maintainer is not blocked from merging their own
  PRs. The PR flow, status checks, conversation resolution, linear history, and the ban on force
  pushes/deletion **still apply**. Administrator bypass is restricted to the governance exceptions
  noted in branch protection.
- **When additional maintainers join**, raise required approvals to **1+** and, for
  cryptography/security paths, require a crypto-competent reviewer (see
  [code-review-policy](code-review-policy.md)).

## What requires an ADR first

Module/service boundaries, cryptographic provider or algorithm changes, data-format changes, key
hierarchy, database choice, framework adoption, and licensing changes. See
[`docs/decisions/`](../decisions/). Do not implement these without an `Accepted` ADR.

## What must not happen without explicit authorization

Publishing packages, deploying infrastructure, changing repository visibility, finalizing legally
binding licence terms, or beginning production cryptographic implementation.

## Current branch protection status

See the governance pull request and the project report for the exact settings applied and any
GitHub-plan limitations encountered.
