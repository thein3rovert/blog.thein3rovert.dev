---
id: TASK-1
title: Rewrite blog.thein3rovert.dev in Go
status: In Progress
assignee:
  - '@assistant'
created_date: '2026-12-24 09:21'
updated_date: '2026-12-24 09:21'
labels:
  - go
  - rewrite
  - architecture
dependencies: []
references:
  - 'https://github.com/stevedylandev/stevedylan.dev'
priority: high
ordinal: 1000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Rewrite the Astro-based personal blog (blog.thein3rovert.dev) into a single self-contained Go binary inspired by stevedylan.dev, using templ, goldmark, chroma, Tailwind CSS v4, and go:embed while preserving visual design, URLs, and Nix/container workflows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 All existing pages (/, /about, /blog, /terminal, /now, /career, /posts/*, /tags, /tags/*, /404) render with visual and URL parity
- [ ] #2 Single Go binary supports -mode serve, -mode build, and -mode dev with embedded assets and content
- [ ] #3 RSS (/rss.xml), sitemap (/sitemap-index.xml, /sitemap-0.xml), and robots.txt are served and emitted in static builds
- [ ] #4 Nix flake devShell provides reproducible Go, templ, air, and Tailwind v4 tooling
<!-- AC:END -->
