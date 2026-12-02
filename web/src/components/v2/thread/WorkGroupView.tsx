"use client";

import type { ReactNode } from "react";

import type { WorkGroup } from "@/v2/data/work-groups";
import { thinkingPreview } from "@/v2/data/work-groups";
import { DisclosureRow } from "@/vendor/dsh/primitives/DisclosureRow";
import { IconThinkOutlineRegular, IconWrapLinesOutlineRegular } from "@/vendor/dsh/primitives/icons/index";
import { MarkdownText } from "@/vendor/dsh/primitives/markdown/MarkdownText";
import { ToolStep } from "./ToolStep";
import { MARKDOWN_LABELS } from "./thread-labels";
import css from "./ThreadView.module.css";

export function WorkGroupView({
  group,
  expanded,
  onToggle,
  openSteps,
  onToggleStep,
  detail,
  runningSeq,
}: {
  group: WorkGroup;
  expanded: boolean;
  onToggle: () => void;
  openSteps: ReadonlySet<number>;
  onToggleStep: (seq: number) => void;
  detail: (seq: number) => ReactNode;
  runningSeq: number | null;
}): ReactNode {
  const last = group.blocks.at(-1);
  const open = expanded || group.error;
  return (
    <section className={css.workGroup} data-work-group={group.seq} data-work-error={group.error || undefined}>
      <DisclosureRow
        icon={<IconWrapLinesOutlineRegular size={13} />}
        title={group.error ? "执行过程 · 包含失败" : `工作过程 · ${group.summary}`}
        open={open}
        expandable
        expandOnRowClick
        onToggle={onToggle}
        running={runningSeq !== null}
        collapsedContent={<span className={css.toolPreview}>{last?.kind === "thinking" ? thinkingPreview(last.text) : last !== undefined && "tool" in last ? last.tool : ""}</span>}
      >
        <div className={css.workChildren}>
          {group.blocks.map((block) => block.kind === "thinking" ? (
            <DisclosureRow
              key={block.seq}
              icon={<IconThinkOutlineRegular size={13} />}
              title="思考"
              open={openSteps.has(block.seq)}
              expandable
              expandOnRowClick
              onToggle={() => onToggleStep(block.seq)}
              collapsedContent={<span className={css.toolPreview}>{thinkingPreview(block.text)}</span>}
            >
              <div className={css.thinkBody}>
                <MarkdownText text={detail(block.seq) === undefined ? block.text : String(detail(block.seq))} labels={MARKDOWN_LABELS} variant="compact" />
              </div>
            </DisclosureRow>
          ) : (
            <ToolStep
              key={block.seq}
              block={block}
              running={block.seq === runningSeq}
              open={openSteps.has(block.seq)}
              onToggle={() => onToggleStep(block.seq)}
              detail={detail(block.seq)}
            />
          ))}
        </div>
      </DisclosureRow>
    </section>
  );
}
