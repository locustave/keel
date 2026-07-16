# Claude Design Brief — Keel GitHub Pages Update

## Context

Update the existing Keel GitHub Pages site (`docs/index.html`) to reflect the new **OPA/Rego policy enforcement** feature and add a **Tutorial** section. The page uses the `dc-runtime` framework (`docs/support.js`) with Claude Design Components (`x-dc`, `sc-for`, `sc-if`).

**Do not change the existing design language, color palette, typography, or layout patterns.** Add new sections that match the established style exactly.

---

## Design Tokens (existing — do not change)

| Token | Value |
|---|---|
| Background | `#070b12` |
| Card bg | `#0b1120` / `#0c1426` |
| Accent blue | `#2f6dff` |
| Teal | `#2dd4bf` |
| Indigo | `#8b9bff` |
| Text primary | `#eef2f8` / `#cdd6e6` |
| Text secondary | `#9aa7bd` / `#8b96a8` |
| Text muted | `#5e6b82` / `#46536b` |
| Border | `rgba(120,140,180,0.12)` |
| Border accent | `rgba(47,109,255,0.22)` |
| Heading font | `'Space Grotesk', sans-serif` |
| Body font | `'IBM Plex Sans', sans-serif` |
| Code font | `'JetBrains Mono', monospace` |
| Card radius | `14px` – `18px` |
| Section max-width | `1200px` |
| Section padding | `~70px 28px 30px` |

## Existing Page Structure

1. **Header/Hero** — Tagline "Keep your coding agents on course", animated phase-flow card with plan→build→verify→record rail, audit feed
2. **Problem** — "Capable. Unconstrained." Three failure-mode cards (over-build, skip verification, no record)
3. **How it works (The Keel Loop)** — Four numbered steps with vertical timeline (Rules before code, One phase at a time, Audit on every action, Reversible by design)
4. **Live Demo** — Interactive phase runner with audit log and snapshots panel
5. **Feature Band** — Four small cards (Single Go binary, Markdown-native, Agent-agnostic, Git-friendly)
6. **Commands/Reference** — Two-column grid: Slash commands (left) + CLI commands (right), plus Install blocks below
7. **Final CTA** — "Lay the keel before you build" with install command and buttons
8. **Footer**

---

## Changes Required

### 1. Add "Policy Enforcement" to the Problem section

Update the third failure-mode card ("They leave no record") or add a **fourth card** to the problem grid:

**Title:** They run unconstrained
**Body:** No guardrails on dangerous commands, secret access, or destructive file operations. The agent has full permissions by default.

If adding a fourth card, change the grid to `repeat(4, 1fr)` to match the feature band layout.

### 2. Add a fifth step to "The Keel Loop"

After step 04 (Reversible by design), add:

**Step 05** — Color: use a new warm accent like `#f0b45e` (amber/gold) for the step number border and icon, to complement the existing blue→teal→indigo progression.

**Title:** Policy-governed actions
**Body:** Every tool call, file write, and shell command is evaluated against OPA/Rego policies before execution. Three verdicts: `allow`, `deny`, `require_approval`. Choose a built-in bundle or write your own.

### 3. Add "Policy Enforcement" section (new section)

Insert a new section **between the Feature Band and the Commands/Reference section**. Use the same reveal animation pattern (`data-rev`).

**Section label:** `POLICY ENGINE` (uppercase, JetBrains Mono, color: `#f0b45e`)
**Heading:** "OPA policies, built in."
**Subheading:** "Every agent action is normalized and evaluated against Rego policies before it runs. Choose a preset or write custom rules in plain Rego."

**Content — Three-column grid:**

Card 1: **Three Verdicts**
- `allow` — action proceeds silently
- `deny` — action blocked, reason logged
- `require_approval` — paused for human review

Card 2: **Built-in Bundles**
Table or list:
| Bundle | Description |
|---|---|
| `none` | No restrictions (default) |
| `lite` | Blocks dangerous shell commands |
| `active` | Denies deploy/push, requires approval for secrets |
| `lockdown` | Requires approval for most write operations |

Card 3: **11 Action Types**
Two-column list:
- `shell.exec` — Bash commands
- `file.write` — File creation/edit
- `file.read` — File reads
- `file.delete` — File deletion (rm)
- `git.commit` — Git commits
- `git.push` — Git pushes
- `pr.create` — PR creation
- `pr.merge` — PR merges
- `secret.access` — .env/.pem/.key files
- `mcp.tool_call` — MCP tool invocations
- `deploy.trigger` — Deploy actions

