# ADR-010: GitHub Actions Integration

## Context
CI needs deterministic preflight gating.

## Decision
Provide a pinned action wrapper that invokes the CLI and uploads machine-readable results; no deployment or signing by default. Pin third-party actions to immutable commit SHAs, grant minimum workflow permissions, avoid secrets on untrusted pull requests, and sanitize uploaded artifacts.

## Alternatives
Embedding logic in YAML duplicates rules and is less portable.

## Advantages
Native CI integration and portable CLI core.

## Disadvantages
Action maintenance and version pinning add work.

## Risks
Workflow secrets could leak to child processes or logs.

## Evidence and References
GitHub recommends pinning actions and minimizing token permissions. ROOTSHIFT adds the stronger product constraint that untrusted pull requests receive no signing secrets.

- https://docs.github.com/en/actions/security-for-github-actions/security-guides/security-hardening-for-github-actions
- [Threat model](../THREAT_MODEL.md)
