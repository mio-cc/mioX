# Workspace and Directory Contract

## Directory kinds

| Kind | Effective location | Purpose |
|---|---|---|
| Selected task workspace | `Task.work_dir` when set, otherwise `<data>/tasks/<task-id>` | User-facing project files and the working directory for task MainAgent, Planner and Worker tools |
| Task internal artifacts | `<data>/tasks/<task-id>` and subdirectories | Tool output capture, engine/run metadata and other platform-owned files |
| Independent Agent chat workspace | `<data>/sessions/<conversation-session>` | Files for standalone conversations created by `ChatAgent` |
| Global artifact workspace | `<data>` | Explicit administrative access to internal artifacts; not a silent substitute for a selected task workspace |

A user directory is adopted, not moved or owned by mioX. Task deletion/archive must not recursively remove it. Internal artifacts never follow the selected external directory.

## Backend authority

`POST /api/tasks` validates a non-empty `work_dir` as an existing absolute directory and persists it. An invalid directory returns an error; it must not silently fall back.

Task agent construction in `server/task_llm.go` passes `Task.work_dir` to MainAgent, Planner and Worker. All three roles must pass the same effective directory to the SDK `WorkingDir`; putting a path only in a system prompt or review context is insufficient. Relative file and shell calls by different roles must resolve identically.

`agent.ChatAgent` is a separate path and intentionally uses its own per-conversation directory. Do not “fix” standalone chat by assigning it an unrelated task's directory.

## File API scope

Workspace file APIs accept a root selector (task or global) plus a **root-relative** path. They do not accept arbitrary absolute paths for read/write/delete. The root selector is resolved server-side from the persisted task record; the client cannot supply a replacement absolute root.

All operations—list, read, write, mkdir, delete, upload and download—use one root/path resolver. The resolver must:

- normalize the selected root once;
- reject absolute user paths, drive-qualified paths and traversal outside the root;
- protect the root itself from write/delete operations;
- preserve Unicode, spaces and Windows paths;
- define symlink/reparse-point behavior before exposing external roots, so a link cannot escape confinement;
- return an explicit error for a missing/inaccessible root.

Read/write size limits and authentication remain enforced. The file manager refuses mutation of `.git`, `.svn`, `.hg`, `node_modules`, `.env` (except the `.env.example` template), and JWT key material; these paths remain visible for inspection where appropriate but are not ordinary recursive-edit/delete targets. File manager and Composer references use the same effective root and relative paths.

Windows interactive tools support line-oriented processes through a pipe-backed stream with the same read/write/close lifecycle as the Unix PTY session. Full-screen console/terminal emulation still requires a future ConPTY implementation and is not claimed as supported.

## Attachments and `@` references

Attachment storage may remain internal, but the absolute paths supplied to an agent must be the paths where the files were actually stored. `@file` references identify files under the selected workspace root, not always `<data>`. A reference must carry enough structured information for the backend to resolve it; do not rely on a display label alone.

## Creation and presentation

Every new-session entry passes the same directory selection into task creation. The launch page shows the actual selected path (or an explicit default-workspace label), and task details expose the persisted `work_dir` when present.

The file manager provides an explicit root choice such as “current task” or “global artifacts”. It never silently displays global artifacts while the user believes they are browsing a selected task directory.

## Required tests

- creation and persistence of default and custom directories;
- MainAgent, Planner and Worker receive the same SDK working directory;
- relative read/write lands in the selected root while internal output remains under data;
- roots containing Chinese, spaces and Windows drive letters;
- `..`, absolute, cross-drive and root-delete rejection;
- all file operations agree on the selected root;
- standalone chat remains isolated;
- deleting/archiving a task does not delete the adopted external directory.
