---
id: TASK-1.7
title: Add Ardoise Dark (high-contrast) and Ardoise Light as base themes
status: Done
assignee:
  - '@assistant'
created_date: '2026-12-24 14:12'
updated_date: '2026-12-24 14:15'
labels: []
dependencies: []
parent_task_id: TASK-1
ordinal: 8000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Adopt the Obsidian Ardoise palette (dark high-contrast slate #262c35 + light #eef0f2) as the default base theme across CSS tokens, Chroma syntax highlighting, and generated OG social cards while preserving the existing IoskeleyMono font and legacy themes (gruvbox, good-enough, one-dark).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Ardoise Dark (high-contrast #262c35 slate) is the default theme on first visit and Ardoise Light (#eef0f2) is available in the theme switcher alongside gruvbox, good-enough, and one-dark
- [x] #2 IoskeleyMono remains the site font across all themes
- [x] #3 Chroma syntax highlighting adapts to the active theme via CSS variables (readable in both dark and light modes)
- [x] #4 Generated OG social cards (/og-image/*.png) use the Ardoise high-contrast slate/chalk/ochre palette
- [x] #5 Secondary/muted UI text uses theme-aware tokens with proper contrast in both Ardoise Light and dark themes
- [x] #6 go test ./... passes, binary rebuilds cleanly, and live preview server reflects the updated Ardoise theme
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Update styles/tailwind.css with semantic Ardoise Dark (darker-bg #262c35) and Ardoise Light (#eef0f2) tokens, heading hierarchy colors, rose inline code, tag pills, and preserved legacy themes (gruvbox, good-enough, one-dark) while keeping IoskeleyMono. 2. Switch internal/render/style.go WriteChromaCSS to CSS-variable-driven syntax classes so code blocks adapt seamlessly across all themes including Ardoise Light. 3. Update ui/layout/base.templ, head.templ, terminalheader.templ, and muted-text classes in ui/ to use theme-aware tokens and make ardoise-dark the default without auto-overwriting storage before user interaction. 4. Update internal/og/og.go colors to Ardoise darker slate (#262c35), chalk (#e2ded6), soft slate (#abb2b9), and ochre (#dbb57c). 5. Regenerate templ & CSS, run full test suite, rebuild binary, restart the Tailscale preview server on :5173, and verify live HTTP responses.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented Ardoise Dark (high-contrast #262c35 slate) and Ardoise Light (#eef0f2) as default themes while preserving gruvbox, good-enough, one-dark, and IoskeleyMono. Switched Chroma CSS to semantic --syn-* variables, updated OG PNG cards to Ardoise slate/chalk/ochre, replaced hardcoded gray utilities with theme-aware muted/border/surface tokens, and cache-busted chroma.css. Verified with go test -count=1 ./..., make build, and live HTTP checks on http://100.105.217.77:5173.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added Ardoise Dark (high-contrast #262c35) as default and Ardoise Light (#eef0f2) in the theme switcher alongside legacy themes, kept IoskeleyMono, made Chroma highlighting and UI muted/border tokens theme-aware, and updated OG social cards to Ardoise colors. Verified via full Go test suite (6/6 packages pass), clean binary rebuild, and live preview HTTP checks.
<!-- SECTION:FINAL_SUMMARY:END -->
