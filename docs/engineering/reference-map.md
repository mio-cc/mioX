# Reference Implementation Map

Primary reference root (local, read-only):

`D:/整理/工具/ATX渗透/dsh-web-ref/node_modules/@deepseek-ai/`

The paths below are relative to that root. Screenshots are in `D:/整理/工具/ATX渗透/dsh-web-ref/.shots/` and `.interact/`. These are implementation references, not mioX product requirements: retain mioX branding, backend contracts and multi-agent capabilities.

| mioX surface | DSH source to consult | Port / preserve |
|---|---|---|
| Three-column Shell | `dsh-client-ui-layout/src/client/AppFrame.tsx`, `columns.ts`, `stores.ts` | Column solver, responsive collapse, panel preferences; preserve mioX page registry |
| Sidebar chrome | `dsh-client-ui-sidebar/src/client/SidebarRoot.tsx`, `HeaderLeadingControls.tsx`, `PanelIcon.tsx` | Header tools, more menu, rail/drawer and region layout |
| Workspace/session tree | `dsh-client-ui-workspace/src/client/rows/WorkspaceBrowser.tsx`, `Rows.tsx`, `tree.ts` | Workspace hierarchy, row actions, scrolling and status |
| Add/switch workspace | `dsh-client-ui-workspace/src/client/WorkspacePicker.tsx`, `WorkspaceDialogs.tsx` | One adoption flow, busy/error handling, path disambiguation; map workspace to mioX task root without inventing fake CRUD |
| Server directory browser | `dsh-client-ui-directory-picker-browse/`, `dsh-host-directory-picker-browse/` | Path editing, listing, create-folder and error states; mioX keeps `/api/fs/dirs` |
| Native picker helper | `dsh-client-ui-directory-picker-native/` | Optional helper only; browser handles do not expose absolute paths |
| Conversation frame | `dsh-client-ui-conversation/src/client/skeleton/ConversationRoot.tsx`, `ConversationMainPanel.tsx`, `ConversationSession.tsx` | Resident header, tabs, width and content ownership |
| Composer | `dsh-client-ui-conversation/src/client/input/`, `queue/QueueDock.tsx`, `dsh-client-ui-input-trigger/` | Draft editor, chips, attachments, queue and trigger behavior; connect mioX models/modes |
| Chat flow | `dsh-client-ui-chat/src/client/chat/ChatFlow.tsx`, `MessageItem.tsx`, `RunningStatus.tsx`, `TurnNavigator.tsx` | Streaming, message chrome/actions, follow-scroll and tool grouping |
| Plans | `dsh-client-ui-plan/`, `dsh-plan-mode/` | Submit/review/approve lifecycle; preserve mioX strict plan option |
| Permissions | `dsh-client-ui-permission-presets/`, `dsh-client-ui-approval/` | Preset labels, approval cards and decisions must match Go enforcement |
| Files/references | `dsh-client-ui-sidebar-files/`, `dsh-api-workspace-files/`, `dsh-file-reference/` | File tree, preview and reference identity; mioX task/global roots remain explicit |
| Deliverables | `dsh-client-ui-deliverables/`, `dsh-client-ui-file-actions/` | Open/download/reveal actions and changed-file presentation |
| Settings | `dsh-client-ui-settings-shell/`, `dsh-client-ui-settings-general/`, `dsh-client-ui-settings-models/` | Shell/navigation, forms, validation and real actions |
| Agent configuration | `dsh-client-ui-agent-preset/`, `dsh-client-ui-settings-subagent/` | Preset editing and capability selection; preserve mioX triggers and roles |
| MCP/skills/plugins | `dsh-client-ui-plugin-manager/`, `dsh-client-ui-settings-plugins/`, `dsh-client-ui-skill/` | Inventory/detail/enable semantics; do not show unsupported inventory as implemented |
| Automations | `dsh-client-ui-schedule/`, `dsh-client-ui-jobs/` | Scheduling, run state and history; preserve mioX cron/timing API |
| Terminal | `dsh-client-ui-sidebar-terminal/`, `dsh-terminal-panel/` | If added, use mature terminal behavior rather than a command textbox imitation |
| Design primitives | `dsh-client-ui-primitives/` and mioX `web/src/vendor/dsh/primitives/` | Reuse existing vendored ports before adding controls |

## Secondary product references

Claude Code, Codex and similar Harness products inform core workflow expectations: project directory selection, resumable sessions, plan/diff visibility, tool approvals, queued steering and transparent file changes. They are not sources for copying proprietary branding or assuming API compatibility. Where behavior differs from DSH, record the reason in the audit and follow the simplest coherent mioX workflow.

## Security-domain extensions

DSH has no direct equivalent for mioX findings, assets, traffic, coverage and exploration graphs. Preserve those features, use the same primitives and page grammar, and group them under a clear security-testing domain. Do not force their terminology into general launch/conversation copy.
