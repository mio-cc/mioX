import type { Activity } from "@/lib/types";

export interface LivePreview {
  readonly mainSeg: number;
  readonly kind: "text" | "thinking";
  readonly text: string;
}

export function applyDelta(
  current: LivePreview | null,
  delta: { main_seg: number; kind: string; text: string },
): LivePreview | null {
  if (delta.kind !== "text" && delta.kind !== "thinking") return current;
  if (delta.text === "") return null;
  return { mainSeg: delta.main_seg, kind: delta.kind, text: delta.text };
}

/** A durable row wins over its preview only when it is the same content. */
export function reconcilePreview(
  current: LivePreview | null,
  activity: Activity,
): LivePreview | null {
  if (current === null || activity.kind !== current.kind) return current;
  if (activity.main_seg !== undefined && activity.main_seg !== current.mainSeg) return current;
  const durable = activity.detail ?? activity.detail_head ?? activity.summary;
  return durable.trim() === current.text.trim() ? null : current;
}
