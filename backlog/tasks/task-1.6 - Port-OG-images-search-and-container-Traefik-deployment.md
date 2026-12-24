---
id: TASK-1.6
title: 'Port OG images, search, and container/Traefik deployment'
status: To Do
assignee: []
created_date: '2026-12-24 09:21'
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
