# License

ROOTSHIFT is licensed under the **Apache License 2.0**
(`SPDX: Apache-2.0`). The canonical text is shipped as `LICENSE` at the
repository root and included in every release archive.

## Scope

- **ROOTSHIFT's own code and documentation** — Apache-2.0.
- **Go module dependencies** — retain their own licenses and are *not*
  relicensed by Apache-2.0: `gopkg.in/yaml.v3` is dual-licensed
  MIT/Apache-2.0 (module dependency, not vendored into this source tree),
  plus the Go standard library under its BSD-style license.
- **Website build tooling** — VitePress and its npm dependency tree
  (predominantly MIT, some ISC/BSD/CC0) are build-time dependencies,
  pinned in `website/package-lock.json` and not vendored into the public
  source export. No third-party source is copied into ROOTSHIFT's tree.
- No `NOTICE` file is required for this distribution: no upstream
  NOTICE-bearing component is redistributed as source/data; dependency
  notices remain in their upstream packages.

## What the license does not imply

Apache-2.0 is a copyright/patent grant **without warranty** (see §7–8 of
the license). It does not imply an independent security audit, production
certification, or compatibility beyond the verified baseline
(Gno `v1.8.0-rc.1`). Evidence classifications and their limits are
explained in [Evidence & Trust Model](/evidence-trust).
