---
id: TASK-1.3
title: 'Implement content loader, Markdown/Chroma pipeline, and embedded assets'
status: Done
assignee:
  - '@assistant'
created_date: '2026-12-24 09:21'
updated_date: '2026-12-24 09:27'
labels:
  - go
  - content
  - markdown
dependencies:
  - TASK-1.2
parent_task_id: TASK-1
priority: high
ordinal: 4000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Build the content/ and assets/ embedded packages plus internal/config and internal/render so all 26 blog posts, standalone markdown pages (now, career), fonts, and images load and render accurately.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 All 26 posts parse cleanly including non-standard date formats and produce Astro-compatible slugs
- [x] #2 Goldmark renders GFM, footnotes, heading IDs, external link attributes, chroma code highlighting, and rewritten ./images/ paths
- [x] #3 Static assets (IoskeleyMono fonts, icons, blog images, CSS) are embedded with cache-busting CSS hash
- [x] #4 Unit tests verify loading all posts, date parsing, slug generation, word counts, and image URL rewriting
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Copy content (26 posts into content/post/nixos/, now.md & career.md into content/page/) and static assets (public/*, IoskeleyMono woff2 fonts, post images) into assets/static/.
2. Implement internal/config/config.go with site metadata, menu links, social links, and SITE_ADDR env config.
3. Implement assets/assets.go with go:embed all:static and SiteCSSVersion cache-buster.
4. Implement internal/render/render.go and style.go (goldmark GFM, footnotes, heading IDs, external links, ./images/ -> /blog-images/ AST rewriter, chroma gruvbox CSS classes).
5. Implement content/content.go (go:embed all:post all:page, recursive post walking, Astro-compatible github-slugger, flexible date parser handling Febuary typo, word count, tag counts, sorting).
6. Write unit tests in content/content_test.go and internal/render/render_test.go verifying all 26 posts, slugs, dates, word counts, and image rewriting.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Caught a go:embed edge case via unit tests: go:embed skips filenames with | or non-ASCII curly apostrophe. Renamed those two copies in content/post/nixos/ to their exact Astro slug names (building--my-first-nix-package.md and worrying---maybe-its-not-the-enemy.md) so all 26 posts embed and preserve 100% URL parity. go test -v ./content/... ./internal/render/... passed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Implemented content/, assets/, internal/config, and internal/render with full test coverage for all 26 posts, date variants, slugs, word counts, Chroma CSS, and embedded image verification.
<!-- SECTION:FINAL_SUMMARY:END -->
