# Project Instructions for AI Agents

This file provides instructions and context for AI coding agents working on this project.

<!-- BEGIN BEADS INTEGRATION v:1 profile:minimal hash:1105d646 -->
## Beads Issue Tracker

This project uses **bd (beads)** for issue tracking. Run `bd prime` to see full workflow context and commands.

### Quick Reference

```bash
bd ready              # Find available work
bd show <id>          # View issue details
bd update <id> --claim  # Claim work
bd close <id>         # Complete work
```

### Rules

- Use `bd` for ALL task tracking — do NOT use TodoWrite, TaskCreate, or markdown TODO lists
- Run `bd prime` for detailed command reference and session close protocol
- Use `bd remember` for persistent knowledge — do NOT use MEMORY.md files

**Architecture in one line:** issues live in a local Dolt DB; sync uses `refs/dolt/data` on your git remote; `.beads/issues.jsonl` is a passive export. See https://github.com/gastownhall/beads/blob/main/docs/core-concepts/sync-concepts.md for details and anti-patterns.

## Agent Context Profiles

The managed Beads block is task-tracking guidance, not permission to override repository, user, or orchestrator instructions.

- **Conservative (default)**: Use `bd` for task tracking. Do not run git commits, git pushes, or Dolt remote sync unless explicitly asked. At handoff, report changed files, validation, and suggested next commands.
- **Minimal**: Keep tool instruction files as pointers to `bd prime`; use the same conservative git policy unless active instructions say otherwise.
- **Team-maintainer**: Only when the repository explicitly opts in, agents may close beads, run quality gates, commit, and push as part of session close. A current "do not commit" or "do not push" instruction still wins.

## Session Completion

This protocol applies when ending a Beads implementation workflow. It is subordinate to explicit user, repository, and orchestrator instructions.

1. **File issues for remaining work** - Create beads for anything that needs follow-up
2. **Run quality gates** (if code changed) - Tests, linters, builds
3. **Update issue status** - Close finished work, update in-progress items
4. **Handle git/sync by active profile**:
   ```bash
   # Conservative/minimal/default: report status and proposed commands; wait for approval.
   git status

   # Team-maintainer opt-in only, unless current instructions forbid it:
   git pull --rebase
   git push
   git status
   ```
5. **Hand off** - Summarize changes, validation, issue status, and any blocked sync/commit/push step

**Critical rules:**
- Explicit user or orchestrator instructions override this Beads block.
- Do not commit or push without clear authority from the active profile or the current user request.
- If a required sync or push is blocked, stop and report the exact command and error.
<!-- END BEADS INTEGRATION -->


## Build & Test

### Go Orchestrator (Hermetic Default Suite)
```bash
cd orchestrator-go && go test -count=1 ./...
```
- Runs 100% offline/hermetic (live-LLM and live-Minecraft integration tests are gated behind build tags).
- **A stuck agent fails the run.** The System 1 watchdog only reports (ADR-041 section 4): a refused activity, daylight without progress, or thrashing work fails every test package that runs agents (`watchdogtest.Main` in `TestMain`). Fix the cause in the owning activity; never tune the watchdog or add a rescue. A test that leaves an agent stuck on purpose, or shows a fault already filed, declares it with `watchdogtest.Expect`, which fails once the firing stops.

### Go Race Detector (System 1 & Agent Runtime)
```bash
cd orchestrator-go && go test -race -count=1 ./internal/agent/... ./internal/system1/...
```

### Live-LLM Integration Suite (Requires Running OpenAI-Compatible Endpoint)
```bash
cd orchestrator-go && go test -tags livellm -v ./test/integration -run TestLiveLLM
```

### Architecture Size & Complexity Baseline Check
```bash
./scripts/check-arch-budgets.sh          # Report mode (always exits 0)
./scripts/check-arch-budgets.sh --strict # Enforce recorded baseline ceilings
```

