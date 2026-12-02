import assert from "node:assert/strict";
import test from "node:test";
import { groupWork, summarizeWork, thinkingPreview } from "./work-groups.ts";

const tool = (seq, resultSeq = 2) => ({ kind: "read", seq, tool: "Read", label: "a.ts", result: "content", resultSeq, worker: "mainagent" });

test("consecutive tools and reasoning form one folded work group", () => {
  const rows = groupWork([
    { kind: "user", seq: 1, text: "inspect", worker: "mainagent" },
    { kind: "thinking", seq: 2, text: "**inspect project**", worker: "mainagent" },
    tool(3),
    { kind: "text", seq: 5, text: "done", worker: "mainagent" },
  ]);
  assert.equal(rows.length, 3);
  assert.equal(rows[1].kind, "work");
  assert.equal(rows[1].summary, "分析 · 1 个工具步骤");
  assert.equal(rows[2].block.kind, "text");
});

test("separate user turns never share a work group", () => {
  const rows = groupWork([tool(1), { kind: "user", seq: 3, text: "next", worker: "mainagent" }, tool(4)]);
  assert.deepEqual(rows.map((row) => row.kind), ["work", "single", "work"]);
});

test("errors keep a group visible and count real tools only", () => {
  const rows = groupWork([{ kind: "terminal", seq: 1, tool: "Bash", command: "test", output: "denied", isError: true, worker: "mainagent" }]);
  assert.equal(rows[0].error, true);
  assert.equal(summarizeWork(rows[0].blocks), "1 个工具步骤 · 包含失败");
});

test("reasoning preview is bounded to its first meaningful line", () => {
  assert.equal(thinkingPreview("\n**Read the project**\nMore private detail"), "Read the project");
});
