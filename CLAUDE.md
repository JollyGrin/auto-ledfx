- ONLY on fresh context: load SKILLS.md, then check docs/\_current for prd & checklist for next steps
- always document your progress in the docs/\_current/checklist\*.md at the end of completing a phase.
- when running server: if there is a port conflict (old one didn't shut down) just run cli command killports PORT (replace port with desired port to kill)

## Context & memory

- When compacting, always preserve the list of modified files, the task's
  acceptance criteria, the build/test command, the PR URL, and the
  `STATUS:` line contract.
- Auto memory (`~/.claude/projects/<repo>/memory/`) holds Claude-written
  notes — corrections and confirmed approaches, one lesson per file. Don't
  save what the repo, its docs, or git history already record.
