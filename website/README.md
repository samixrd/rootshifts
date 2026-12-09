# ROOTSHIFT Developer Website

VitePress documentation site (pinned `vitepress@1.6.4`, lockfile committed).
Static output only — no backend, database, login, or analytics.

## Develop / build locally

```bash
cd website
npm ci
npm run docs:dev      # dev server with local search
npm run docs:build    # production build → .vitepress/dist
npm run docs:preview  # preview the production build
```

Requires Node.js (developed against Node 24). Content lives in the
top-level `*.md` files here; navigation/config in `.vitepress/config.mts`;
theme overrides in `.vitepress/theme/` (dark graphite + indigo, light/dark
supported by VitePress defaults).

## Deployment (NOT enabled)

No automatic deployment is configured, and the site is **not** published.
A manual-only workflow (`.github/workflows/website.yml`, triggered solely
by `workflow_dispatch`) is provided for a future maintainer-approved
GitHub Pages publish: it builds and uploads a Pages artifact only when a
maintainer explicitly dispatches it. Do not dispatch without approval.
