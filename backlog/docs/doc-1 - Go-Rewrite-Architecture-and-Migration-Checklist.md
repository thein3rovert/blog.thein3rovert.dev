---
id: doc-1
title: Go Rewrite Architecture and Migration Checklist
type: specification
created_date: '2026-12-24 09:22'
updated_date: '2026-12-24 09:22'
---
# Go Rewrite Architecture & Migration Checklist

Target architecture for rewriting `blog.thein3rovert.dev` from Astro to a single self-contained Go binary, modeled after `stevedylan.dev` (`templ` + `goldmark` + `chroma` + Tailwind v4 CLI + `go:embed`).

## 1. Repository Layout

```
blog.thein3rovert.dev/
├── assets/
│   ├── assets.go           # go:embed all:static + CSS cache-bust hash
│   └── static/
│       ├── blog-images/    # post images (migrated from src/content/post/nixos/images/)
│       ├── css/            # generated site.css (Tailwind v4)
│       ├── fonts/          # IoskeleyMono woff2 fonts
│       └── ...             # icons, social-card.png, public assets
├── cmd/
│   └── site/
│       └── main.go         # entrypoint: -mode serve | build | dev
├── content/
│   ├── content.go          # go:embed all:post all:page, YAML frontmatter, slugger, word count
│   ├── page/               # now.md, career.md
│   └── post/nixos/         # 26 blog posts (markdown)
├── internal/
│   ├── config/             # site metadata, menu links, social links, env addr
│   ├── feed/               # /rss.xml, /feed.xml, /sitemap-index.xml, /sitemap-0.xml, /robots.txt
│   ├── render/             # goldmark + chroma (gruvbox-dark / github-light CSS classes) + AST transforms
│   ├── routes/             # route table + static builder (-mode build)
│   ├── server/             # chi router, static handler, StripSlashes, dev SSE hub + fsnotify watcher
│   └── site/               # renderer & store wiring
├── styles/
│   └── tailwind.css        # Tailwind v4 source (@source ../ui ../internal, fonts, 3 themes, terminal styles)
├── ui/
│   ├── components/         # sociallist, blogpostheader, paginator, postpreview
│   ├── layout/             # base, head, terminalheader, footer, meta
│   └── pages/              # home, about, blog, terminal, post, markdownpage, tags, tagposts, notfound
├── .air.toml               # hot-reload config (templ generate && go build)
├── Makefile                # generate, css, build, dev, serve, test, clean
├── flake.nix               # Nix devShell: go, templ, air, tailwindcss_4, podman-compose
└── go.mod                  # module blog.thein3rovert.dev
```

## 2. Route & Slug Compatibility Map

All routes match both trailing-slash and non-trailing-slash paths via `chi/middleware.StripSlashes` so existing Astro links (`/about/`, `/blog/`, `/tags/nixos/`, `/posts/.../`) never 404.

### Core Routes
| Route | Source | Notes |
|---|---|---|
| `/` | `ui/pages/home.templ` | Intro, SocialList, ASCII banner with JS scaler, Susan Cain quote |
| `/about` | `ui/pages/about.templ` | About page |
| `/blog` | `ui/pages/blog.templ` | Terminal `ls`-style listing (`IoskeleyMono`, word counts, dates) |
| `/terminal` | `ui/pages/terminal.templ` | Alias/terminal listing view |
| `/now` | `content/page/now.md` | Rendered markdown page |
| `/career` | `content/page/career.md` | Rendered markdown page |
| `/posts/{slug}` | `content/post/**/*.md` | Post detail with `TerminalHeader`, `BlogPostHeader`, prose, back-to-top |
| `/posts` & `/posts/{n}` | paginated post list | Matches Astro `/posts/[...page]` |
| `/tags` | `ui/pages/tags.templ` | Unique tags with post counts |
| `/tags/{tag}` & `/tags/{tag}/{n}` | `ui/pages/tagposts.templ` | Paginated tag listings |
| `/404` | `ui/pages/notfound.templ` | Returned with HTTP 404 on unknown routes |
| `/rss.xml`, `/feed.xml` | `internal/feed` | RSS 2.0 with sanitized HTML + absolutized image URLs |
| `/sitemap-index.xml`, `/sitemap-0.xml` | `internal/feed` | Sitemap XML |
| `/robots.txt` | `internal/feed` | Robots file pointing to sitemap |
| `/css/chroma.css` | `internal/render` | Generated Chroma syntax highlighting stylesheet |

