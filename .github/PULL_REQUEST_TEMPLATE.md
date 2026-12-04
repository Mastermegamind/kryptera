<!-- Thank you for contributing to Kryptera. Please complete this template. -->

## Summary

<!-- What does this PR change and why? Link the issue/ADR it implements. -->

Closes #

## Type of change

- [ ] Documentation / governance
- [ ] Architecture proposal (ADR)
- [ ] Bug fix
- [ ] Feature
- [ ] Chore / tooling

## Related decisions

<!-- Does this depend on or change an ADR in docs/decisions/? Link it. -->
<!-- Major architectural changes require an APPROVED ADR before merge (see AGENTS.md §2). -->

## Checklist

- [ ] I read [`AGENTS.md`](../AGENTS.md) and followed its rules.
- [ ] No secrets, private keys, or key material are committed; nothing sensitive is logged.
- [ ] No novel/unreviewed cryptographic constructions were introduced.
- [ ] No unsupported compliance claims (FIPS, "quantum-proof", "zero-knowledge", etc.).
- [ ] Secure defaults preserved; failure paths fail closed.
- [ ] Tests added/updated; **I ran them and pasted real output below** (N/A for docs-only).
- [ ] `go vet` / `staticcheck` / `govulncheck` / secret scan clean (once the Go module exists).
- [ ] Docs, SPDX headers, and per-directory `LICENSE` updated as needed.
- [ ] Commits use conventional-commit messages; **signed commits** where possible.

## Security impact

<!-- Does this touch cryptography, keys, auth, tenancy, formats, or parsing?
     If yes, describe the impact. Security-critical changes require the review in
     docs/governance/security-review-policy.md before production release. -->

## Test output / verification

```
<!-- paste real command output, or write N/A with a reason -->
```
