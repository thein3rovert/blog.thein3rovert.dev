---
id: TASK-1.1
title: Design Go rewrite architecture and migration checklist
status: Done
assignee:
  - '@assistant'
created_date: '2026-12-24 09:21'
updated_date: '2026-12-24 09:22'
labels:
  - go
  - architecture
  - docs
dependencies: []
documentation:
  - backlog/docs/doc-1 - Go-Rewrite-Architecture-and-Migration-Checklist.md
parent_task_id: TASK-1
priority: high
ordinal: 2000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Produce the target repository layout, Astro-to-Go route and slug compatibility map, feature parity matrix, and migration checklist before writing code.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Architecture document defines package layout mirroring stevedylan.dev
- [x] #2 All 26 existing post slugs and standalone page routes are mapped for zero broken URLs
- [x] #3 Feature parity decisions for syntax highlighting, relative images, OG images, search, and deployment are documented
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Inspect all existing Astro routes, post slugs, frontmatter quirks, styles, and assets.
2. Create a Backlog architecture doc mapping the target Go package structure (mirroring stevedylan.dev), Astro-to-Go route/slug parity table, and feature decisions.
3. Verify all 26 post filenames and standalone routes are accounted for.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verified all 26 posts against Astro github-slugger and inspected all frontmatter date formats (including "18 Febuary 2026" in agent-as-code.md). Documented full architecture, route table, and checklist in doc-1.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Created doc-1 detailing the Go rewrite repository layout, Astro-compatible slug/route table for all 26 posts, feature parity matrix, and migration checklist.
<!-- SECTION:FINAL_SUMMARY:END -->
