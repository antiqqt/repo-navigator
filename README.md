# RepoNavigator

RepoNavigator is a local, scaffolded multi-agent automation tool for working on Git repositories in Go. It combines a heuristic repository analyzer, a Genkit-backed planner that emits structured tasks, a ReAct-style coder constrained to sandboxed filesystem and test tools, an automated reviewer, and human-in-the-loop approval before patches are recorded for `git apply`.

The command-line program is **`reponavigator`** (`go install` / `go build` produce this binary).

## Prerequisites

- **Go** (see **`go`** version in **`go.mod`**; adjust locally if needed for your toolchain).
- For commands that invoke the language model (**`plan`**, **`run`**): an [OpenAI API key](https://platform.openai.com/api-keys). Set **`OPENAI_API_KEY`** in the environment; the [`compat_oai/openai` Genkit plugin](https://pkg.go.dev/github.com/firebase/genkit/go/plugins/compat_oai/openai) reads it when no key is set in application code. Without credentials, **`Init`** fails and planner/coder/reviewer flows will not run.
- **Docker Desktop** (or any Docker Engine with the **`docker`** CLI on **`PATH`**) **only when** **`sandbox.mode`** is **`docker`**. Images are pulled on first use unless already present locally.

Model IDs use Genkit references with the **`openai/`** provider prefix (for example **`openai/gpt-4o-mini`**), matching the default in **`internal/config`**.

## Build

From the repository root:

```bash
make build
```

Install into `GOBIN`:

```bash
go install ./cmd/bin/reponavigator
```

## Commands

Paths default to **`.`** when omitted.

### `analyze`

Emits repository summary JSON (no LLM). Useful for inspecting what the planner will see.

```bash
./reponavigator analyze
./reponavigator analyze /path/to/repo
```

### `plan`

Runs the analyzer plus the planner Genkit flow and prints structured task JSON.

```bash
./reponavigator plan
./reponavigator plan /path/to/repo --verbose
```

### `run`

Runs the full orchestration loop: summarize the repo, plan tasks, run the coder tools per task, execute sandbox `go test ./...`, run the reviewer, repair up to **`max_iterations`**, then prompt for patch approval unless **`--auto-approve`** is set.

```bash
./reponavigator run .
./reponavigator run /path/to/repo --max-iterations 5 --verbose
./reponavigator run . --auto-approve
```

With optional HTTP human-in-the-loop listener (writes decisions into an internal queue; CLI still previews the patch afterward unless you tighten that in code):

```bash
./reponavigator run . --hitl-listen :8099
```

### `test`

Runs the sandbox wrapper around `go test ./...` and prints a **`SandboxReport`** JSON object (`stdout`, `stderr`, `exit_code`, `succeeded`, etc.). Does not call the planner or coder.

```bash
./reponavigator test .
./reponavigator test /path/to/repo
```

Force a dry stub (no subprocess) via config (see **`sandbox.mode: noop`** below):

```bash
REPONAVIGATOR_SANDBOX_MODE=noop ./reponavigator test .
```

Run tests inside a container (**`sandbox.mode: docker`**; same behavior for **`run`**):

```bash
REPONAVIGATOR_SANDBOX_MODE=docker ./reponavigator test .
```

### `apply`

Applies the last approved unified diff staged under **`.reponavigator/approved.patch`** (created after Human Approve during **`run`**). Prefer **`--check`** first.

```bash
./reponavigator apply .
./reponavigator apply --check .
```

Global flags apply to commands that honor them (**`analyze`** only uses **`--verbose`** indirectly via logging):

```bash
./reponavigator --verbose analyze .
```

## Configuration

Configuration is layered: **defaults** inside the loader, optional **`~/.reponavigator.yaml`**, **`./.reponavigator.yaml`**, environment variables prefixed with **`REPONAVIGATOR_`**, then CLI overrides where implemented.

Examples of environment overrides:

```bash
export OPENAI_API_KEY=sk-...
export REPONAVIGATOR_MODEL=openai/gpt-4o
export REPONAVIGATOR_MAX_ITERATIONS=5
export REPONAVIGATOR_MAX_RE_ACT_STEPS_PER_ROUND=16
export REPONAVIGATOR_SANDBOX_MODE=subprocess   # subprocess | noop | docker
# When using docker mode, optional image override (defaults to golang:bookworm):
# export REPONAVIGATOR_SANDBOX_DOCKER_IMAGE=golang:1.26-bookworm
export REPONAVIGATOR_HITL_LISTEN=:8099
export REPONAVIGATOR_HITL_AUTO_APPROVE=false
```

Example **`~/.reponavigator.yaml`**:

```yaml
model: openai/gpt-4o-mini
max_iterations: 5
max_re_act_steps_per_round: 12
sandbox:
  mode: subprocess
hitl:
  listen: ''
  auto_approve: false
logging:
  verbose: false
```

CLI flags merge as follows: **`--verbose`** updates logging level; **`--auto-approve`** ORs with **`hitl.auto_approve`** so either config or CLI can enable auto-approve; **`--max-iterations N`** replaces the iteration cap when **`N > 0`**; a nonempty **`--hitl-listen`** overrides **`hitl.listen`**.

### Sandbox modes (**`sandbox.mode`**)

| Mode                       | Behavior                                                                                                                                                                                                                                                                        |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`subprocess`** (default) | Runs **`go test ./...`** on the host with working directory set to the repo (no container).                                                                                                                                                                                     |
| **`noop`**                 | Skips **`go test`**; **`SandboxReport`** still returns success unless you tighten that in code.                                                                                                                                                                                 |
| **`docker`**               | Runs **`docker run`** with the repo bind-mounted read/write at **`/workspace`**, **`go test ./...`** inside the chosen image. On macOS/Linux, **`docker run`** uses **`--user`** with the current host UID/GID so files written in the mount are unlikely to become root-owned. |

For **`docker`**, align **`sandbox.docker.image`** with the Go version implied by **`go.mod`** when possible (for example **`golang:1.26-bookworm`**) so **`go test`** matches your module’s toolchain. The default **`golang:bookworm`** tracks the **`bookworm`** image line from the official Go images; override it whenever you need an exact toolchain or extra OS packages (use a custom **`Dockerfile`** image if required).

Example **`sandbox`** block for Docker (equivalent env: **`REPONAVIGATOR_SANDBOX_MODE`**, **`REPONAVIGATOR_SANDBOX_DOCKER_IMAGE`**):

```yaml
sandbox:
  mode: docker
  docker:
    image: golang:bookworm
```

## Optional HTTP endpoint (HITL)

When **`REPONAVIGATOR_HITL_LISTEN`** or **`--hitl-listen`** is set, the process starts an HTTP helper:

- **`GET /healthz`** — readiness probe.

- **`POST /v1/patch-decision`** — JSON body shaped like:

```json
{
  "decision": "approve",
  "edited_patch": "",
  "note": "optional operator note"
}
```

`decision` must align with **`internal/models`** values: **`approve`**, **`reject`**, or **`edit`** (see **`HumanPatchDecision`**). If the channel backlog is full, the server responds with **503**.

## Outputs

Working directory under an analyzed repo root:

| Path                                | Purpose                                                                                        |
| ----------------------------------- | ---------------------------------------------------------------------------------------------- |
| **`.reponavigator/proposed.patch`** | Written when the coder tool **`apply_patch`** records a unified diff proposal.                 |
| **`.reponavigator/approved.patch`** | Written after human approval (material used by **`git apply`** and **`reponavigator apply`**). |

## Architecture (high level)

- **`internal/agents`** — Planner, coder, and reviewer wrappers that call Genkit-defined flows only.
- **`internal/llm`** — Genkit **`Init`** (OpenAI plugin under **`compat_oai/openai`**), tool registration bridging **`internal/tools`**, and **`DefineFlow`** wrappers for planner, coder (tool loop + final diff sentinels), and reviewer (**`GenerateData`**).
- **`internal/orchestrator`** — Deterministic state transitions, sandbox test runs, reviewer feedback into repair prompts, **`skipCoderNext`** after manual patch edits.
- **`internal/tools`** — **`read_file`**, **`list_files`**, **`apply_patch`**, **`run_tests`**, **`ask_human`**, injected through a **`Registry`**.
- **`internal/human`** — CLI-driven prompts; optional **`HTTPDecisions`** channel for **`api`** server.

This repository is intentionally a minimal scaffold: tighten prompts, add persistence, widen providers, or harden sandboxing before production use.
