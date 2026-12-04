# AGENTS.md — Operating rules for AI coding agents on Kryptera

**A product of MegaMind Technologies LTD.** These instructions are binding on every AI coding
agent (and are good practice for human contributors) working in this repository. They exist so
that all agents follow the same engineering, security, and architectural rules instead of
introducing conflicting implementations. Read this file before making any change.

If anything here conflicts with a task you were given, **stop and ask** rather than guessing.

---

## 1. Project status — READ FIRST

- Kryptera is in the **architecture and governance phase**. **No production cryptographic
  implementation has been approved.** Do not scaffold or write the cryptographic engine, key
  management, or server until the relevant §8 decisions and ADRs are approved and a task
  explicitly authorizes it.
- The source of truth for scope is [`kryptera.md`](kryptera.md) (master prompt) and
  [`docs/00-architecture-feasibility-assessment.md`](docs/00-architecture-feasibility-assessment.md).
- Approved decisions live in [`docs/decisions/`](docs/decisions/) (ADRs). If an ADR does not
  exist or is not `Accepted`, the decision is **not** made — do not assume it.

## 2. Architectural approval requirements

1. **Do not make major architectural changes without an approved ADR.** This includes: adding a
   new service/module boundary, changing the provider or algorithm abstractions, changing the
   on-disk/wire format, adding a database, changing the key hierarchy, or adopting a new
   framework.
2. **Do not silently replace approved technologies** (Go, PostgreSQL, the chosen crypto
   providers, the licence model). Propose changes via an ADR.
3. Preserve the **control-plane / data-plane split** and the rule that **Kryptera Core must not
   depend on the server, dashboard, billing, or cloud**.
4. When a decision materially affects security, licensing, cost, architecture, or business
   strategy, **ask for clarification and present alternatives** — do not decide unilaterally.

## 3. Security restrictions (non-negotiable)

1. **Never invent cryptographic algorithms, key combiners, signature formats, or protocols.**
   Use established, standardized, independently reviewed implementations. Prefer the Go standard
   library (`crypto/mlkem`, `crypto/mldsa`, `crypto/*`); use audited external libraries only
   where stdlib does not reach (e.g. SLH-DSA), isolated behind a provider interface.
2. **Never commit secrets or key material** — no private keys, passwords, API tokens, `.env`
   files, or `*.pem`. These are git-ignored; do not override that. Secret scanning runs in CI.
3. **Never log** plaintext secrets, private keys, passwords, raw tokens, unprotected shared
   secrets, or unnecessary personal data.
4. **Never store unprotected root keys** in config files, environment variables, databases, or
   logs (see [ADR-0002](docs/decisions/0002-root-key-custody-and-provider-architecture.md)).
5. **Use `crypto/rand`** for all cryptographic randomness — never `math/rand`.
6. **Do not weaken secure defaults** to make a feature pass. Fail secure: if authorization or
   key integrity cannot be established, the operation must fail closed.
7. **Make no compliance claims** — do not state or imply "quantum-proof", "unhackable",
   "NIST-certified", "FIPS-validated", or "end-to-end/zero-knowledge" without evidence. Using a
   standardized algorithm does **not** make a build FIPS-validated
   (see [ADR-0003](docs/decisions/0003-fips-and-cryptographic-compliance-strategy.md)).
8. **No crypto feature is "production-ready" because its functional tests pass.** Security-
   critical components require **independent, qualified security review** before production use.
9. Respect the **privacy rule**: do not send the user's or organization's personal data to
   external services without explicit approval.

## 4. Testing standards

- Add tests with every change; **test failure paths as thoroughly as success paths.**
- Cryptographic code requires **known-answer tests / NIST test vectors** and
  **cross-language interoperability vectors** where applicable.
- Required test categories as the code grows: unit, integration, negative-authorization,
  **cross-tenant isolation**, nonce handling, **downgrade resistance**, malformed-input/fuzz on
  all parsers, race detection (`go test -race`), and benchmarks for expensive operations.
- **Never claim tests passed unless they were executed successfully.** Paste real output.
- Run `go vet`, `staticcheck`, `govulncheck`, and secret scanning before opening a PR
  (once the Go module exists).

## 5. Documentation requirements

- Document every public API and every new package.
- Record significant decisions as an **ADR** in `docs/decisions/` using the template structure
  (see any existing ADR). Update the decision register and the feasibility assessment.
- Track new hazards in the **risk register** ([`docs/risks/`](docs/risks/)).
- Keep `LICENSING.md`, SPDX headers, and per-directory `LICENSE` files correct for any new
  component. New open-foundation code is `Apache-2.0`; server code is `BUSL-1.1`; premium code is
  the Commercial licence — confirm against `LICENSING.md`.
- Provide reproducible build/run instructions and migration notes for breaking changes.

## 6. Workflow (see docs/governance/)

- Work on a **feature branch**; open a **pull request** to `main`. Direct pushes to `main` are
  disabled. See [development-workflow](docs/governance/development-workflow.md).
- Prefer **squash merge**; keep history linear. Resolve all review conversations.
- **Signed commits recommended.** Conventional-commit style messages (`feat:`, `fix:`,
  `docs:`, `chore:`, `test:`).
- **Do not merge your own security-critical PRs without the required review**
  (see [code-review-policy](docs/governance/code-review-policy.md) and
  [security-review-policy](docs/governance/security-review-policy.md)).
- **Do not** publish packages, deploy infrastructure, change repository visibility, or finalize
  legally binding licence terms without explicit authorization.

## 7. Transparency

- Report outcomes faithfully. If something failed, was skipped, or is unverified, say so.
- Never report an action as completed unless it was performed and verified.
- Surface known limitations and unresolved security concerns in your summary — do not conceal them.
