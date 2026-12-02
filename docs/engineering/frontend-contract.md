# Frontend Contract

## Layering

```text
app route → feature view → data adapter → lib/api → backend
                 ↓
        vendored primitives + tokens
```

- Routes compose features and own URL parameters only.
- Views render explicit state and dispatch user intent. They do not construct backend paths or redefine task state rules.
- Data adapters own requests, cancellation/stale-response protection, shared transformations and domain rules.
- `lib/api.ts` owns HTTP details and JSON field mapping. `lib/types.ts` mirrors backend DTOs, including optional fields.
- Shared user-facing state has one owner. Do not write a selection in a parent and rebuild a different default in a child.

## Reference-first implementation

Before changing a surface, open the corresponding source in [reference-map.md](reference-map.md). Reuse, in order:

1. a primitive already in `web/src/vendor/dsh/primitives`;
2. the interaction and composition of the DSH feature source, adapted to mioX data contracts;
3. the existing mioX feature pattern when DSH has no equivalent;
4. a new primitive only after documenting why the above cannot represent the behavior.

Do not copy a screenshot without reading behavior. Keyboard, focus, busy, error, empty and responsive states are part of the reference.

## State and creation flows

- Parent-owned context such as task id, workspace directory, category and active page is passed explicitly.
- A creation draft is one typed object. Every entry point initializes it the same way; a boolean such as `rawDirReference` must not silently decide whether a visible path is submitted.
- Mutations prevent duplicate submission, surface failure, and reconcile with the authoritative server response.
- Closing a flow cancels stale UI work where practical. Late responses must not overwrite a newer selection.
- Local storage is for presentation preferences only (for example theme, collapsed groups, local ordering), never the authoritative task/workspace model.

## Registry and composition

- Whole-page surfaces are declared in `v2/data/pages.ts` with id, label, icon, order, group and component.
- Feature contributions in shared chrome use typed slots in `v2/slots` when practical.
- Avoid importing a large feature into an unrelated feature merely to reuse one control. Extract the control or shared adapter instead.
- Development probes remain outside product navigation.

## UI and layout

- Use DSH tokens for color, typography, spacing, radius, elevation and motion. Hard-coded values are acceptable only for geometry that has no token and matches the reference.
- Use the shared `Button`, `Menu`, `Modal`, `Input`, `Tooltip`, `Toast`, tabs and state components before adding local versions.
- Three-column geometry belongs in `v2/layout/columns.ts`. Do not create independent media-query width ladders.
- Preserve a readable center column. When space is insufficient, side panels yield according to the DSH solver.
- Long paths, IDs, CJK text and unbroken user content must truncate/wrap intentionally without pushing actions off-screen.

## Control checklist

Every interactive control must have:

- a real action and an accessible name;
- correct enabled/disabled state and a discoverable reason when disabled;
- busy protection for asynchronous actions;
- visible failure feedback and a recovery path;
- keyboard operation and visible focus;
- no success Toast before success is known.

Destructive actions require an accurate consequence description and confirmation. Deleting a directory means its subtree; deleting a task must not imply deletion of an external user-selected directory unless the backend actually does so.

## Universal states

Features that load remote data handle `loading`, `ready`, `empty` and `offline/error`. Empty is not an error; disconnected is not an empty table. Avoid indefinite spinners and silently swallowed request failures.

## Copy and domain language

Core Harness surfaces use general terms: workspace, session, goal, plan, task, file, tool and approval. Security terms such as attack surface, reconnaissance, vulnerability and test scope belong in security-domain pages/templates.

## Verification

- Shared pure logic gets unit tests.
- Creation, conversation, file and settings workflows get real-browser regression tests.
- Visual changes are checked at 1440×900, 1280×800, 1024×768, 768 and 390 px in both themes where applicable.
- Check keyboard/focus, console errors and failed network requests, not just screenshots.
