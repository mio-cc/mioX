"use client";

/**
 * Sidebar probe for DSH-style workspace rename/delete dialogs.
 * Directory adoption uses the product's real NativeDirPicker; mioX tasks own
 * workspaces, so this component never pretends to persist a separate workspace.
 */
import * as React from "react";

import { Button } from "@/vendor/dsh/primitives/Button";
import { Modal } from "@/vendor/dsh/primitives/Modal";

import { NativeDirPicker } from "./NativeDirPicker";

type Flow = { kind: "add" } | { kind: "rename"; id: string } | { kind: "delete"; id: string } | null;

export function WorkspaceFlow({
  open,
  onClose,
  workspaces,
  onCreate,
  onRename,
  onDelete,
}: {
  open: Flow;
  onClose: () => void;
  workspaces: { id: string; title: string }[];
  onCreate: (path: string) => void;
  onRename: (id: string, title: string) => void;
  onDelete: (id: string) => void;
}): React.ReactNode {
  const [draft, setDraft] = React.useState("");
  const target =
    open !== null && open.kind !== "add" ? (workspaces.find((workspace) => workspace.id === open.id) ?? null) : null;

  React.useEffect(() => {
    if (open?.kind === "rename") setDraft(workspaces.find((workspace) => workspace.id === open.id)?.title ?? "");
  }, [open, workspaces]);

  const trimmed = draft.trim();
  const duplicate =
    target !== null && workspaces.some((workspace) => workspace.id !== target.id && workspace.title === trimmed);
  const blocked = trimmed === "" || target === null || trimmed === target.title || duplicate;

  return (
    <>
      <NativeDirPicker open={open?.kind === "add"} initial="" onClose={onClose} onPick={onCreate} />
      <Modal
        open={open?.kind === "rename"}
        onClose={onClose}
        closeLabel="关闭"
        title="重命名工作区"
        footer={
          <>
            <Button variant="outline" onClick={onClose}>
              取消
            </Button>
            <Button
              variant="primary"
              disabled={blocked}
              onClick={() => {
                if (!blocked && target !== null) {
                  onRename(target.id, trimmed);
                  onClose();
                }
              }}
            >
              重命名
            </Button>
          </>
        }
      >
        <label>
          工作区名称
          <input value={draft} aria-label="工作区名称" autoFocus onChange={(event) => setDraft(event.target.value)} />
        </label>
        {duplicate ? <p role="alert">已存在同名工作区「{trimmed}」。</p> : null}
      </Modal>
      <Modal
        open={open?.kind === "delete"}
        onClose={onClose}
        closeLabel="关闭"
        title="删除工作区"
        description={target === null ? "" : `确认删除「${target.title}」？这里只演示对话框，不会删除目录或任务。`}
        footer={
          <>
            <Button variant="outline" onClick={onClose}>
              取消
            </Button>
            <Button
              variant="outline"
              disabled={target === null}
              onClick={() => {
                if (target !== null) onDelete(target.id);
                onClose();
              }}
            >
              移除演示项
            </Button>
          </>
        }
      >
        <span />
      </Modal>
    </>
  );
}
