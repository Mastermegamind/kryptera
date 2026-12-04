# ADR-0004 — Repository governance
Date: 2026-12-04
Status: Accepted policy; GitHub enforcement pending verification.
Context: reviewed diffs reduce security regressions; initial team may have one maintainer.
Decision: feature branches and PRs, squash merges, linear history, no direct main pushes/force pushes/deletion, required checks once configured, conversation resolution and restricted bypass. Solo self-review is not independent review. Signed commits recommended.
Alternatives: direct commits (rejected for implementation); mandatory external approval immediately (may deadlock solo work).
Security/commercial implications: traceability and reduced regression risk; enforcement depends on GitHub plan and permissions.
Dependencies: ruleset setup, CI and independent reviewer.
Acceptance: verify actual settings and checks; document exceptions and review evidence.
Reconsider when team size or hosting plan changes.
