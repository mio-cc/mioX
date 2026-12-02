import type { Activity } from "@/lib/types";

export function toolNameOf(summary: string, fallback: string): string {
  const brace = summary.indexOf("{");
  if (brace <= 0) return fallback;
  return (summary.slice(0, brace).trim() || fallback).toLowerCase();
}

export interface RunProgress {
  label: string;
  detail: string;
  error: boolean;
}

/** The latest recorded activity describes work; it must not invent a timer or phase. */
export function runProgressOf(activities: readonly Activity[]): RunProgress {
  for (let index = activities.length - 1; index >= 0; index -= 1) {
    const row = activities[index];
    if (row.kind === "usage" || row.kind === "user" || row.kind === "round") continue;
    if (row.kind === "plan_review") return { label: "等待计划审批", detail: row.summary, error: false };
    if (row.is_error === true) return { label: "执行遇到问题", detail: row.summary, error: true };
    if (row.kind === "tool_use") {
      const tool = toolNameOf(row.summary, row.tool ?? "") || "工具";
      return { label: `正在调用 ${tool}`, detail: row.summary, error: false };
    }
    if (row.kind === "tool_result") return { label: "工具已完成，等待模型继续", detail: row.summary, error: false };
    if (row.kind === "thinking") return { label: "正在分析", detail: "推理内容默认收起，可在上方展开", error: false };
    if (row.kind === "plan") return { label: "计划已提交", detail: row.summary, error: false };
    return { label: "等待模型继续", detail: "最近一次模型或工具输出已显示", error: false };
  }
  return { label: "等待模型响应", detail: "请求已接受；回复与工具调用会显示在这里", error: false };
}

export function workerLabel(worker: string): string {
  if (worker === "mainagent") return "主 Agent";
  if (worker === "planner") return "Planner";
  if (/^work(?:er)?#/.test(worker)) return `Worker ${worker.replace(/^work(?:er)?#/, "")}`;
  return worker;
}
