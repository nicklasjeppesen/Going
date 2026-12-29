---
name: project-rules
description: What is special for this app and not for every Going app — its words, roles, stored names, outside services, how it is deployed, and where it does something else than the general skills say. Use together with the general skills before changing anything in this app; where they disagree, this one wins.
---

# This app's own rules

The other skills are general: they come with Going, and `art update` replaces them. This one is the app's own and is
never touched by it, so everything special for the app goes here. When it grows, split it into more skills with names
of their own (e.g. `calendar`), linked from `.claude/skills` and listed in `AGENTS.md`.

Write only what the code can't tell, and why. Remove what is no longer true.

## Words

What the app calls things, in its own language and in the code.

- The pages are in Danish (`lang="da"`), the code and its comments in English.

## Who may do what

Roles, permissions, and who sees which data (see `auth-and-security` for how to build it).

## Never rename

Names that are stored: event names, permissions, activity actions, pinned listener names.

## Outside services

What the app talks to, where the code is, and which settings it needs.

## Other than the general skills

Where this app does something else than they say, and why.

## Pitfalls

What has gone wrong in this app, so it doesn't happen again.

## Deploy

Where it runs, how a new version gets there, and what to check afterwards.
