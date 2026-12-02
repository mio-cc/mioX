# Product and Engineering Audit

Status values: **confirmed** (code evidence), **fixing**, **verified** (exact check recorded), **deferred**. A confirmed issue is not necessarily browser-reproduced yet; that distinction remains in evidence.

## P0 — broken core workflows

| ID | Status | Finding and evidence | Acceptance |
|---|---|---|---|
| P0-01 | verified | Sidebar directory selection was dropped. Shell now passes an explicit draft into the launch page. | Browser: selected `D:\整理\工具\ATX渗透\ARTEX`, created task #1217 and saw the same path in task details. |
| P0-02 | verified | MainAgent passed its internal dir to the SDK despite computing `agentDir`. | Real mock-provider tool test: relative `Read` returns the selected directory's file. |
| P0-03 | verified | Frontend `Task` lacked `work_dir`. | DTO/type alignment, task detail display and real PostgreSQL HTTP persistence test pass. |
| P0-04 | verified | Workspace file APIs only accepted the global data root. | `task_id` root selection, shared resolver, browser listing and real HTTP write/read/delete tests pass. Query separator regression covered. |
| P0-05 | verified | Multiple creation flows used different directory pickers. | Live creation forms use `NativeDirPicker`; Shell owns a typed `NewSessionDraft`. Legacy picker source remains for removal in a later cleanup. |

## P1 — product completeness and correctness

| ID | Status | Finding and evidence | Acceptance |
|---|---|---|---|
| P1-01 | confirmed | `WorkspaceFlow.tsx` contains hard-coded `D:\demo` / `D:\projects\miox-lab` and simulated delay; used by the sidebar probe. | Remove demo behavior from shipped code or isolate it in explicit development fixtures. |
| P1-02 | fixing | Fake “open config” and language/font-size controls were removed. Settings still has a plugin page that is not wired and presentation controls to reconcile. | Real action or removal; no placeholder product pages. |
| P1-03 | verified | Core launch/Composer/plan copy now describes general goals, analysis and execution. | Security wording remains confined to domain pages/templates. |
| P1-04 | verified | `/v2` redirects to `/v2/shell`; component probes retain explicit routes. | Static export succeeded with the redirect route. |
| P1-11 | fixing | Windows `shell_open` was always unavailable; pipe-backed interactive process streams are implemented, full ConPTY is not claimed. | Windows line-oriented interactive stdin/stdout/close test passes; document full-screen limitation. |
| P1-12 | fixing | Stop used to pause the entire task and could leave running chrome stale. | Composer now calls `chatRun.stop()` only; task pause remains a separate control. Browser rerun pending. |
| P1-13 | fixing | File manager offered recursive deletion of `.git` and writes to environment/key files. | Backend rejects protected mutations; UI disables protected delete/edit. Tests added. |
| P1-05 | confirmed | Settings plugin inventory is explicitly not wired; other unsupported controls need a full control audit. | Hide/disable with accurate explanation or implement real backend support; no dead controls. |
| P1-06 | confirmed | No routine CI workflow; only release build exists. Frontend has very few committed interaction tests. | Push/PR checks for type/lint/build/Go tests plus core browser regressions. |
| P1-07 | confirmed | Shell combines navigation, task mutations, creation, settings, layout and global shortcuts in one large owner. | Cohesive extracted modules with explicit state ownership and unchanged deep links. |
| P1-08 | pending audit | Composer send/queue/steer/attachment behavior needs end-to-end verification under success, busy, stop and failure. | Real backend browser tests for each transition and refresh recovery. |
| P1-09 | pending audit | Plan approval, tool approval, model switching and settings persistence need end-to-end verification. | Each workflow tested against authoritative backend state. |
| P1-10 | pending audit | Independent Agent chat and task chat are separate backend models but similarly presented; workspace semantics may confuse users. | Labels, navigation and directory behavior make the distinction understandable. |

## P2 — consistency, layout and UX

| ID | Status | Finding and evidence | Acceptance |
|---|---|---|---|
| P2-01 | confirmed | `web/src/v2/layout/columns.ts` narrows right column toward zero while DSH `columns.ts` removes the right track when less than `RIGHTBAR_MIN` is available. | Port reference solver and unit-test boundary widths. |
| P2-02 | confirmed | Styles and feedback controls are spread across page modules; some cross-import settings CSS. | Shared primitives/tokens and no unrelated feature CSS imports. |
| P2-03 | pending audit | All pages need loading/empty/error/long-content and disabled/busy/retry review. | Control inventory with results and fixes. |
| P2-04 | pending audit | Keyboard/focus/Esc/menu/dialog behavior and accessible names need browser audit. | Core flows fully keyboard-operable, visible focus and sensible modal focus. |
| P2-05 | pending audit | 1440/1280/1024/768/390, dark/light, long CJK/path content and overlay stacking need visual verification. | Reference-aligned screenshots without overflow or unreachable controls. |
| P2-06 | confirmed | Security/business pages and diagnostics dominate main-page registry grouping, weakening the general Harness information architecture. | Core, security, configuration and diagnostics have clear stable grouping. |

## P3 — mainstream Harness enhancements (not yet scheduled as complete)

- Resumable/forkable sessions and clearer session history navigation.
- First-class changed-file/diff review and deliverables.
- Mature terminal/tool output experience if product scope requires it.
- Better task/workspace switching, unread/activity semantics backed by real fields.
- Full keyboard command coverage and accessible customization.

## Verification log

- 2026-12-02: local PostgreSQL and Go backend started; `GET /api/fs/dirs` returned drive roots and listed Unicode project directories correctly. `GET /api/workspace/list?path=<absolute>` returned “路径不存在”, confirming the global-root-only behavior. No end-to-end agent/file write test has been performed yet.
- 2026-12-02: static source audit established P0-01 through P0-05 and the reference/source locations. No source fixes have been claimed.
- 2026-12-02: Browser on production static export: sidebar directory selection reached the launch page, task #1217 persisted `D:\整理\工具\ATX渗透\ARTEX`, details showed the path, and workspace file page listed that exact root. First frontend write attempt exposed a missing `?` before `task_id`; fixed and covered by `workspace-query.test.mjs`. Backend write APIs were not restarted for a second GUI write test after that fix; real HTTP write/read/delete regression passes.
- 2026-12-02: Frontend `npm test` 10/10, strict TypeScript and production static export pass. New workspace/layout Biome checks have only three pre-existing defensive-nullish warnings in `workspace-manager.ts`.
- 2026-12-02: MainAgent real tool-call regression, workspace resolver/HTTP/skill/Python tests, Go build, SDK `go test ./tool`, and SDK Linux compile pass.
- 2026-12-02: Full `go test ./agent ./server ./intercept ./guard -p=1` was also run in a temporary isolated PostgreSQL database (dropped afterward). It still fails in `TestGraphOverviewExpandsAssociatedCompanyScope`, `TestCaptureApprovalLifecycle` and `TestWorkerReviewContextAcrossToolCalls`; these are recorded as existing Agent/DB lifecycle/config failures, not hidden by the focused passing tests. `intercept` and `guard` passed in the earlier run. CI currently runs Agent/intercept/guard plus focused server tests, not a claimed full-server green gate.
- 2026-12-02: The local development backend was stopped after restart resumed historic tasks. PostgreSQL remains running. Final GUI verification of write/edit, narrow viewports and stop-state settlement remains pending; do not claim the full-site visual/control audit is complete.
