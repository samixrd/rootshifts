# Gnome Tavern Submission Checklist (owner-executed final steps)

Category: **Developer Tool** · Project: ROOTSHIFT

## Repository & code
- [x] Public source at https://github.com/samixrd/rootshifts (`main` + merged docs PRs)
- [x] Apache-2.0 `LICENSE`; claim audit in `docs/CLAIM_AUDIT.md`
- [x] CI green on `main` (test workflow)
- [ ] Rebuild release binaries from final `main` and publish prerelease (maintainer step after merge)

## Gno component (specimen)
- [x] Specimen source + Gno tests + local rehearsal verified (`examples/testnet-showcase/`)
- [x] Live inspection verified against real Onyx realms (RPC_OBSERVED)
- [ ] **Owner:** dedicated testnet-only key + faucet funds (never share mnemonic)
- [ ] **Owner:** same-day CLA/network check, then deploy per `examples/testnet-showcase/DEPLOY.md`
- [ ] Record: realm path, tx hash, block height in `PROJECT_DESCRIPTION.md` + website specimen page
- [ ] Post-deploy: `rootshift inspect/check` against deployed path; attach outputs

## Website
- [x] VitePress build verified from clean clone
- [ ] Dispatch `.github/workflows/website.yml` (manual only) on `main`
- [ ] Verify https://samixrd.github.io/rootshifts/ loads (home, judge-guide, testnet-specimen)
- [ ] Set repository homepage URL to the verified Pages URL

## Demo video (2:23, rendered from captured live sessions)
- [x] Script, shotlist, narration, captions prepared (`DEMO_SCRIPT.md` etc.)
- [x] `demo.mp4` rendered from unedited captured terminal output (live specimen query + inspect + healthy/defect gates + checksums)
- [ ] Owner: upload `demo.mp4` (unlisted) and paste URL into `PROJECT_DESCRIPTION.md` + DoraHacks form

## DoraHacks submission (owner only — agent must not submit)
- [ ] Project name/tagline/category (Developer Tool)
- [ ] Description from `PROJECT_DESCRIPTION.md` (fill deployed-realm + video links)
- [ ] Repository URL, website URL, video URL, prerelease URL (only those that exist)
- [ ] Eligibility/identity/declaration fields completed by the owner personally
- [ ] Submit before deadline; save submission confirmation

## Explicit non-claims
No user counts, adoption, mainnet usage, production deployment, or
unsupported-version compatibility is claimed anywhere in the entry.
