import assert from "node:assert/strict";
import test from "node:test";
import { runProgressOf, workerLabel } from "./run-progress.ts";

const activity = (kind, summary, extra = {}) => ({ seq: 1, kind, summary, worker: "mainagent", ts: "", ...extra });

test("empty activity reports a pending request without inventing output", () => {
  assert.equal(runProgressOf([]).label, "等待模型响应");
});

test("tool and approval states remain explicit", () => {
  assert.equal(runProgressOf([activity("tool_use", 'Read {"file_path":"a.ts"}')]).label, "正在调用 read");
  assert.equal(runProgressOf([activity("tool_result", "done")]).label, "工具已完成，等待模型继续");
  assert.equal(runProgressOf([activity("plan_review", "计划审阅：实现 (#3)")]).label, "等待计划审批");
});

test("errors are never hidden by an earlier successful tool", () => {
  const state = runProgressOf([activity("tool_use", "Read"), activity("tool_result", "denied", { is_error: true })]);
  assert.equal(state.error, true);
  assert.equal(state.label, "执行遇到问题");
});

test("worker labels distinguish execution roles", () => {
  assert.equal(workerLabel("mainagent"), "主 Agent");
  assert.equal(workerLabel("planner"), "Planner");
  assert.equal(workerLabel("work#2"), "Worker 2");
});
