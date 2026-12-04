# ADR-0002 — Root-key custody
Date: 2026-12-04
Status: Accepted for architecture planning; implementation gated by threat model.
Context: MVP self-hosted custody must be practical without pretending software isolation equals hardware isolation.
Decision: software-protected root custody for MVP, behind a capability-aware provider boundary. Evaluate passphrase-based wrapping, OS keystores and secure operator provisioning. Future TPM, PKCS#11, HSM, external KMS and customer-controlled custody must fit without exporting non-exportable keys.
Alternatives: mandatory HSM or external KMS (stronger isolation but cost and offline constraints); software-only fixed architecture (rejected).
Security/commercial implications: lower entry cost; compromised host/process may expose usable keys. No plaintext root keys in config, environment, DB or logs. Define initialization, sealing/unsealing, rotation, recovery, backup, destruction and emergency access. Do not invent key wrapping constructions.
Dependencies: threat model, reviewed hierarchy and provider capabilities.
Acceptance: documented custody boundaries, recovery drills, fail-closed behavior, authorization and key lifecycle tests; independent review before production.
Reconsider if pilot threat model, customer contract or regulation requires hardware custody.
