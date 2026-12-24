---
id: TASK-1.6
title: 'Port OG images, search, and container/Traefik deployment'
status: In Progress
assignee:
  - '@assistant'
created_date: '2026-12-24 09:21'
updated_date: '2026-12-24 09:33'
labels:
  - go
  - deploy
  - docker
dependencies:
  - TASK-1.5
parent_task_id: TASK-1
priority: medium
ordinal: 7000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Complete production cutover items: OG image handling, site search decision/implementation, multi-stage Go Dockerfile and docker-compose.yml for Traefik, and removal of obsolete Astro files after sign-off.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Multi-stage Dockerfile builds a minimal container serving the Go binary behind Traefik
- [ ] #2 OG images and search behavior match agreed cutover decisions
- [ ] #3 Verified container/binary smoke test passes before retiring Astro build artifacts
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Implement in-memory /search page and handler (GET /search?q=...) searching titles, descriptions, tags, and markdown bodies, plus add Search link or keep nav clean and accessible at /search.
2. Implement dynamic OG image endpoint (/og-image/{slug}.png) in Go using stdlib/golang.org/x/image or SVG/PNG card generation (using bundled Roboto Mono fonts, matching existing /og-image/[...slug].png URLs) so social previews work with zero Node/resvg dependencies.
3. Add a multi-stage Go Dockerfile (Dockerfile.go or update Dockerfile while preserving existing unused Astro files per user constraint) and update docker-compose.yml port/service config for Traefik.
4. Run full go test ./..., binary build, and live smoke test covering /search, /og-image/*, and container build check.
<!-- SECTION:PLAN:END -->
