# ADR-012: Security and Signing Model

## Context
Transaction signing is security-sensitive and unrelated to read-only analysis.

## Decision
Keep all key material and signing in external processes or existing wallets. The engine only receives authorization outcomes, never private keys.

## Alternatives
Embedded signers increase credential exposure and expand audit scope. Direct RPC deployment bypasses explicit authorization.

## Advantages
Small trust boundary and secret-safe logs/reports.

## Disadvantages
Future production integrations require signer-specific adapters.

## Risks
External signer compromise remains outside ROOTSHIFT.

## Evidence and References
Official documentation describes gnokey as the wallet and transaction utility. ROOTSHIFT deliberately keeps private-key handling outside its engine.

- https://docs.gno.land/users/interact-with-gnokey
- [Threat model](../THREAT_MODEL.md)
