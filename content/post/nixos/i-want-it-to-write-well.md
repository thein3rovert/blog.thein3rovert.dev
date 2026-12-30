---
title: "Don't Just Want AI to Write. I Want It to Write Well."
description: "Why I built writer.md, a set of rules for how AI should write documentation, so I still understand what I build."
publishDate: "30 december 2026"
tags: ["ai", "documentation", "writing"]
---

Documentation is an area of my development workflow, particularly when it comes to agentic development, that I've started taking a lot more seriously.

I've always been someone who enjoys writing, whether that's blog posts or other things I work on personally. But when it comes to building projects, I also like documenting what I've built and how things work. Partly because I don't want to forget how something works, but also because I think writing documentation is one of the best ways to understand a project beyond just getting it to work.

However, ever since AI came into the picture, things have started moving a lot faster. The time we would normally spend documenting what we've built is often spent thinking about what to build next. And whilst that's not necessarily a bad thing, I think it can become a problem when documentation is constantly pushed aside.

I'd argue that writing documentation is something we should still do intentionally. Even when AI is responsible for building most of the features, taking the time to document how something was built, the decisions made along the way, or even the plan given to the agent can help us understand the project a lot better. It also keeps us involved in what we're building rather than simply watching an agent put things together.

Of course, there's another side to this. At the rate AI agents can generate code, trying to manually keep documentation up to date can become quite difficult. Before you know it, you have a lot of outdated documentation, and eventually, you just give up trying to maintain it.

So naturally, one solution is to let the AI agent write the documentation too. I agree with that approach, but I think there's something we tend to overlook.

**The problem isn't necessarily that AI writes the documentation. It's how it writes it.**

From my experience using AI agents to build things, I've noticed that their documentation can become quite difficult to read, even when the information itself is correct.

You can tell an agent to keep things simple, and it might do exactly that in terms of the language it uses. But simplicity in language doesn't always translate to good writing or organisation.

Sometimes, you'll find a paragraph containing three different topics that probably deserve their own sections. Other times, something that should be explained in a paragraph becomes a list of bullet points, or the agent adds headings where they aren't really needed. You might even find that an important example is missing or placed somewhere you wouldn't naturally expect to find it.

Individually, these things might not seem like a big deal. But when they happen throughout a document, the result is something that feels disorganised and tiring to read. You can tell the agent has included the information, but the way that information is presented makes it harder to understand.

Eventually, we end up doing what most people would probably do: we tell the agent to read the documentation because it was the one that wrote it in the first place. And we stop reading it ourselves.

But I don't think that should be the goal.

I've been working on a few projects at work that require quite extensive documentation. These projects involve bringing together multiple components and services to build automations for the business. Whilst the AI agent can help me write the documentation, it's still important that I understand what I've built.

I want to be able to go back to the documentation and read it without having to fight my way through it. I want to know where to find a particular decision, where examples are kept, where to look for recent fixes, and where to go when I need a specific piece of information.

More importantly, I want the documentation to be written in a way that makes sense to me.

So I decided to do something about it.

I spent some time going back to the basics of writing. I watched a few YouTube videos about how to structure paragraphs, what makes a paragraph readable, how to organise information, and even some of the basic principles of the English language. I went down a bit of a rabbit hole trying to understand what actually makes writing easier to follow.

After that, I started putting together a set of rules for how I wanted documentation across my projects to be written.

What I wanted was consistency. Not necessarily for every project to contain the same information, but for the information to be organised and presented in a familiar way.

For example, when I open a project, I want to know that its documentation follows a structure I'm already familiar with. When I open a particular file, I want to know what kind of information belongs there. When I read a paragraph, I want it to follow certain writing principles. And when I need an example of a particular solution, I want to know exactly where to find it because examples should always be placed in a predictable location.

There are quite a few small things like this that we tend to overlook when it comes to documentation. But I think they make a considerable difference to how easily we understand and navigate information. Perhaps we don't pay enough attention to them because, most of the time, we're not the ones writing the documentation anyway.

Long story short, I decided to build something for myself. I wasn't entirely sure what to call it at first, but I eventually settled on `writer.md`.

It's a writing framework with a set of rules that define how documentation should be written and organised across my projects. You could probably think of it as a kind of linting system for documentation.

I incorporated quite a few rules into it. Things like how long a paragraph should be, when an example should be included, how headings should be structured, and how certain information should be presented. For instance, if a particular explanation needs an example, the agent shouldn't leave it out. If some additional information is useful but would interrupt the flow of the main explanation, it should be placed inside a collapsible section rather than being dumped into the paragraph.

The idea is that the framework controls the *how*, whilst the agent is responsible for the *what*.

It's also a CLI-based application, and it's designed to be used by AI agents. So whenever an agent needs to write or update my documentation, it has to go through the CLI. This means I don't have to rely entirely on the agent deciding how a document should be structured or where information should go. Those decisions are already defined by the framework.

The more I learn about writing and organising information, the more I can improve the framework to reflect what works for me.

I've been using it for a week or two now, and so far, it's made a noticeable difference to how I work with documentation. Regardless of which project I'm working on, I have a familiar structure to follow. I know where to go when I need to find a decision, a question, an example, an overview, or a record of recent fixes.

I thought it would be useful to show what this looks like in practice, so I've written a separate walkthrough explaining how I use `writer.md`, from setting up a project to documenting features, validating changes and tracking decisions.

[How writer.md works: A practical walkthrough →](/posts/nixos/how-writermd-works)

One thing I should mention is that I don't necessarily see this as a framework that everyone should adopt. We all have different ways of reading, understanding, and consuming information. What works for me might not work for someone else.

But I would encourage people to spend some time figuring out how they like to work and building small tools or workflows around that. It doesn't always have to be something big or complicated. Sometimes, making a few intentional decisions about how you work can make your day-to-day development experience considerably better.

I think that's something worth remembering as we continue to use AI agents.

AI agents will make decisions for us if we don't take the time to make those decisions ourselves. They should be tools that help us work the way we want to, not tools that gradually dictate how we work.

**AI agents should not be controlling us. We should be controlling how we use them.**

And the more we hand over decisions that we could have made ourselves, the more control we risk losing over the things we're building.
