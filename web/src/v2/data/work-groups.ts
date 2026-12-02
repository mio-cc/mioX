import type { Block } from "@/v2/data/activity-blocks";

export type WorkBlock = Extract<Block, { kind: "thinking" | "terminal" | "diff" | "search" | "read" | "other" }>;
export type WorkGroup = { kind: "work"; seq: number; blocks: WorkBlock[]; summary: string; error: boolean };
export type ThreadEntry = { kind: "single"; block: Block } | WorkGroup;

export function groupWork(blocks: readonly Block[]): ThreadEntry[] {
  const entries: ThreadEntry[] = [];
  let group: WorkGroup | null = null;
  const close = () => {
    if (group !== null) entries.push(group);
    group = null;
  };
  for (const block of blocks) {
    if (block.kind === "thinking" || block.kind === "terminal" || block.kind === "diff" || block.kind === "search" || block.kind === "read" || block.kind === "other") {
      if (group === null) group = { kind: "work", seq: block.seq, blocks: [], summary: "", error: false };
      group.blocks.push(block);
      if (block.kind === "terminal" && block.isError) group.error = true;
      continue;
    }
    close();
    if (block.kind === "head" && groupWorkHasAdjacentProcess(entries, blocks, block)) continue;
    entries.push({ kind: "single", block });
  }
  close();
  return entries.map((entry) => entry.kind === "work" ? { ...entry, summary: summarizeWork(entry.blocks) } : entry);
}

function groupWorkHasAdjacentProcess(entries: readonly ThreadEntry[], blocks: readonly Block[], head: Extract<Block, { kind: "head" }>): boolean {
  const index = blocks.findIndex((block) => block.kind === "head" && block.seq === head.seq);
  const previous = entries.at(-1);
  const next = blocks[index + 1];
  return previous?.kind === "work" || (next !== undefined && (next.kind === "thinking" || next.kind === "terminal" || next.kind === "diff" || next.kind === "search" || next.kind === "read" || next.kind === "other"));
}

export function summarizeWork(blocks: readonly WorkBlock[]): string {
  const tools = blocks.filter((block) => block.kind !== "thinking");
  const parts = [`${tools.length} 个工具步骤`];
  if (blocks.some((block) => block.kind === "thinking")) parts.unshift("分析");
  if (blocks.some((block) => block.kind === "terminal" && block.isError)) parts.push("包含失败");
  return parts.join(" · ");
}

export function thinkingPreview(text: string): string {
  const line = text.split("\n").find((row) => row.trim() !== "") ?? "";
  return line.replaceAll("**", "").replace(/\s+/g, " ").trim();
}
