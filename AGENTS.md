# AGENTS.md — working in this repo

Read this before your first edit. Palate is a Go CLI (`go 1.26`, module
`github.com/thinhkhuat/palate`); CI is `.github/workflows/ci.yml`, and it is the gate.

## Two kinds of work, two trees

| | Tree | What belongs there |
|---|---|---|
| **Product line** | this checkout, branch `main` | Shippable change: features, fixes, docs. Committed straight to `main`, released from a tag. |
| **Experiments** | a worktree on an `exp/*` branch | Anything exploratory or undecided: harness wiring, DeepSeek-Harness (DSH) integration, probes, spikes. |

The rule behind the split: `main` stays shippable at every commit, so a failed
experiment cannot strand the product line.

## Worktree rules

- **Outside the checkout**, as a sibling: `../tk-taste-worktrees/<name>/`. A worktree
  placed *inside* the repo shows up as untracked noise and doubles every
  grep / find / glob result for every later agent — that already happened here
  (2026-09-10) and cost real review time.
- **Create:** `git worktree add ../tk-taste-worktrees/<name> -b exp/<name> main`
- **Copy the gitignored local config** the tooling reads (`.claude/settings.local.json`),
  checking each path with `git check-ignore` first so tracked files are never duplicated.
- **Dependencies:** `go mod download`. There is no codegen or pre-build step.
- **Isolate state:** `export PALATE_HOME=<worktree>/.palate` for any `init`, `doctor` or
  write test, so a smoke run never touches a real taste store.
- **Delete when the experiment ends:** `git worktree remove ../tk-taste-worktrees/<name>`,
  and drop the branch if it never shipped. Every stale worktree is noise in every future
  agent's search results.
- `git worktree list` is the truth about what exists. `AGENTS.local.md` (gitignored,
  machine-specific) lists the live ones with their paths; when the two disagree, trust
  `git worktree list`.

## Verify before you claim it works

Run the CI gate in the tree you changed:

```sh
go vet ./...
go test ./...
CGO_ENABLED=0 go build -o /tmp/palate ./cmd/palate
export PALATE_HOME=$(mktemp -d)          # keep the smoke test off any real store
/tmp/palate init && /tmp/palate doctor   # doctor must end with "doctor: green"
```

## Records

- Product decisions go in `docs/decisions.md` as a numbered row: path-agnostic, with
  revert steps.
- Internal working records — plans, reports, gate artifacts, machine paths — stay local
  by policy (decision 53).
