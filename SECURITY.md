# Security Policy

**A product of MegaMind Technologies LTD.**

Kryptera is cryptographic security infrastructure. We take vulnerabilities seriously.

> **Project status:** architecture & governance phase. There is no production code or deployed
> service yet. This policy is established early so a reporting channel exists from day one.

## Reporting a vulnerability

**Do NOT report security vulnerabilities through public GitHub issues, pull requests, or
discussions.**

Please report privately through one of these channels:

- **GitHub private vulnerability reporting** — use the repository's **Security → Report a
  vulnerability** ("Private vulnerability reporting"). This is the preferred channel.
- **Email (interim)** — contact `hello@megamindtechnologies.com` to arrange a confidential
  reporting channel **before** sending sensitive details. A dedicated `security@` address on the
  project's official domain, with a published PGP/age key, will replace this before public release.

> ⚠️ **TODO before public release:** stand up and publish the dedicated security email address and
> a public encryption key, enable GitHub Private Vulnerability Reporting on the repository, and
> publish a supported-versions policy and response SLA / safe-harbor statement.

Please include, where possible: affected component/version, a description, reproduction steps or
proof of concept, impact assessment, and any suggested remediation. **Do not include live secrets
or customer data** in your report.

## Our commitment

- We will acknowledge your report, keep you informed of progress, and coordinate a disclosure
  timeline with you.
- We follow **coordinated disclosure**: please give us reasonable time to remediate before any
  public disclosure.
- We will credit reporters who wish to be credited.

## Scope

In scope (once implemented): Kryptera Core, server, SDKs, CLI, and official deployment artifacts.
Out of scope: third-party dependencies (report upstream), and theoretical issues without a
practical impact. Denial-of-service testing against any hosted service requires prior written
authorization.

## Independent review

Security-critical components undergo **independent, qualified security review before production
release** (see [`docs/governance/security-review-policy.md`](docs/governance/security-review-policy.md)).
No cryptographic feature is considered production-ready solely because its functional tests pass.
