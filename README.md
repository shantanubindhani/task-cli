# task

A command-line task manager that lives inside your shell. Add tasks, break them into subtasks, track completion progress automatically, and pull up reports of what you've finished over the last day, week, month, quarter, half-year, or year.

Nothing gets permanently deleted — completed and removed tasks are archived, so your history stays queryable.

---

## Features

- **Main tasks and subtasks**, created straight from the command line
- **Context switching** — set a main task as "current" so new tasks are added as its subtasks, without repeating an ID every time
- **Automatic progress tracking** — a main task's completion is derived from how many of its subtasks are done
- **Safe completion/restore** — completing a main task with open subtasks asks for confirmation; restoring a subtask automatically reopens its parent if needed
- **Soft deletes** — deleted tasks are archived, not erased, preserving history for reporting
- **Built-in reports** — see what you completed in the last day/week/month/quarter/half-year/year, with how long each task took
- **Tabular listings** — context-aware `list` with flags for pending/all/done, dynamically aligned columns
- **Paginated listings** for both `list` and `report`
- Local storage via SQLite, no server, no account, no network calls

---

## Requirements

- [Go](https://go.dev/dl/) 1.22 or later
- Windows (the current build/install steps below are Windows-specific; the underlying Go code is cross-platform and `go build`/`go install` work the same way on macOS/Linux if you adapt the install path)

---

## Installation

Clone the repo and build it:

```powershell
git clone <your-repo-url>
cd task-cli
go build -o bin\task.exe .\cmd\task
```

### Option 1 — run the local binary directly

```powershell
.\bin\task.exe add Launch website
```

### Option 2 — install it globally so you can just type `task`

```powershell
go install .\cmd\task
```

This drops the binary into `%USERPROFILE%\go\bin\task.exe`. Make sure that folder is on your `PATH`:

```powershell
go env GOPATH
```

If `<that path>\bin` isn't already on your `PATH`, add it:

```powershell
setx PATH "$env:PATH;$(go env GOPATH)\bin"
```

(Close and reopen your terminal for it to take effect.) After that:

```powershell
task add Launch website
```

works from anywhere.

---

## Quick start

```powershell
task -v                            # task 0.2.0
task add Launch website            # [1] : task 'Launch website' added
task set 1                         # current: [1] : 'Launch website'
task add Write copy                # [1.1]: task 'Write copy' added to 'Launch website'
task add Design homepage           # [1.2]: task 'Design homepage' added to 'Launch website'
task main                          # current: main

task list                          # pending tasks in a table
task list --all                    # all tasks (pending + done)
task done 1.1                      # complete a subtask
task done 1                        # complete the main task (prompts if subtasks are still open)

task report week                   # what did I finish this week?
```

---

## Command reference

### Adding tasks

```
task <name>
```
Adds a task. If no main task is set as "current" ([see below](#switching-context)), this creates a new **main task**. If a main task is current, this adds a **subtask** under it instead.

```powershell
task Launch website
# [1] : task 'Launch website' added
```

### Switching context

```
task set <id>
task main
```
`set` marks a main task as the current context, so subsequent `task <name>` calls add subtasks to it. `main` clears the context back to root, so subsequent adds create new main tasks again.

```powershell
task set 1
# current: [1] : 'Launch website'

task main
# current: main
```

Only main task IDs work with `set` — passing a subtask ID or a nonexistent ID returns `No main task with this ID`.

### Renaming

```
task mod <id> <new name>
```

```powershell
task mod 1 Relaunch website
# Modified Task [1] : 'Launch website' -> 'Relaunch website'
```

### Completing tasks

```
task done <id>
```

- **Subtask**: marks it done and reports the parent's updated progress.
- **Main task with open subtasks**: asks for confirmation before proceeding; confirming marks all of its open subtasks done too.
- **Already-done task**: refuses with a notice — a task can't be "completed" twice.

```powershell
task done 1.1
# Task [1.1] : 'Write copy' marked done (1/2 subtasks complete)

task done 1
# 1 subtask(s) still open. Mark this task done anyway? (y/n): y
# Task [1] : 'Relaunch website' marked done (1 subtask(s) also marked done)
```

### Restoring tasks

```
task restore <id>
```

Reopens a completed task. Restoring a **subtask** also reopens its parent main task if the parent was done (a main task can't logically stay "done" while one of its subtasks is open again). Restoring a **main task** does *not* reopen its subtasks.

```powershell
task restore 1.2
# Task [1.2] : 'Design homepage' restored to open (parent [1] : 'Relaunch website' also reopened)
```

### Deleting tasks

```
task del <id>
task del
```

Deleting **archives** a task rather than erasing it — its history (name, timestamps, completion status) is preserved for reporting.

- **Subtask**: archived directly.
- **Main task**: archived along with all of its subtasks, but only if every subtask is already done. If any are still open, deletion is refused with a count of what's outstanding.
- **`task del` with no ID**: archives the single most recently created task overall (main or sub, whichever was added last).

```powershell
task del 2
# Cannot delete: 2 subtask(s) still open. Complete or delete them first.

task del
# Task [3] : 'Plan vacation' deleted (archived)
```

### Viewing tasks

```
task <id>
task list [--all|--done] [page]
```

`task <id>` shows a single task; if it's a main task, its subtasks are shown nested underneath, each with a last-modified timestamp and a completed date range if applicable.

`task list` shows pending tasks in a table, 5 per page. The view is context-aware — when a main task is set, it lists that task's subtasks instead. Flags:

| Flag | Effect |
|------|--------|
| *(none)* | Show pending tasks only |
| `--all` | Show all tasks (pending + done) |
| `--done` | Show completed tasks only |

```powershell
task list
# Current Pending Task List
#
#  ID  TASK              PROGRESS  STARTED
#   1  Launch website      1/2     2026-08-16
#   2  Plan vacation       -       2026-08-17
#
# Page 1 of 1 (2 task(s) total)

task list --all
# All Tasks
#
#  ID  TASK              PROGRESS  STARTED        STATUS
#   1  Launch website      2/2     2026-08-16     done (2d 1h)
#   2  Plan vacation       -       2026-08-17     pending
#
# Page 1 of 1 (2 task(s) total)

task set 1
task list
# Subtasks of [1] Launch website
#
# ID  TASK                STARTED
# 1.1  Write copy           2026-08-16
# 1.2  Design homepage      2026-08-16
#
# Page 1 of 1 (2 task(s) total)
```

### Reports

```
task report <day|week|month|quarter|half|year> [page]
```

Shows completed tasks within a rolling window (measured backward from right now — e.g. `week` means "the last 7 days," not "since Monday"), including how long each task took from creation to completion. Includes both still-active completed tasks and ones that have since been archived (marked `[deleted]`). Paginated, 10 per page.

```powershell
task report week
# Tasks completed in the last week:
#
# [1.1] Write copy
#     completed: 2026-08-16 16:10:37 -> 2026-08-16 16:11:00 (took 0m)
#
# Page 1 of 1 (1 task(s) total)
```

### Help

```
task help
task -h
task --help
```

Prints the full command reference in-terminal.

### Version

```
task -v
task --version
```

Prints the current version number.

---

## Task IDs

- Main tasks: plain integers — `1`, `2`, `3`, ...
- Subtasks: dotted — `1.1`, `1.2`, ... (the number before the dot is always the parent's main task ID)

---

## How it works internally

Data lives in a local SQLite database at `~/.task/tasks.db` (created automatically on first run). Three tables:

| Table | Purpose |
|---|---|
| `tasks` | All active (non-deleted) main tasks and subtasks |
| `archive` | Deleted tasks — completed or not — kept permanently for history and reporting |
| `state` | A single row tracking the current "context" (which main task, if any, is set via `task set`) |

Main tasks and subtasks share the `tasks` table; a subtask is distinguished by having a non-null `sub_id`. Progress on a main task is computed on the fly as `done subtasks / total subtasks` rather than stored redundantly, so it's always accurate.

Deleting a task moves it into `archive` and removes it from `tasks` in a single transaction, so a crash mid-operation can't leave the data in a half-migrated state.

---

## Testing

Go unit tests cover the store layer and formatting helpers:

```powershell
go test ./...
```

`test-flow.ps1` runs a full end-to-end regression pass — reset, build, set up sample data, exercise every command (including edge cases like already-done guards, cascading completion/restore, and blocked deletes), then tear down.

```powershell
.\test-flow.ps1
```

It prints PASS/FAIL per check and a summary line at the end, exiting non-zero if anything failed.

---

## Project layout

```
task-cli/
├── go.mod
├── test-flow.ps1
├── cmd/
│   └── task/
│       └── main.go        # thin entrypoint — delegates to internal/cli
└── internal/
    ├── cli/               # command dispatch, handlers, and output formatting
    │   ├── cli.go         # Run(), command dispatch, help text
    │   ├── add.go         # task <name>
    │   ├── context.go     # set / main
    │   ├── mod.go         # mod
    │   ├── done.go        # done (+ confirmation prompt)
    │   ├── restore.go     # restore
    │   ├── del.go         # del
    │   ├── view.go        # list / show
    │   ├── report.go      # report
    │   └── format.go      # task rendering, duration math, timestamp parsing
    └── store/             # SQLite access layer
        ├── store.go       # DB init + schema
        ├── id.go          # task-id parsing (ParsedID)
        ├── state.go       # current-context state
        ├── tasks.go       # task CRUD, progress, and listing queries
        └── archive.go     # soft-delete + reporting queries
```

---

## Known limitations

- Windows-focused for now — build/install steps assume PowerShell; the Go code itself is cross-platform, but paths and `PATH` setup would need adapting for macOS/Linux.
- Report windows are fixed calendar-agnostic rolling periods (last N days), not calendar-aligned (e.g. "this calendar month").
- No concurrent-access protection beyond what SQLite provides by default — this is meant for single-user, single-machine use.