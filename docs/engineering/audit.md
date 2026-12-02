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
| P1-08 | verified | Composer send/stream/stop/queue/steer/attachment behavior needs end-to-end verification under success, busy, stop and failure. | Isolated instance task #4: send → 202 accepted → SSE stream → Read tool → correct reply persisted → status settled to running:false. Live delta preview is implemented and unit-tested but its in-browser rendering pass is still queued behind the final build. |
| P1-09 | partially verified | Plan approval, tool approval, model switching and settings persistence need end-to-end verification. | Model selection at creation verified end-to-end (task #4). In-session model switching is wired to the real chain API and blocked while running, but its GUI pass is queued behind the final build; plan/tool approval flows remain pending. |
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
- 2026-12-02 (core session batch): Isolated instance (fresh `miox_core_verify` PG database + `.localrun/core-data`) cloned only model profiles. First task proved model-at-creation works: POST /tasks with `llm_profile_id`+`llm_profile_ids` made mainagent/planner/worker all resolve `source:"task_chain"` to the selected profile (GET /tasks/1/llm/resolution). Task #4 end-to-end on the local keyless gateway (`http://127.0.0.1:3425/v1`, OpenAI Chat Completions, `auto/glm-5.3-flash`): user message → mainagent `Read` tool_use/tool_result (correct content `miox-core-verification-file-content`) → correct Chinese reply persisted as `result`; worker later recorded the fact via `record_fact`; `chat/status` settled to `running:false`. Backend additions: transient delta broadcast (agent/capture_delta.go, server/capture_delta.go, `event: delta` on the activity SSE behind `&delta=1`, dropped for old clients), `createTaskReq.LLMProfileID` binding, `testLLM` now fills provider/model/base_url/streaming/thinking from the stored profile (previously a profile-only probe fell to the anthropic default and lied about the real configuration). Frontend: launch page binds the model selection inside the create request; composer model switching writes the real chain (chain-preserving, blocked while a turn runs); run status now derives from the latest durable mainagent result (new user rows outrank old results); reasoning and tool output collapse into one work group (ToolStep/WorkGroupView), bounded thinking previews, long replies gain a 读取完整回复 fetch; duplicate failure `result`+`text` rows collapse to a single main-agent error block (background-role failures stay in the trajectory view); live-preview dedup unit-tested. New tests: agent capture-delta lifecycle, frontend run-progress/work-groups/live-preview/activity-blocks error-dedup/chat-run terminal rules — 26 frontend checks + focused Go tests green. Settings dialog: pinned the wide-dialog width with an attribute selector (the vendored Modal's `min(380px,100%)` won the same-specificity CSS Modules race), moved `container-type` to the dialog root, and added a 680px container query that turns the nav rail into a horizontal strip; ModelsAddProvider gained a real 测试连接 button. Known follow-ups: task #1 (stale pre-fix task bound to an exhausted external profile) still retried after restart — expected since the engine resumes persisted tasks; browser GUI pass for the rebuilt export (settings layout, work-group collapse, stop settlement) is queued behind the final static build.
