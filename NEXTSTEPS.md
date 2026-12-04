# Next steps

Where each line of work left off. Work items live in GitHub issues; this file points at them.
Maintained by /checkpoint: one thread per branch, pruned when the branch merges.

## At a glance

- master — PR #9 merged — next: cut v0.1.17 with `/release`
- This run: dropped memfs/lend-bytes (PR #9 merged)

## master

- **Last touched**: 2026-12-04 (Srirams-MacBook-Pro:newstack/goutils/master)
- **Ticket**: PR #9 (merged as 5ad33a8), for panyam/agni#2132
- **Why**: agni's s-expression parser reads lent bytes through `BorrowBytes` (panyam/agni#2135), and it needs a tagged goutils to bump to.
- **Where it stopped**: `memfs` open files lend their contents. The CHANGELOG has it under `[Unreleased]`, and CAPABILITIES.md still says 0.1.16.
- **Next action**: run `/release` for v0.1.17, then bump goutils in agni.
- **Open questions**: should a test check that a memfs mounted in `mountfs` still lends? It does today, because `mountfs.Open` returns inner files unwrapped.