### Capability Coverage Matrix
```bash
./scripts/check-capability-coverage.sh           # Report coverage % (always exits 0)
./scripts/check-capability-coverage.sh --strict  # Fail on any GAP/partial row or missing referenced test
./scripts/check-capability-coverage.sh --deep    # Also verify Go tests via `go test -list`
```
- Matrix: `doc/capability-coverage.yaml` (source of truth) and `doc/capability-coverage.md` (generated via `--emit-md`).
- **Definition of Done:** a new agent feature or capability is not done until it has a row in the matrix and a smoke test (integration-sim, replay, GameTest or live level; a unit test alone does not count), and its gameplay specification in `doc/specs` is current (see below).

### Gameplay Specifications (`doc/specs`)
- One Gherkin `.feature` file per feature, describing the behavior **wanted** in the game, in game terms with no code names. Read the relevant file before changing a behavior. `doc/specs/README.md` has the conventions.
- **Definition of Done:** when a desired behavior is stated or changed, or a feature's status changes, update its scenario in the same piece of work. Add a file for a feature that has none.
- Status tags: `@built` (implemented and covered by tests, not necessarily seen in play), `@partial`, `@planned`, `@to-confirm`. Do not mark unverified work `@built`.
- A spec records what is wanted; ADRs record how it is built. Where they disagree, tag the scenario `@to-confirm` and ask.

### NeoForge Server Mod
```bash
./gradlew :mod-neoforge:build
```

### Live Agent Smoke (before handing a build to a playtest)
```bash
./scripts/live-agent-smoke.sh               # 6 real agents, 10 min, throwaway server and XDG sandbox
```
- Runs on a fixed world seed (`SEED` overrides it), so results are comparable between runs; play still varies.
- Three phases: morning, forced hunger, night. Fails on a stalled or silent brain, an unanswered chat, an action repeated without moving, a long emergency, an activity pushed and popped over and over, endless bed attempts, any watchdog report (the `FLAG ... WATCHDOG` lines: an agent refused, standing still or thrashing, which nothing rescues), or an agent dying to the world (drowning, fire, falls, hunger). Simulation fixtures can differ from the live server (recipes, terrain), so run this as well.

### Sandbox Play Test (watch agents play, without touching the install)
```bash
./scripts/sandbox-playtest.sh               # 6 agents, 1 in-game day (about 20 min), user's world seed
DAYS=3 ./scripts/sandbox-playtest.sh        # length in in-game days (24000 world ticks each; fractions allowed)
AGENTS="able bert" DAYS=0.1 ./scripts/sandbox-playtest.sh
```
- Same throwaway server and XDG sandbox as the smoke (`scripts/lib/live-sandbox.sh`), but in its own game directory: world, agents, clan records and server config are new every run. `SEED` overrides the seed.
- Nothing is forced (no hunger, time changes or chat) and nothing passes or fails; the summary's `FLAG` lines include every watchdog report. Interrupt to stop early. `difficulty`, `view-distance` and `simulation-distance` come from the install's `server.properties` (read only; default normal, 10, 10).
- Every run that got as far as starting the server, interrupted or not, is archived to `~/.local/share/civquest-playtests/<date>-sbN/`: `config`, `share`, `state` (agent logs, events, `server.log`), `server` (world, logs, properties), `deployed-commit.txt` (plus `uncommitted.diff` if the tree was dirty), `run.txt` and the per-agent `summary.txt`.
- Never writes to `~/.local/share/civquest`, `~/.config/civquest` or `~/.local/state/civquest`, and does not start or stop the install's server or daemon.
- **No player joins:** agents count as players (cq-1ey), so mobs spawn and despawn and crops and saplings grow round each agent within the vanilla radius (128 blocks), as in a connected play test. **Limit:** phantoms never spawn for agents (cq-quf), and nothing a human does (chat, trade, gifts) happens.
- **Load:** each agent loads and ticks chunks like a player (`view-distance`, `simulation-distance`), so agents far apart cost as much as players far apart.

## Architecture Overview

_Add a brief overview of your project architecture_

## Conventions & Patterns

_Add your project-specific conventions here_
