---
id: TASK-1.5
title: 'Implement HTTP server, static builder, feeds, and dev SSE reload'
status: To Do
assignee: []
created_date: '2026-12-24 09:21'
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
- [ ] #1 Binary builds cleanly and serves all routes with 200 OK and unknown paths with 404 Not Found
- [ ] #2 -mode build emits static HTML, chroma.css, rss.xml, sitemap-index.xml, sitemap-0.xml, robots.txt, and static assets to dist/
- [ ] #3 -mode dev watches disk assets and content and triggers SSE reload on /__dev/events
- [ ] #4 HTTP handler and feed tests pass with go test ./...
<!-- AC:END -->
