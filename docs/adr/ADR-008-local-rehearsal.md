# ADR-008: Local Rehearsal Using gnodev

## Context
gnodev can deploy local workspaces and replay transactions/genesis state.

## Decision
Use gnodev in a throwaway local process for rehearsal. Support pinned package/source and transaction/genesis inputs. Bind RPC to loopback, use no production keys, and disable unsafe endpoints; validate the exact flags against the pinned release before use. The MVP adapter process is isolated and does not receive signing credentials.

## Alternatives
Local Go VM embedding may duplicate setup and signing. Production replay would violate safe defaults.

## Advantages
Uses official local toolchain and repeatable state.

## Disadvantages
gnodev behavior and state export capabilities need live/source validation.

## Risks
Private redeployment, storage, and hot-reload behavior may differ from target network. gnodev's local mode can expose unsafe reset/reload APIs, and its built-in test account is not a production identity.

## Evidence and References
https://docs.gno.land/resources/gnodev
