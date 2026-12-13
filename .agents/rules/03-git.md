---
trigger: always_on
---
# Git discipline
- main is release-only; dev is the integration branch. All complete changes reach dev in small focused Conventional Commits after checks pass.
- For parallel work use distinct task branches/worktrees; a designated integrator alone writes shared dev. Check branch, status, task ownership and staged diff before committing. Never stage unrelated files or secrets.
- No force push, shared history rewrite, destructive reset/clean, autonomous release/tag, main merge, branch-policy change or remote push without owner authorization. Never remove another agent's worktree or unstaged work.
