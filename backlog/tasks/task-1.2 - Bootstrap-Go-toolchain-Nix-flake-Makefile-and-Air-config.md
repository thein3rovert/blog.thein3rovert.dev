---
id: TASK-1.2
title: 'Bootstrap Go toolchain, Nix flake, Makefile, and Air config'
status: Done
assignee:
  - '@assistant'
created_date: '2026-12-24 09:21'
updated_date: '2026-12-24 09:25'
labels:
  - go
  - nix
  - dx
dependencies:
  - TASK-1.1
parent_task_id: TASK-1
priority: high
ordinal: 3000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Set up the Go module, updated Nix flake devShell (Go, templ, air, Tailwind v4), Makefile targets, and .air.toml for local dev and production builds on the go-rewrite branch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 nix develop provides go, templ, air, and tailwindcss v4 without manual binary downloads
- [x] #2 go.mod initializes cleanly with templ, chi, goldmark, chroma, fsnotify, yaml, and bluemonday
- [x] #3 Makefile supports generate, css, build, dev, serve, and test targets
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Update flake.nix to provide go, templ, air, tailwindcss_4, and podman-compose (while keeping existing Astro dev tools optional or cleanly replaced on go-rewrite branch).
2. Create Makefile (generate, css, build, dev, serve, test, clean) and .air.toml modeled after stevedylan.dev.
3. Update .gitignore for Go build outputs (bin/, tmp/, assets/static/css/site.css).
4. Initialize go.mod inside nix develop and verify go, templ, air, and tailwindcss versions.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verified inside nix develop: go 1.24.6, templ v0.3.943, air 1.62.0, tailwindcss v4.1.12. Pinned chroma/v2@v2.20.0 and GOTOOLCHAIN=local so builds stay on Nix Go 1.24.6 without toolchain downloads.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Bootstrapped Go module, Nix flake devShell (go, templ, air, tailwindcss_4), Makefile, .air.toml, and .gitignore updates.
<!-- SECTION:FINAL_SUMMARY:END -->
