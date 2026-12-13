---
# beans-x38m
title: Sandboxed agent execution
status: draft
type: feature
priority: deferred
tags:
    - idea
created_at: 2026-03-10T10:01:00Z
updated_at: 2026-12-13T10:13:48Z
order: zy
---

Investigate and implement lightweight sandboxing for agent processes running in worktrees. Docker is the most pragmatic starting point (cross-platform, familiar). Could also explore macOS sandbox-exec, Linux bwrap/unshare. Make it opt-in via config (e.g. agent.sandbox: docker). Act is already the default mode. Define how isolation would apply to worktree sessions versus the main workspace, and keep it opt-in.
