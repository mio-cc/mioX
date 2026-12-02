import assert from "node:assert/strict";
import test from "node:test";
import { toBlocks } from "./activity-blocks.ts";

const row = (kind, worker, summary, extra = {}) => ({
  seq: extra.seq,
  kind,
  worker,
  summary,
  ts: "2026-12-02T00:00:00Z",
  ...extra,
});

test("a failed run renders one error block, not a result plus a text echo", () => {
  const errorA = "模型或 API 调用失败：终态 model_error";
  const errorB = "（主 Agent 出错：openai: status 429 quota reached）";
  const rows = [
    row("user", "mainagent", "read the file", { seq: 1 }),
    row("result", "mainagent", "执行出错", { seq: 2, detail: errorA, is_error: true }),
    row("text", "mainagent", "（主 Agent 出错）", { seq: 3, detail: errorB, is_error: true }),
  ];
  const blocks = toBlocks(rows);
  const failures = blocks.filter((block) => block.kind === "text" && block.isError === true);
  assert.equal(failures.length, 1);
});

test("a new user turn re-arms the failure card guard", () => {
  const rows = [
    row("user", "mainagent", "first", { seq: 1 }),
    row("result", "mainagent", "boom", { seq: 2, detail: "err one", is_error: true }),
    row("text", "mainagent", "boom echo", { seq: 3, detail: "err one echo", is_error: true }),
    row("user", "mainagent", "second", { seq: 4 }),
    row("result", "mainagent", "boom again", { seq: 5, detail: "err two", is_error: true }),
  ];
  const blocks = toBlocks(rows);
  const failures = blocks.filter((block) => block.kind === "text" && block.isError === true);
  assert.equal(failures.length, 2);
});

test("a planner failure folds away from the main reply column", () => {
  const error = "planner transport failed";
  const rows = [
    row("user", "mainagent", "read the file", { seq: 1 }),
    row("result", "planner", "执行出错", { seq: 2, detail: error, is_error: true }),
    row("text", "planner", "（planner 出错）", { seq: 3, detail: error, is_error: true }),
  ];
  const blocks = toBlocks(rows);
  assert.equal(blocks.filter((block) => block.kind === "text" && block.isError === true).length, 0);
});

test("normal model text passes through without humanization for the main agent", () => {
  const rows = [row("text", "mainagent", "answer", { seq: 5, detail: "hello **world**" })];
  const blocks = toBlocks(rows);
  assert.equal(blocks.at(-1).text, "hello **world**");
});
