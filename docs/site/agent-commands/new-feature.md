# /new-feature

Draft a feature workspace for a new product feature.

---

## Usage

```
/new-feature <feature name>
```

**Examples:**

```
/new-feature notification center
/new-feature User Authentication
/new-feature CSV Export v2
```

The feature name is converted to a slug: lowercase, spaces and special characters replaced with hyphens.

| Input | Slug |
|-------|------|
| `notification center` | `notification-center` |
| `User Authentication` | `user-authentication` |
| `CSV Export v2` | `csv-export-v2` |

---

## Workflow

### 1. Ask for Description

After parsing the feature name, the agent asks:

```
Feature: Notification Center

Before I draft the workspace, give me a short description of this feature.
What problem does it solve and roughly what should it do?
```

The agent waits for your response. All generated content flows from your description.

### 2. Read Context

Before creating files, the agent reads:
- `agent-rules.md` (Tech Stack section)
- `docs/PRD.md`
- `docs/TDD.md`
- `BUILD_MANIFEST.yaml` (for phase numbering)

### 3. Create Feature Workspace

Four files under `docs/features/{slug}/`:

| File | Content |
|------|---------|
| `PRD.md` | Scoped feature requirements |
| `TDD.md` | Feature technical design |
| `BUILD_MANIFEST.yaml` | Feature phase plan (phases numbered 1, 2, 3...) |
| `STATUS.md` | Lifecycle tracking (status: draft) |

### 4. Review Summary

The agent shows a structured summary of everything it generated:

```
Feature Summary: Notification Center

Problem   : Users have no way to see recent activity
Goals     : - Real-time notification feed
            - Mark as read/unread
Non-Goals : - Push notifications
Approach  : Add notifications table and REST API

Components affected : internal/db/
New components      : internal/notifications/
New dependencies    : none
Blockers            : none

Phase Breakdown:
  Phase 1: Data Model — Create notifications table
    Tasks (2): migration, repository
    Exit criteria (1): migration applies cleanly
  Phase 2: API — REST endpoints
    Tasks (2): GET, PATCH
    Exit criteria (1): go test exits 0

Total phases: 2 (will be assigned starting from project phase 7)

Questions? Ask about any part of the PRD, TDD, or phase plan.
Say "looks good" to continue.
```

### 5. Interactive Review

You can:
- **Ask questions** — "Why did you split it into two phases?" "What about WebSocket support?"
- **Request changes** — "Add a phase for WebSocket notifications" "Remove the non-goal about push"
- **Approve** — Say "looks good", "approve", "continue", "done", or "lgtm"

The agent does not proceed to the final report until you signal approval.

### 6. Final Report

```
New Feature Draft

Feature name : Notification Center
Slug         : notification-center
Workspace    : docs/features/notification-center/

Files created:
- docs/features/notification-center/PRD.md
- docs/features/notification-center/TDD.md
- docs/features/notification-center/BUILD_MANIFEST.yaml
- docs/features/notification-center/STATUS.md

Feature phases drafted: 2 phases (numbered 1-2, renumbered at approval)
Current last project phase: 6
Phases will be assigned starting from: 7

Next step:
Review and edit docs/features/notification-center/ then run:

  /approve-feature notification-center
```

---

## Blocker Handling

If the TDD identifies blockers (missing database table, missing API route, missing migration), the agent surfaces them before creating files. You must acknowledge each blocker before proceeding.

---

## Rules

- Does not modify project `BUILD_MANIFEST.yaml`
- Does not modify `docs/PRD.md` or `docs/TDD.md`
- Does not implement product code
- Does not create `docs/phases/` files
- Feature phases start from 1 (renumbered at approval)
- Stops if `docs/features/{slug}/` already exists
- Does not introduce tech stack changes outside `agent-rules.md`
