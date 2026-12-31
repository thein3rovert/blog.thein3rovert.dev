---
id: TASK-1
title: Rewrite blog.thein3rovert.dev in Go
status: Done
assignee:
  - '@assistant'
created_date: '2026-12-24 09:21'
updated_date: '2026-12-24 09:38'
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
- [x] #1 All existing pages (/, /about, /blog, /terminal, /now, /career, /posts/*, /tags, /tags/*, /404) render with visual and URL parity
- [x] #2 Single Go binary supports -mode serve, -mode build, and -mode dev with embedded assets and content
- [x] #3 RSS (/rss.xml), sitemap (/sitemap-index.xml, /sitemap-0.xml), and robots.txt are served and emitted in static builds
- [x] #4 Nix flake devShell provides reproducible Go, templ, air, and Tailwind v4 tooling
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
All 6 subtasks completed and verified: Nix flake devShell, all 26 posts with Astro slug parity, templ + Tailwind v4 styles, HTTP server/static builder/RSS/sitemap/dev SSE, pure-Go OG PNGs, live /search, and 29.3 MB container image.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Completed Go rewrite of blog.thein3rovert.dev on branch go-rewrite; verified with go test -count=1 ./..., static dist/ build (85 pages + 26 OG PNGs), live -mode serve/-mode dev checks, and 29.3 MB podman container smoke test.
<!-- SECTION:FINAL_SUMMARY:END -->