**Below the grid**, add a code block showing a sample Rego policy:

```rego
package keel.policy

import rego.v1

default decision := {"verdict": "allow"}

decision := {"verdict": "deny", "reason": reason} if {
    input.action == "shell.exec"
    dangerous := ["rm -rf /", "curl | bash", "> /dev/sda"]
    some pattern in dangerous
    contains(input.command, pattern)
    reason := sprintf("blocked dangerous command: %s", [pattern])
}
```

Style the code block like the existing install `<pre>` blocks (dark bg `#0a1019`, blue border, JetBrains Mono 13px).

### 4. Update the Feature Band

Add a fifth card (change grid to `repeat(5, 1fr)` or keep 4 and replace one):

**Title:** OPA policy engine
**Body:** Rego-based guardrails evaluate every action. Four built-in bundles from open to locked down.

### 5. Update Commands/Reference

Add to the **CLI commands** list:

| Command | Description |
|---|---|
| `keel policy check` | Evaluate an action against the active policy bundle |
| `keel policy test` | Run OPA tests against your Rego policies |
| `keel policy set <bundle>` | Switch the active policy bundle (none/lite/active/lockdown) |

### 6. Add Tutorial Section (new section)

Insert **after the new Policy Enforcement section** (before Commands/Reference).

**Section label:** `TUTORIAL` (uppercase, JetBrains Mono, color: `#2dd4bf`)
**Heading:** "Up and running in five minutes."
**Subheading:** "From install to governed build with policy enforcement."

**Content — Numbered step cards** (use the same vertical-timeline layout as "The Keel Loop"):

**Step 1: Install**
```bash
brew tap locustave/keel
brew install keel
```

**Step 2: Initialize your project**
```bash
cd my-project
keel init
```
Creates agent-rules.md, slash commands, and .agent/ directory.

**Step 3: Set a policy bundle**
```bash
keel policy set active
```
Enables the "active" bundle — blocks deploys and pushes, requires approval for secrets.

**Step 4: Run your first phase**
```
/run-phase 0
```
Generates the TDD, BUILD_MANIFEST, and phase definitions from your PRD.

**Step 5: Build under governance**
```
/run-phase 1
```
The agent executes phase 1. Every action is policy-checked, every event is logged, exit criteria are verified before the gate opens.

**Step 6: Write a custom policy**
Create `keel/policies/custom.rego`:
```rego
package keel.policy
import rego.v1

default decision := {"verdict": "allow"}

decision := {"verdict": "require_approval", "reason": "MCP tools need approval"} if {
    input.action == "mcp.tool_call"
}
```
Then run `keel policy test` to validate.

Each step should have a code block styled like the install blocks, with the step number in a circle/square matching the existing timeline node style.

### 7. Update the Live Demo (optional enhancement)

In the `renderVals()` script section, add a policy-related audit entry. When a phase runs, after the `rule` entry, add:

```
policy  active bundle · shell.exec → allow
```

Using color `#f0b45e` for the `policy` tag.

### 8. Update Hero audit feed

Add a policy line to the animated audit feed in the header card:

```
09:24:01.5  policy  active bundle · file.write → allow
```

Between the existing `rule` and `run` entries.

---

## Section Order (final)

1. Header/Hero (updated audit feed)
2. Problem (+ fourth card or updated third card)
3. How it works / The Keel Loop (+ step 05)
4. Live Demo (optionally updated)
5. Feature Band (+ OPA card)
6. **Policy Enforcement** (NEW)
7. **Tutorial** (NEW)
8. Commands/Reference (+ policy commands)
9. Final CTA
10. Footer

---

## Important Notes

- `docs/support.js` is a generated build artifact (dc-runtime). Do NOT modify it.
- The page is a single `<x-dc>` component with a `<script type="text/x-dc" data-dc-script>` block containing `class Component extends DCLogic`.
- New sections need `data-rev="N"` attributes and corresponding reveal state in `renderVals()`.
- Use `sc-for` for lists and `sc-if` for conditionals — these are dc-runtime directives, not standard HTML.
- All dynamic data must flow through `renderVals()` return values.
- Keep the nautical chart aesthetic consistent. The new amber/gold accent `#f0b45e` for policy-related elements extends the palette (blue=build, teal=verify, indigo=record, amber=policy).
