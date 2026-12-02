"use client";

import type { ReactNode } from "react";

import type { Block } from "@/v2/data/activity-blocks";
import { buildHunk, parseReadLines, parseSearchGroups } from "@/v2/data/block-cards";
import { DiffBlock } from "@/vendor/dsh/primitives/DiffBlock";
import { DisclosureRow } from "@/vendor/dsh/primitives/DisclosureRow";
import { IconWrapLinesOutlineRegular } from "@/vendor/dsh/primitives/icons/index";
import { MarkdownText } from "@/vendor/dsh/primitives/markdown/MarkdownText";
import { ReadBlock } from "@/vendor/dsh/primitives/ReadBlock";
import { SearchBlock } from "@/vendor/dsh/primitives/SearchBlock";
import { TerminalBlock } from "@/vendor/dsh/primitives/TerminalBlock";
import { DIFF_LABELS, MARKDOWN_LABELS, READ_LABELS, SEARCH_LABELS, TERMINAL_LABELS } from "./thread-labels";
import css from "./ThreadView.module.css";

type ToolBlock = Extract<Block, { kind: "terminal" | "diff" | "search" | "read" | "other" }>;

function preview(block: ToolBlock): string {
  if (block.kind === "terminal") return block.command;
  if (block.kind === "diff") return block.path;
  if (block.kind === "search") return block.query;
  if (block.kind === "read") return block.label;
  return block.text;
}

function ToolResult({ block }: { block: ToolBlock }): ReactNode {
  if (block.kind === "terminal") {
    return <TerminalBlock command={block.command} output={block.output} exitCode={block.isError ? 1 : undefined} labels={TERMINAL_LABELS} />;
  }
  if (block.kind === "diff") return <DiffBlock diffs={buildHunk(block.path, block.before, block.after)} labels={DIFF_LABELS} />;
  if (block.kind === "search") {
    const groups = parseSearchGroups(block.result);
    if (groups.length > 0) {
      return <SearchBlock kind="matches" files={groups} labels={SEARCH_LABELS} truncated={false} total={groups.reduce((count, group) => count + group.matches.length, 0)} />;
    }
    const paths = block.result.split("\n").map((row) => row.trim()).filter(Boolean);
    return <SearchBlock kind="paths" paths={paths} labels={SEARCH_LABELS} truncated={false} total={paths.length} />;
  }
  if (block.kind === "read") {
    const lines = parseReadLines(block.result);
    return <ReadBlock label={block.label} lines={lines} totalLines={lines.length} labels={READ_LABELS} />;
  }
  return <MarkdownText text={block.text} labels={MARKDOWN_LABELS} variant="compact" />;
}

export function ToolStep({
  block,
  running,
  open,
  onToggle,
  detail,
}: {
  block: ToolBlock;
  running: boolean;
  open: boolean;
  onToggle: () => void;
  detail?: ReactNode;
}): ReactNode {
  const verb = block.kind === "terminal" ? "执行命令" : block.kind === "read" ? "读取文件" : block.kind === "diff" ? "修改文件" : block.kind === "search" ? "搜索" : "调用工具";
  const failed = block.kind === "terminal" && block.isError;
  return (
    <div className={css.toolStep} data-tool-step={block.kind} data-tool-error={failed ? "" : undefined}>
      <DisclosureRow
        icon={<IconWrapLinesOutlineRegular size={13} />}
        title={`${failed ? "失败 · " : ""}${verb} · ${block.tool}`}
        open={open}
        expandable
        expandOnRowClick
        running={running}
        onToggle={onToggle}
        collapsedContent={<span className={css.toolPreview}>{preview(block)}</span>}
      >
        <div className={css.toolDetail}>
          <ToolResult block={block} />
          {detail === undefined ? null : <div className={css.toolRawDetail}>{detail}</div>}
        </div>
      </DisclosureRow>
    </div>
  );
}
