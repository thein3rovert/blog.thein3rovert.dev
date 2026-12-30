---
title: "How writer.md works: A practical walkthrough"
description: "A practical walkthrough of how I use the writer.md CLI to set up projects, edit documentation, validate writes, and track decisions."
publishDate: "30 december 2026"
tags: ["ai", "documentation", "writing", "writer-md"]
---

I've been using [writer.md](https://github.com/thein3rovert/writer.md) for a month or two now, and so far, it's made a noticeable difference to how I work with documentation. Regardless of which project I'm working on, I have a familiar structure to follow. I know where to go when I need to find a decision, a question, an example, an overview, or a record of recent fixes.

But what does this actually look like when I'm working on a project?

I thought I'd use [writer.md](https://github.com/thein3rovert/writer.md) itself as an example and walk through how I use the CLI to manage its documentation.

## Setting up a project

Before using `writer`, I need to tell it where my Markdown vault lives and which directory I use to store my projects. This is a one-time configuration, so I don't have to repeat it for every project.

```
$ writer config set --kb ~/notes --projects-dir projects
Saved config to ~/.config/writer-md/config.toml
  vault_path:   ~/notes
  projects_dir: projects
```

Once that's configured, I can initialise a project from inside its code repository.

```
$ cd ~/code/writer.md
$ writer init writer.md --title "writer.md" --link
Initialized project 'writer.md' at ~/notes/projects/writer.md
Created:
  - 00-overview.md
  - 01-architecture.md
  - 02-changelog.md
  - 03-decisions.md
Linked: .writer.toml
Agents: AGENTS.md (created)
```

This creates four base documentation files in my vault, each with consistent YAML frontmatter and headings.

The documentation itself lives in my Markdown vault rather than inside the code repository. Inside the repository, `writer` creates a small `.writer.toml` file that points to the documentation project. It also adds a fenced block to `AGENTS.md`, instructing coding agents to use `writer` whenever they need to work with the documentation.

This means I can keep my project documentation separate from the code while still making it accessible to the agents working in that repository.

## Starting a feature and reading small

When I start working on a new feature, I scaffold its folder through the CLI instead of creating the files by hand.

```
$ writer feature new ast-linter --title "AST Linter"
Created feature '01-ast-linter' in project 'writer.md' (in-progress)
Path: ~/notes/projects/writer.md/features/01-ast-linter
Created:
  - overview.md
  - implementation.md
  - updates.md
Linked: 00-overview.md -> [[features/01-ast-linter/overview|AST Linter]]
```

Features are numbered automatically (`01-`, `02-`, and so on), which keeps them in chronological order in my sidebar. However, I can still use the shorter name, such as `ast-linter`, when running CLI commands.

Another thing I wanted to avoid was having agents read entire Markdown files just to understand where something belongs. Sometimes, all they need is a quick overview of the project or the headings within a particular file.

That's why `writer` provides commands for checking project status and inspecting document outlines.

```
$ writer status --plain
project: writer.md
status: in-progress
updated: 2026-12-30
features: 1
  feature 01-ast-linter [in-progress] open_questions=0
fixes: 0
open_questions: 0

$ writer outline feature:ast-linter/overview --plain
path: features/01-ast-linter/overview.md
type: feature-overview
status: in-progress
H1  L16-L41  AST Linter — Overview
H2  L18-L23  Overview | Purpose & Scope
H2  L24-L32  Concepts | Key Terms & Examples
H2  L33-L41  Usage | How It Works
```

The status command gives the agent a quick picture of the project, while the outline command shows the document structure and where each section can be found.

This way, the agent can inspect the documentation before deciding what it needs to read or update, rather than pulling everything into its context unnecessarily.

## Editing and validating documentation

This is where things get a little more interesting.

One of the main reasons I built `writer` was to have more control over how agents write documentation. I didn't want to rely entirely on instructions in a prompt or an `AGENTS.md` file. I wanted the rules to be enforced whenever an agent attempted to write something.

To do that, `writer` parses Markdown into an Abstract Syntax Tree (AST) using `pulldown-cmark` before making changes to a file.

An AST represents the structure of a document. Instead of treating Markdown as one large block of text, it allows `writer` to identify things like headings, paragraphs, lists and code blocks. This gives it a way to check whether the content follows my writing rules before saving it.

For example, let's say an agent attempts to update the Usage section with the following content:

```
$ writer section set feature:ast-linter/overview --section Usage --content "- Run check on <target>
- **Warning:** errors block writes"
```

Rather than accepting the content, `writer` rejects the write because it breaks three of my rules.

```
Error [LINT_FAILED]: Lint validation failed with 3 error(s) and 0 warning(s); no files were modified.

features/01-ast-linter/overview.md:33 [error] (require-examples)
Section `## Usage | How It Works` requires at least one concrete example.

features/01-ast-linter/overview.md:35 [error] (prose-first)
Narrative section `## Usage | How It Works` opens with a list instead of prose.