### Astro-Compatible Slug Rules (All 26 Posts Verified)
Astro's `glob()` loader slugifies each path segment using `github-slugger` (lowercase, strip punctuation except `-` and space, replace spaces with `-` without collapsing hyphens). All 26 posts under `post/nixos/` are verified against this exact mapping:

- `Building a Self-Hosted Github Runner.md` -> `nixos/building-a-self-hosted-github-runner`
- `Building | My first nix package.md` -> `nixos/building--my-first-nix-package`
- `From 20 Minute to 1 Minute.md` -> `nixos/from-20-minute-to-1-minute`
- `From Simple to Modular - Nginx.md` -> `nixos/from-simple-to-modular---nginx`
- `Integrating Clan into My NixOS Homelab - A Tinkering Journey.md` -> `nixos/integrating-clan-into-my-nixos-homelab---a-tinkering-journey`
- `Worrying - Maybe It’s Not the Enemy.md` -> `nixos/worrying---maybe-its-not-the-enemy`
- All remaining 20 kebab-case files under `nixos/*.md` map 1:1 to `nixos/<stem>`.

## 3. Feature Parity & Decisions

| Astro Feature | Go Replacement | Notes |
|---|---|---|
| `astro-expressive-code` | `goldmark` + `chroma/v2` (`WithClasses(true)`) | Emits `gruvbox` dark CSS classes at `/css/chroma.css` matching all 3 dark themes (`dark`, `good-enough`, `one-dark`) |
| Relative `./images/...` markdown paths | Goldmark AST image rewriter -> `/blog-images/...` | Images copied to `assets/static/blog-images/` and embedded into the binary; markdown files stay unchanged |
| Frontmatter dates | Flexible parser | Handles `"02 Jan 2006"`, `"2 January 2006"`, RFC3339, lowercase month names, and `"Febuary"` typo in `agent-as-code.md` |
| `remark-admonitions` | Not used in any post | CSS styles kept in `tailwind.css` for future use; no parser plugin needed now |
| `ThemeProvider` + `TerminalHeader` theme cycle | Inline `<script>` in `head.templ` & `terminalheader.templ` | Zero FOUC, supports `dark` (`gruvbox`), `good-enough`, `one-dark` |
| Generated OG images (`satori`/`resvg`) | Deferred to TASK-1.6 | Defaults to `/social-card.png` (or `ogImage` frontmatter) during prototype; Go PNG generator optional in TASK-1.6 |
| Search (`pagefind`) | Deferred to TASK-1.6 | Can run `pagefind` against `-mode build` output or add live Go `/search` handler |
| Container deploy (Node + Nginx) | Multi-stage Go `Dockerfile` in TASK-1.6 | Single static binary served directly behind Traefik |

## 4. Migration Checklist

1. [x] Initialize Backlog and define architecture (`TASK-1.1`, `doc-1`)
2. [ ] Update `flake.nix` + `go.mod` + `Makefile` + `.air.toml` (`TASK-1.2`)
3. [ ] Implement `content/`, `assets/`, `internal/config`, `internal/render` + unit tests (`TASK-1.3`)
4. [ ] Port `styles/tailwind.css` and `ui/` templ components/pages (`TASK-1.4`)
5. [ ] Implement `internal/routes`, `internal/feed`, `internal/server`, `internal/site`, `cmd/site` + integration tests (`TASK-1.5`)
6. [ ] Production cutover: OG images, search, Go `Dockerfile` + Traefik compose, retire Astro (`TASK-1.6`)
