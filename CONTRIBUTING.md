# Contributing to Kryptera

Thank you for your interest in Kryptera, a product of MegaMind Technologies LTD.

> **Project status:** architecture & governance phase. We are **not** yet accepting
> cryptographic implementation contributions. Architecture proposals, documentation
> improvements, and discussion are welcome.

## Before you start

- Read [`AGENTS.md`](AGENTS.md) — it states the engineering, security, and architectural rules
  that apply to all contributors (human and AI).
- Read the [architecture & feasibility assessment](docs/00-architecture-feasibility-assessment.md)
  and the approved [decisions](docs/decisions/).
- By contributing, you agree your contribution is provided under the repository's licensing
  (see [`LICENSING.md`](LICENSING.md)) and under the [Contributor License Agreement](CLA.md)
  once the CLA is finalized.

## How to propose a change

1. **Open an issue first** for anything non-trivial:
   - Architecture change → use the **Architecture proposal** issue template.
   - Bug → **Bug report** template. Feature → **Feature request** template.
   - **Security vulnerability → do NOT open a public issue.** See [`SECURITY.md`](SECURITY.md).
2. **Discuss and get agreement** before writing code, especially for anything that touches
   cryptography, key handling, formats, or module boundaries. Major changes need an approved
   **ADR** in [`docs/decisions/`](docs/decisions/).
3. **Fork / branch.** Branch from `main`. Use a descriptive name:
   `feat/...`, `fix/...`, `docs/...`, `chore/...`.
4. **Make focused commits.** Conventional-commit style messages. **Signed commits recommended.**
5. **Add tests and docs.** See the testing standards in `AGENTS.md`. Never claim tests passed
   unless you ran them.
6. **Open a pull request** against `main` and fill in the PR template. Resolve all review
   conversations. Security-critical changes require the review described in
   [`docs/governance/security-review-policy.md`](docs/governance/security-review-policy.md).

## What we will not accept

- Novel/unreviewed cryptographic constructions or protocols.
- Code that weakens secure defaults, logs secrets, or stores unprotected key material.
- Changes that make unsupported compliance claims (FIPS, "quantum-proof", etc.).
- Silent replacement of approved technologies or architectural boundaries.

## Code of conduct

Be respectful and constructive. Harassment or abuse is not tolerated. (A formal Code of Conduct
will be added before the public release phase.)