features/01-ast-linter/overview.md:35 [error] (raw-angle-placeholders)
Bare angle-bracket placeholder `<target>` outside code can be parsed as an unclosed HTML tag.
```

Each error includes the file, line number, rule that was broken, and a hint explaining how to fix it.

In this case:

- The section needs at least one concrete example.
    
- Narrative sections should start with an explanatory paragraph before introducing a list.
    
- Placeholders such as `<target>` should be wrapped in backticks so Markdown doesn't interpret them as HTML.
    

An important detail here is that **the write fails without modifying the file**. This means an agent can't accidentally leave partially updated or invalid documentation behind.

The agent can then use the feedback to correct its draft and try again.

````
$ writer section set feature:ast-linter/overview --section Usage --content 'Every write parses the Markdown AST in memory before touching disk, and `writer check` runs the same rules against any `<target>` on demand. When a rule fails, the command prints the file, line number, and fix hint without modifying the note.

```bash
writer check feature:ast-linter --strict
````

> [!warning]  
> Passing `--strict` turns advisory warnings like paragraph length into blocking errors.'

Updated section 'Usage | How It Works' in features/01-ast-linter/overview.md (0 warning(s))

The corrected content now starts with an explanation, includes a concrete command example, and uses a collapsible-style Markdown callout for the additional warning.

I also have a distinction between errors and warnings. Errors block writes by default, while warnings can be enforced by passing `--strict`. This gives me some flexibility because I don't necessarily want every advisory rule to interrupt an agent while it's still drafting.

## Tracking questions and decisions

Another part of documenting a project is keeping track of the questions that come up while building it.

I don't want useful questions buried somewhere in a chat conversation, especially when they could affect how a feature is implemented. So I can log them through `writer`.

For example, while working on the AST linter, I might want to decide whether warnings should block writes by default.

```bash
$ writer question add "Should warnings block writes by default?" \
  --feature ast-linter --priority high \
  --reason "Too many false blocks slow down agents during drafts."

Added [high] open question to features/01-ast-linter/implementation.md:
Should warnings block writes by default?
  synced: 03-decisions.md
````

The question is attached to the feature's implementation note and automatically synced into the project-wide `03-decisions.md` file.

I can also list the questions that are still open.

```
$ writer question list --plain
open high features/01-ast-linter/implementation.md:L36
Should warnings block writes by default?
```

Once I've settled on an answer, I can resolve the question and promote it into a structured decision.

```
$ writer question resolve "warnings" \
  --feature ast-linter \
  --answer "Only errors block by default; pass --strict to block on warnings." \
  --promote-decision "Strict Mode for Warnings" \
  --tradeoffs "Keeps normal edits fast, while CI or final checks can still enforce strict length limits."

Resolved question in features/01-ast-linter/implementation.md:
Should warnings block writes by default?
  promoted decision: 2026-12-30 | Strict Mode for Warnings
  synced: 03-decisions.md
```

This produces regular Markdown in the feature's implementation note, which I can read in Obsidian or any other Markdown editor.

For example:

```
> [!question]- `[resolved]` `[high]` Should warnings block writes by default? (Resolved 2026-12-30)
> **Why:** Too many false blocks slow down agents during drafts.
>
> **Answer (2026-12-30):** Only errors block by default; pass --strict to block on warnings.

### 2026-12-30 | Strict Mode for Warnings

**Context:** Question raised: Should warnings block writes by default? Too many false blocks slow down agents during drafts.

**Decision:** Only errors block by default; pass --strict to block on warnings.

**Trade-offs:** Keeps normal edits fast, while CI or final checks can still enforce strict length limits.
```

I like this approach because the original question isn't lost once a decision has been made. The reason behind the decision and the trade-offs are kept alongside the answer, so I can always go back and understand why something was done a particular way.

## Finishing a feature

Once the work is complete and all open questions have been answered, I can finish the feature through the CLI.

```
$ writer feature finish ast-linter \
  --summary "Shipped the pulldown-cmark AST linter with 15 rules and strict mode. Every write now validates Markdown structure in memory before saving."
```

This marks the feature as done and updates the relevant documentation. It also updates the feature table in `00-overview.md` and appends a dated entry to `02-changelog.md`.

I can then run a final check across the project.

```
$ writer check --strict
Checked 7 file(s): 0 error(s), 0 warning(s)
```

This checks the project's Markdown files against the rules I've defined, including the warnings that would otherwise be advisory.

## The idea behind it

And that's pretty much how I use `writer.md`.

The important thing for me isn't just that it can create files or validate Markdown. It's that I've separated the responsibility of deciding what to document from the responsibility of deciding how that documentation should be written and organised.

The agent can help me capture information, explain implementation details and keep things up to date. But the structure, writing conventions and rules are defined by me.

That distinction is what makes the tool useful in my workflow. I don't have to keep reminding an agent how I want every document written because those expectations are built into the CLI.

It's still something I'm developing, and I expect the rules to change as I learn more about writing and organising information. But for now, it's a workflow that makes it easier for me to keep documentation consistent across my projects without having to manually manage every update.
