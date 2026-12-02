# Project Map

Last reviewed: 2026-12-02. Paths are the stable index; consult source for current function names and line numbers.

## Runtime topology

```text
Browser /v2/shell
  └─ Next.js app + React views
      └─ web/src/v2/data adapters (state + domain rules)
          └─ web/src/lib/api.ts + types.ts (HTTP/SSE contract)
              └─ Go server: REST, SSE, task/chat lifecycle
                  ├─ agent: MainAgent / Planner / Worker / ChatAgent
                  │   └─ third_party/norma: session loop + built-in tools
                  ├─ intercept + guard: permission and approval pipeline
                  ├─ db: PostgreSQL persistence
                  └─ data/: internal artifacts, default workspaces, transcripts
```

Production embeds the static Next.js export into the Go binary. Development runs Next.js separately and proxies `/api` to the Go backend. Changes must work in both modes.

## Repository tree

| Path | Responsibility | Change cautions |
|---|---|---|
| `cmd/artex/` | Process entrypoint and CLI | Startup/config compatibility |
| `server/` | HTTP routes, task engine, chat, automations, REST/SSE | DTOs and lifecycle are shared with many clients |
| `server/server.go` | Route registration, task creation and task-chat orchestration | Large file; extract cohesive logic instead of adding unrelated responsibilities |
| `server/task_llm.go` | Per-task agent construction | WorkDir, plan/team mode and provider bindings must stay aligned |
| `server/conversations.go` | Independent Agent conversations | Not the same execution path as task MainAgent chat |
| `server/workspace.go` | Root-confined file APIs | Every operation must use the same root resolver |
| `server/fs_browse.go` | Server-side directory picker listing | Directory names only; no arbitrary file reads |
| `agent/` | Agent roles, prompts, tools and run lifecycle | Distinguish selected workdir from internal artifact dir |
| `agent/mainagent.go` | Interactive task conversation | User steering and task workdir |
| `agent/planner.go`, `worker.go` | Background planning and execution | Must agree with MainAgent on relative paths |
| `agent/chat.go` | Independent chat sessions | Uses `<data>/sessions/<session>` by design |
| `db/` | SQL persistence and domain records | Migrations and backward compatibility |
| `intercept/`, `guard/` | Tool interception, permission presets, approvals | A UI permission label must match actual enforcement |
| `third_party/norma/` | Vendored agent SDK fork | Local patches must be documented and tested; do not overwrite blindly |
| `web/src/app/v2/` | Next.js routes | Product shell is `/v2/shell`; other routes include component probes |
| `web/src/components/v2/shell/` | Application frame and command palette | Owns cross-page navigation, not feature implementation |
| `web/src/components/v2/sidebar/` | Session lists, creation and directory picking | All creation entries share one flow |
| `web/src/components/v2/composer/` | Draft editor, attachments, queue, plan and model controls | Launch and in-session composer must share semantics |
| `web/src/components/v2/conversation/` | Resident conversation skeleton and lanes | Keep transport/domain mapping in data adapters |
| `web/src/components/v2/thread/` | Message and tool rendering | Match DSH interaction language; retain mioX agent extensions |
| `web/src/components/v2/right-panel/` | Task inspector: files, evidence and approvals | Must use active task context |
| `web/src/components/v2/workspace/` | File manager | Root selection and path safety are contractual |
| `web/src/components/v2/settings/` | Product settings and reusable feedback controls | No placeholder pages or success-only controls |
| `web/src/components/v2/task-views/` | Security/business extensions within a task | Do not impose this vocabulary on general Harness UI |
| `web/src/v2/data/` | Frontend domain/application layer | Shared state and rules live here, not in views |
| `web/src/v2/data/pages.ts` | Main-page registry and deep links | Add a page here rather than adding ad-hoc Shell branches |
| `web/src/v2/layout/` | Viewport/column geometry | Port DSH behavior and unit-test boundary widths |
| `web/src/v2/slots/` | Typed extension registry | Prefer slots for feature contributions over Shell conditionals |
| `web/src/lib/api.ts`, `types.ts` | Shared transport and DTO types | Field additions must mirror backend JSON exactly |
| `web/src/vendor/dsh/` | Vendored DSH primitives, tokens and utilities | Reuse before creating primitives; preserve upstream semantics |
| `web/src/styles/miox-theme.css` | Small mioX token overrides | No page-specific restyling here |
| `skills/` | Runtime skill examples | Do not confuse with frontend plugin registry |
| `docs/engineering/` | Versioned architecture, contracts and audit | Update with actual changes, not aspirations |

## Route groups

- **Core Harness:** Shell, session list, launch page, task conversation, Composer, workspace files, approvals, automations, memories.
- **Configuration:** Models/providers, runtime, interception, notification, Agent presets, tools, MCP and skills.
- **Security domain:** Findings, assets, traffic, synchronization, coverage and exploration graphs.
- **Diagnostics:** Logs, LLM records and command history.
- **Development probes:** `/v2/gallery`, `/v2/sidebar`, `/v2/composer`, `/v2/thread`, `/v2/mapper`, etc. They must not masquerade as the product home page.

## Ownership rules

- `Shell` owns selection/navigation and passes explicit context to features.
- A feature owns its UI state; a data adapter owns server snapshots, request lifecycle and shared domain rules.
- The backend is authoritative for existence, permissions, task state and effective directories.
- User-selected directories are inputs to task execution; internal data remains under the server data directory.
- Optional business features register through page/slot registries rather than becoming new Shell special cases.
