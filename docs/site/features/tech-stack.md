# Tech Stack Detection

During `keel init`, Keel scans your project to detect your tech stack. The confirmed stack is written to `agent-rules.md` so your AI agent never has to guess.

---

## How Detection Works

Keel scans for common project files and configuration:

| Dimension | Files Scanned |
|-----------|--------------|
| **Language / runtime** | `go.mod`, `package.json`, `requirements.txt`, `Cargo.toml`, `pom.xml`, `build.gradle`, `Gemfile`, `mix.exs` |
| **Data storage** | `docker-compose.yml` (service names), connection strings, ORM configs |
| **Frontend / UI** | React (`react` in package.json), Vue, Angular, Svelte, or server templates |
| **Test runner** | `go test` (Go), `jest`/`vitest` (JS), `pytest` (Python), `cargo test` (Rust) |
| **Deployment target** | `Dockerfile`, `docker-compose.yml`, `k8s/`, `serverless.yml`, `fly.toml` |

---

## Interactive Confirmation

For each dimension, Keel shows what it detected and lets you confirm or override:

```
  Detected tech stack:
    Language / runtime  : Go 1.22
    Data storage        : PostgreSQL
    Frontend / UI       : (not detected)
    Test runner         : go test
    Deployment target   : Docker Compose

  Confirm or edit each value:

  Language / runtime [Go 1.22]:         ← press Enter to accept
  Data storage [PostgreSQL]:            ← press Enter to accept
  Frontend / UI []: React + Vite        ← type to override
  Test runner [go test]:                ← press Enter to accept
  Deployment target [Docker Compose]:   ← press Enter to accept
```

### Non-Interactive Mode

When stdin is not a terminal (e.g., CI), Keel uses detected values as-is without prompting.

### Skipping Detection

```bash
keel init --skip-detect
```

The tech stack section in `agent-rules.md` will have placeholder dashes. The agent will ask tech stack questions during Phase 0 when generating the TDD.

---

## Where the Stack Is Stored

The confirmed stack is written to the `## Tech Stack` section of `agent-rules.md`:

```markdown
## Tech Stack

| Dimension          | Decision              |
|--------------------|-----------------------|
| Language / runtime | Go 1.22               |
| Data storage       | PostgreSQL            |
| Frontend / UI      | React + Vite          |
| Test runner        | go test               |
| Deployment target  | Docker Compose        |
```

---

## How the Agent Uses It

1. **During Phase 0** — The agent reads `agent-rules.md`. If the tech stack is populated, it skips tech stack questions and uses those values directly when generating the TDD.

2. **During every phase** — The agent reads `agent-rules.md` first (it is the repo constitution). The tech stack ensures the agent uses your chosen language, framework, and tools.

3. **During `/new-feature`** — Feature TDDs include a tech stack table that must match `agent-rules.md`. The agent cannot introduce new languages or frameworks without explicit approval.

---

## Changing the Stack

Edit `agent-rules.md` directly. The agent reads whatever is there. There is no lock or validation on the tech stack values — they are advisory instructions that the agent follows.

If you change the stack mid-project (e.g., switching from PostgreSQL to SQLite), update `agent-rules.md` and regenerate phase files:

```bash
keel plan-phases --confirm
```
