---
id: TASK-1.6
title: 'Port OG images, search, and container/Traefik deployment'
status: Done
assignee:
  - '@assistant'
created_date: '2026-12-24 09:21'
updated_date: '2026-12-24 09:38'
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
- [x] #1 Multi-stage Dockerfile builds a minimal container serving the Go binary behind Traefik
- [x] #2 OG images and search behavior match agreed cutover decisions
- [x] #3 Verified container/binary smoke test passes before retiring Astro build artifacts
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Implement in-memory /search page and handler (GET /search?q=...) searching titles, descriptions, tags, and markdown bodies, plus add Search link or keep nav clean and accessible at /search.
2. Implement dynamic OG image endpoint (/og-image/{slug}.png) in Go using stdlib/golang.org/x/image or SVG/PNG card generation (using bundled Roboto Mono fonts, matching existing /og-image/[...slug].png URLs) so social previews work with zero Node/resvg dependencies.
3. Add a multi-stage Go Dockerfile (Dockerfile.go or update Dockerfile while preserving existing unused Astro files per user constraint) and update docker-compose.yml port/service config for Traefik.
4. Run full go test ./..., binary build, and live smoke test covering /search, /og-image/*, and container build check.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented pure-Go 1200x630 PNG OG generator (/og-image/{slug}.png + static build export), live in-memory /search?q=... page, and multi-stage Alpine Go Dockerfile (29.3 MB image) + Traefik docker-compose.yml (port 8080). Verified podman build + live container HTTP smoke test (all 200) and go test -v -count=1 ./.... Preserved existing Astro files untouched per user instruction.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added Go OG PNG generation, live in-memory search, and verified 29.3 MB multi-stage Go container build with Traefik compose wiring while preserving unused Astro files.
<!-- SECTION:FINAL_SUMMARY:END -->
