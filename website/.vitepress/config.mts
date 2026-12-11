import { defineConfig } from 'vitepress'
import { withMermaid } from 'vitepress-plugin-mermaid'

export default withMermaid(defineConfig({
  base: '/rootshifts/',
  title: 'ROOTSHIFT',
  description: 'Gno Release & Migration Safety — rehearse realm upgrades, verify invariants, block unsafe releases.',
  lang: 'en-US',
  cleanUrls: true,
  lastUpdated: true,
  head: [
    ['meta', { property: 'og:type', content: 'website' }],
    ['meta', { property: 'og:title', content: 'ROOTSHIFT — Gno Release & Migration Safety' }],
    ['meta', { property: 'og:description', content: 'Rehearse Gno realm upgrades, verify state invariants, and block unsafe releases before deployment. Verified against Gno v1.8.0-rc.1; prerelease v0.0.0-rc.1 published.' }],
    ['meta', { name: 'twitter:card', content: 'summary' }],
    ['meta', { name: 'theme-color', content: '#6366f1' }],
  ],
  themeConfig: {
    siteTitle: 'ROOTSHIFT',
    nav: [
      { text: 'Guide', link: '/getting-started' },
      { text: 'Judge Demo', link: '/judge-guide' },
      { text: 'CLI', link: '/cli-reference' },
      { text: 'GitHub Actions', link: '/github-actions' },
    ],
    sidebar: [
      {
        text: 'Start',
        items: [
          { text: 'Getting Started', link: '/getting-started' },
          { text: 'Installation', link: '/installation' },
          { text: 'Quick Start', link: '/quick-start' },
          { text: 'Judge Guide', link: '/judge-guide' },
          { text: 'Verification', link: '/verification' },
        ],
      },
      {
        text: 'Concepts',
        items: [
          { text: 'Core Concepts', link: '/concepts' },
          { text: 'Engine Architecture', link: '/architecture' },
          { text: 'Migration Rehearsal', link: '/rehearsal' },
          { text: 'Evidence & Trust Model', link: '/evidence-trust' },
          { text: 'Security', link: '/security' },
          { text: 'Compatibility', link: '/compatibility' },
          { text: 'License', link: '/license' },
        ],
      },
      {
        text: 'Reference',
        items: [
          { text: 'CLI Reference', link: '/cli-reference' },
          { text: 'Configuration', link: '/configuration' },
          { text: 'Invariants', link: '/invariants' },
          { text: 'GitHub Actions', link: '/github-actions' },
          { text: 'Troubleshooting', link: '/troubleshooting' },
        ],
      },
      {
        text: 'Tutorial',
        items: [
          { text: 'Vault Migration Tutorial', link: '/migration-tutorial' },
          { text: 'Testnet Migration Specimen', link: '/testnet-specimen' },
        ],
      },
    ],
    search: { provider: 'local' },
    outline: { level: [2, 3] },
    docFooter: { prev: 'Previous', next: 'Next' },
    footer: {
      message: 'ROOTSHIFT — verified against Gno v1.8.0-rc.1. Prerelease v0.0.0-rc.1 published. Licensed Apache-2.0.',
      copyright: 'ROOTSHIFT project',
    },
  },
}))
