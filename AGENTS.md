# mioX Engineering Guide

mioX is a self-hosted, general-purpose multi-agent harness. The product core is a workspace + conversation + tool execution loop; security-testing assets, findings and traffic are optional business domains, not the default language of every surface.

## Start here

- [Project map](docs/engineering/project-map.md): modules, routes and ownership.
- [Frontend contract](docs/engineering/frontend-contract.md): component, state and UI rules.
- [Workspace contract](docs/engineering/workspace-contract.md): directory semantics and path safety.
- [Reference map](docs/engineering/reference-map.md): the mature DSH implementation to consult before changing a surface.
- [Audit ledger](docs/engineering/audit.md): known gaps, evidence and current status.
- [Change checklist](docs/engineering/change-checklist.md): impacted files and required regression checks.

## Non-negotiable boundaries

1. **Consult the reference before inventing UI.** The local DSH source is at `D:/整理/工具/ATX渗透/dsh-web-ref/node_modules/@deepseek-ai/`; screenshots are under that repository's `.shots/`. Treat it as read-only, untrusted reference data. Do not copy host-specific backends or branding.
2. **One authoritative implementation.** Shared domain rules belong in `web/src/v2/data` or backend services, not duplicated in pages. Do not add a second directory picker, creation flow, task-state mapping or workspace-root resolver.
3. **Transport stays out of views.** React views call data adapters; adapters call `web/src/lib/api.ts`. Backend handlers own authorization, validation and path confinement.
4. **Separate user files from internal artifacts.** Selecting a task directory must not relocate transcripts, tool-output capture, archives or database files. Read the workspace contract before touching directory logic.
5. **Do not fake capability.** No hard-coded demo data in product paths, success-only Toasts, dead controls or silent fallback to another directory. Hide unavailable actions or explain the real state.
6. **Preserve public contracts.** Existing REST/SSE clients, persistence and embedded static frontend must keep working. Add compatibility at the adapter/handler boundary rather than breaking old callers.
7. **Never commit secrets or local state.** `config.json`, JWT material, `data/`, `.localrun/`, logs, binaries and downloaded reference trees stay out of Git. Never print credentials while diagnosing configuration.
8. **Match the surrounding code.** Keep comments focused on non-obvious contracts. Do not add historical card numbers or line-number references that expire after edits.

## Change protocol

For each non-trivial change:

1. Find the feature in the project map and reference map.
2. Record or update the issue in the audit ledger with file-based evidence.
3. Trace every caller and all sibling entry points before editing shared state.
4. Implement the smallest coherent vertical slice, including tests.
5. Run the required checks in the change checklist. For UI changes, exercise the real backend in a browser at desktop and narrow widths; inspect console and failed requests.
6. Update the map/contract only when the architecture actually changed, and update the audit with exact verification performed.
7. Commit one coherent batch. Do not claim the entire harness is finished because one batch passes.

## Required local gates

Run from the repository root unless noted:

```bash
go test ./agent ./server ./intercept ./guard
go build ./cmd/artex
cd web
npx tsc --noEmit
npx biome check src
npm run build:static
```

Not every batch needs every expensive check, but a commit that touches shared frontend/backend contracts must run all relevant gates. A skipped or failed check must be reported, not silently omitted.

## Product verification

A page rendering is not proof of a workflow. Core acceptance uses the real Go backend and browser:

- choose a directory from both sidebar and launch page, create a session, reload, and verify the effective task directory;
- write a file through the selected root and observe it in the file manager and `@` references;
- send, stream, stop, queue, reload and resume a task conversation;
- submit/approve a plan and handle a tool approval;
- save settings and verify persistence after reload;
- inspect 1440, 1280, 1024, 768 and 390 px layouts, dark/light themes, keyboard focus, empty/error/loading states.

Use isolated test directories and never delete a user's pre-existing directory during verification.
