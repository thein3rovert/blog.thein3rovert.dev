---
id: TASK-1.5
title: 'Implement HTTP server, static builder, feeds, and dev SSE reload'
status: Done
assignee:
  - '@assistant'
created_date: '2026-12-24 09:21'
updated_date: '2026-12-24 09:33'
labels:
  - go
  - server
  - feeds
dependencies:
  - TASK-1.4
parent_task_id: TASK-1
priority: high
ordinal: 6000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Implement internal/routes, internal/feed, internal/server, internal/site, and cmd/site supporting -mode serve, -mode build, and -mode dev with RSS, sitemap, robots.txt, and SSE live reload.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Binary builds cleanly and serves all routes with 200 OK and unknown paths with 404 Not Found
- [x] #2 -mode build emits static HTML, chroma.css, rss.xml, sitemap-index.xml, sitemap-0.xml, robots.txt, and static assets to dist/
- [x] #3 -mode dev watches disk assets and content and triggers SSE reload on /__dev/events
- [x] #4 HTTP handler and feed tests pass with go test ./...
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Implement internal/site/site.go wiring render.New() and content.Load().
2. Implement internal/feed/feed.go generating /rss.xml, /feed.xml, /sitemap-index.xml, /sitemap-0.xml, and /robots.txt with sanitized HTML and absolutized image URLs.
3. Implement internal/routes/routes.go holding the full static/prerendered route table (/, /about, /blog, /terminal, /now, /career, /posts, /posts/*, /tags, /tags/*, /404) and Build() static exporter.
4. Implement internal/server/server.go and dev.go (chi router, StripSlashes, Chroma CSS route, XML/robots routes, embedded/disk static handler with 404 fallback, SSE /__dev/events hub + fsnotify watcher).
5. Implement cmd/site/main.go supporting -mode serve | build | dev and -out dist.
6. Write HTTP and feed tests, build ./bin/site, run -mode build to dist/, and smoke-test live HTTP endpoints.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verified make test (all packages pass), make build (23MB self-contained ./bin/site), -mode build (85 pages / 26 posts into dist/), live -mode serve smoke test (all routes 200, unknown 404), and -mode dev SSE endpoint /__dev/events returning text/event-stream.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Implemented HTTP server, route table, RSS/sitemap/robots feeds, static builder, and dev SSE watcher in cmd/site and internal/{site,feed,routes,server}.
<!-- SECTION:FINAL_SUMMARY:END -->
