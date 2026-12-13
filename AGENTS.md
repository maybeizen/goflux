# GoFlux repository instructions

Read GOAL.md, PROMPT.md (workflow sections), and all five files below before any change. These are required for Codex as well as Antigravity; explicitly read them even if not injected automatically.

- .agents/rules/01-architecture.md
- .agents/rules/02-quality.md
- .agents/rules/03-git.md
- .agents/rules/04-security-and-provenance.md
- .agents/rules/05-collaboration.md

Fluxer official docs and versioned instance contracts govern wire behavior. DiscordGo is the primary port reference; DisGo is architectural inspiration. Do not implement invented endpoints, events or unsupported Discord features.

100% unit statement coverage per SDK package and aggregate is mandatory, together with meaningful assertions, race tests, static checks and documentation. Run the repository quality gate before committing. Every completed change must reach dev; main is release-only. Use isolated worktrees for concurrent changes and never overwrite another agent's work. No remote publication without owner authorization.

Read docs/development/tasks.md and relevant ADRs before claiming a task; record results, test evidence, blockers and commit IDs. Report the actual checks you ran, not anticipated outcomes. Do not silently waive rules or weaken CI.
