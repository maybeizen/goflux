---
trigger: always_on
---
# Collaboration
- Only claim work through the task ledger/coordinator. Declare files, dependencies, acceptance criteria and base SHA. Do not edit unowned files; ask the coordinator to update shared contracts.
- Independent research may run concurrently; dependent coding waits for agreed interfaces. Each writer has its own worktree. Only integrator merges/cherry-picks to dev and updates canonical ledger.
- A second agent reviews risky changes independently; author addresses findings. Never treat another agent's summary as proof: inspect diff and rerun checks on integrated dev.
- Handoffs include commit SHA, changes, sources, tests and actual outputs, coverage, limitations and next task. Preserve prior work; do not mark done until dev contains the verified commit.
