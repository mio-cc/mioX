# Change and Regression Checklist

Use the row for every area touched by a change. Add rows when shared contracts are extended.

| Change | Must inspect / synchronize | Minimum verification |
|---|---|---|
| Task creation or launch draft | Shell creation owner, NewTaskPage/NewTaskDialog, `task-actions`, `lib/api`, createTask handler, persistence DTO | Frontend typecheck; backend creation tests; create from every live entry and reload |
| Work directory or file paths | `workspace-contract.md`, `task_llm`, MainAgent/Planner/Worker/ChatAgent, workspace resolver, attachment/reference adapters | Go path/role tests; Unicode/space paths; traversal; real relative write; internal artifacts unaffected |
| Workspace file APIs | Every workspace handler, `lib/api` signatures/types, workspace-manager, file page, file mentions, right-panel files | Go handler tests; list/read/write/mkdir/upload/download/delete in browser; old global-root callers |
| Task DTO/status | `server/dto.go`, `lib/types.ts`, tasks/tasks-map/task-actions and task views | Typecheck, Go tests, sidebar/detail/archive rendering |
| Conversation send/stream/stop | Composer, chat-send/chat-run/activity adapters, task chat handler, SSE consumers | Send/stream/stop/queue/failure/reload in real browser; duplicate message check |
| Plan or team mode | Composer controls, task-mode/plan-review adapters, task agent bundle rebuild, tools and approval cards | Mode persists; tool set changes; submit/approve/decline; subsequent turn uses new mode |
| Permissions/interception | Permission labels, intercept context, guard, approval UI/history | Each preset's actual enforcement and approval decision; no UI-only permission |
| Page/navigation | `v2/data/pages.ts`, Shell selection/deep links, command palette, narrow drawer | Direct URL, refresh, back/forward, active state and mobile drawer |
| Column/layout | `v2/layout/columns.ts`, Shell CSS and panel overlays | Boundary unit tests; 1440/1280/1024/768/390; long content and both themes |
| Shared primitive/token | All imports, portal/modal owners, dark theme, focus styles | Gallery + every affected surface; keyboard and responsive screenshots |
| Settings | Settings registry/navigation, specific adapter/API, secret masking, dependent agent/provider caches | Save/reload, invalid input, failure recovery, no secret output, actual runtime effect |
| Agent role/prompt/tools | Prompt catalog, tool catalog, role constructors, runinfo/workdir, approval and transcript | Go role/tool tests; real tool call; no duplicate/missing tools |
| SDK (`third_party/norma`) | Local patch rationale, SDK tests, all agent roles and streaming providers | SDK + agent tests, Go build, streaming/non-streaming and tool-call smoke |
| Backend route or JSON field | Handler registration/auth, API client/types, all data consumers, old client compatibility | Go API tests, typecheck, static export and browser request inspection |
| Database model/migration | Store methods, schema/migration, DTO/API, archive/restore if applicable | Fresh and existing DB, persistence after restart, relevant archive tests |

## Commit gate

1. `git diff --check` and review only intended files.
2. `go test ./agent ./server ./intercept ./guard` for backend/shared changes.
3. `go build ./cmd/artex` for backend or embedding changes.
4. `cd web && npx tsc --noEmit` for any frontend change.
5. `cd web && npx biome check <changed paths>`; do not auto-format unrelated files.
6. `cd web && npm run build:static` before shared frontend/release changes.
7. Real-browser evidence for workflow and visual changes.
8. Update `audit.md` with exactly what passed. Record failures/skips explicitly.

Do not commit generated `web/out`, binaries, local logs/data, reference trees or credentials.
