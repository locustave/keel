# Feature Workflow

Keel supports adding features to an existing project through a draft-review-approve workflow. Features are scoped workspaces with their own PRD, TDD, and phase plan that get merged into the project manifest when approved.

---

## Overview

The feature workflow has three stages:

```
/new-feature "Feature Name"    →    Review & Edit    →    /approve-feature slug
        │                              │                        │
        ▼                              ▼                        ▼
  Draft workspace              Human reviews PRD,        Merge into project
  docs/features/{slug}/        TDD, phase plan           BUILD_MANIFEST.yaml
```

---

## Stage 1: Draft (`/new-feature`)

In your AI agent, type:

```
/new-feature notification center
```

The agent:

1. **Derives a slug** — `notification-center` (lowercase, hyphens for spaces/special chars)
2. **Asks for a description** — what problem does this feature solve and what should it do?
3. **Reads context** — `agent-rules.md`, `docs/PRD.md`, `docs/TDD.md`, `BUILD_MANIFEST.yaml`
4. **Creates four files** under `docs/features/notification-center/`:

### `PRD.md` — Feature Requirements

```markdown
# PRD: Notification Center

> Extends: docs/PRD.md

## Problem Statement
Users have no way to see recent activity...

## Goals
- Real-time notification feed
- Mark as read/unread

## Non-Goals
- Push notifications to mobile devices

## User Stories
- As a user, I want to see recent notifications...

## Acceptance Criteria
- Notification bell shows unread count
- Clicking a notification marks it as read
```

### `TDD.md` — Feature Technical Design

```markdown
# TDD: Notification Center

> Extends: docs/TDD.md

## Design Summary
Add a notifications table and REST API...

## Components Affected
- internal/db/: add notifications table

## New Components
- internal/notifications/: notification service

## Tech Stack
| Dimension | This feature uses |
|-----------|------------------|
| Language / runtime | Go 1.22 |
| Test runner | go test |
| New dependencies | none |

## Risks and Open Questions
- WebSocket vs polling for real-time updates
```

### `BUILD_MANIFEST.yaml` — Feature Phase Plan

```yaml
feature: notification-center
feature_name: Notification Center
status: draft
phases:
  - phase: 1
    name: Notification Data Model
    goal: Create notifications table and migration
    tasks:
      - Write migration SQL
      - Create notification repository
    exit_criteria:
      - migration applies cleanly
  - phase: 2
    name: Notification API
    goal: REST endpoints for notifications
    tasks:
      - GET /api/v1/notifications
      - PATCH /api/v1/notifications/:id/read
    exit_criteria:
      - go test ./internal/notifications/... exits 0
```

Phase numbers start from 1 within the feature — they are renumbered when approved.

### `STATUS.md` — Lifecycle Tracking

```markdown
# Feature: Notification Center

feature: notification-center
status: draft
created: 2026-07-20
approved:
started:
shipped:
```

### Interactive Review

After creating the files, the agent shows a structured summary:

```
Feature Summary: Notification Center

Problem   : Users have no way to see recent activity
Goals     : - Real-time notification feed
            - Mark as read/unread
Non-Goals : - Push notifications to mobile devices
Approach  : Add notifications table and REST API

Components affected : internal/db/
New components      : internal/notifications/
New dependencies    : none
Blockers            : none

Phase Breakdown:
  Phase 1: Notification Data Model — Create notifications table
    Tasks (2): Write migration SQL, Create notification repository
    Exit criteria (1): migration applies cleanly
  Phase 2: Notification API — REST endpoints
    Tasks (2): GET endpoint, PATCH endpoint
    Exit criteria (1): go test exits 0

Total phases: 2 (will be assigned starting from project phase 7)
```

You can ask questions about any part of the design, request changes, or say "looks good" to finalize.

---

## Stage 2: Review

Before approving, review the generated files:

```
docs/features/notification-center/
├── PRD.md
├── TDD.md
├── BUILD_MANIFEST.yaml
└── STATUS.md
```

Edit any file directly. The feature stays in `draft` status until explicitly approved.

### Blocker Handling

If the TDD identifies blockers (missing backend entity, missing API route, missing migration), the agent surfaces them before creating workspace files. Blockers must be acknowledged before proceeding.

---

## Stage 3: Approve (`/approve-feature`)

When you are satisfied with the feature design:

```
/approve-feature notification-center
```

The agent:

1. **Dry-runs the merge** — `keel merge-feature notification-center` shows what would change
2. **Asks for confirmation** — you review the dry-run output
3. **Executes the merge** — `keel merge-feature notification-center --confirm`
4. **Renumbers phases** — feature phases 1, 2 become project phases 7, 8 (appended after the last existing phase)
5. **Updates STATUS.md** — status changes from `draft` to `approved`
6. **Appends references** — links added to `docs/PRD.md` and `docs/TDD.md`
7. **Generates phase files** — `docs/phases/phase_7.md`, `docs/phases/phase_8.md`

After approval, build the feature phases like any other:

```
/keel-run 7
/keel-run 8
```

---

## CLI Commands

### Merge Feature (used by `/approve-feature`)

```bash
# Dry-run: show what would change
keel merge-feature notification-center

# Execute the merge
keel merge-feature notification-center --confirm
```

### Plan Phases for a Feature

```bash
keel plan-phases \
  --tdd docs/features/notification-center/TDD.md \
  --feature-slug notification-center \
  --confirm
```

---

## Rules

- `/new-feature` does not modify the project `BUILD_MANIFEST.yaml`
- `/new-feature` does not implement product code
- `/approve-feature` does not implement product code
- `/approve-feature` does not run `/keel-run` — it only merges the plan
- Feature phase numbers are local (1, 2, 3) and renumbered at approval
- If `docs/features/{slug}/` already exists, the agent asks before overwriting
