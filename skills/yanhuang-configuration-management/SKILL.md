---
name: yanhuang-configuration-management
description: Help YanHuang users manage projects, environments, configuration groups, key-value items, strategy targeting, gray rollout, publishing, archiving, cross-environment sync and rollback from the admin console. Use for configuration operations and release workflow questions.
---

# YanHuang Configuration Management

## Overview

Guide users through safe configuration creation and release without bypassing approval or version history.

## Resource Model

```text
Project -> Environment -> Config Group -> Config Item -> Version
```

## Standard Workflow

1. Create the project and application.
2. Create environments such as `dev`, `staging`, `production`.
3. Create a configuration group.
4. Add typed configuration items.
5. Create release strategies for devices, versions, regions or IP groups.
6. Save a draft and inspect the field-level approval diff.
7. Publish after approval.
8. Verify client fetch and event impact.
9. Roll back using version history if needed.

## Cross-environment Sync

- Preview differences before applying.
- Review created, updated, unchanged and conflicting resources.
- Force apply only after accepting conflict risk.
- Use sync records to rollback to the pre-sync snapshot.

## Safe Publishing

- Publish to `dev` or `staging` first.
- Start rollout at a low percentage.
- Monitor device online rate, event volume and experiment metrics.
- Keep the previous version available for rollback.
- Do not reuse production App Key in development.

## Permission Guidance

- Config managers create and publish resources.
- Developers submit changes when approval is required.
- Auditors review field diffs and approve or reject.
- Viewers cannot publish, archive, delete or sync.
