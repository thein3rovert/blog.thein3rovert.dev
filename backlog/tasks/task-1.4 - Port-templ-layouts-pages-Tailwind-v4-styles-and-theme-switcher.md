---
id: TASK-1.4
title: 'Port templ layouts, pages, Tailwind v4 styles, and theme switcher'
status: Done
assignee:
  - '@assistant'
created_date: '2026-12-24 09:21'
updated_date: '2026-12-24 09:32'
labels:
  - go
  - ui
  - templ
  - tailwind
dependencies:
  - TASK-1.3
parent_task_id: TASK-1
priority: high
ordinal: 5000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Port the terminal-inspired Base layout, TerminalHeader, Footer, SocialList, theme switcher (dark/gruvbox, good-enough, one-dark), and all site pages into templ templates and Tailwind v4 CSS.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Tailwind v4 standalone CLI compiles styles/tailwind.css cleanly into assets/static/css/site.css
- [x] #2 Home, About, Blog, Terminal, Now, Career, Post detail, Tags index, Tag detail, and 404 templates compile with templ generate
- [x] #3 Theme cycling, blinking title cursor, ASCII banner scaling, and back-to-top button work without Astro runtime scripts
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Port src/styles/global.css, tailwind.config.ts prose typography rules, and terminal listing responsive grid CSS into styles/tailwind.css for Tailwind v4 standalone CLI (zero Node dependency).
2. Build ui/layout/ (meta.go, head.templ, base.templ, terminalheader.templ, footer.templ) including FOUC-free theme init, theme cycling (gruvbox/dark, good-enough, one-dark), and dev SSE live reload script.
3. Build ui/components/ (sociallist.templ, blogpostheader.templ, postpreview.templ, paginator.templ, raw.go).
4. Build ui/pages/ (home.templ, about.templ, blog.templ, terminal.templ, post.templ, markdownpage.templ, tags.templ, tagposts.templ, notfound.templ).
5. Run templ generate and tailwindcss build inside nix develop to verify clean compilation.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verified templ generate (39ms), tailwindcss v4 build (36KB minified site.css in 114ms with zero Node dependencies), and go test -v ./ui/... passing.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Ported all layouts, components, pages, Tailwind v4 styles, 3 dark themes, ASCII scaler, and back-to-top interactions to templ + standalone Tailwind v4.
<!-- SECTION:FINAL_SUMMARY:END -->
