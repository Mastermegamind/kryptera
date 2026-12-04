# ADR-0008 — SDK architecture

Date: 2026-12-04
Status: Accepted for architecture planning (owner selected option C).
Resolves assessment decision #7.

## Context and decision
Apache-2.0 local and remote SDKs with explicit mode selection and shared reviewed formats. Go local+remote first; PHP remote compatibility early if needed, not a critical dependency. JS/TS, Python, Rust and Dart/Flutter high-priority expansion; Java/Kotlin, .NET, C/C++, Swift later. Local support depends on reviewed providers; generated OpenAPI clients for remote operations where appropriate.

## Alternatives and trade-offs
Remote-only excludes offline use; universal native bindings increase build and memory-boundary complexity.

## Security, commercial implications and acceptance gates
Cross-language vectors, API contract tests, clear custody boundaries, no silent local-to-remote fallback. Exact rollout and binding choices remain open.

## Dependencies and reconsideration
Phase 0 threat model, architecture review and applicable legal/provider evidence. Revisit if requirements, standards, risk or commercial constraints materially change. No production implementation authorized.
