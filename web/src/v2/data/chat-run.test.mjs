import assert from "node:assert/strict";
import test from "node:test";

const terminalSeq = (rows) =>
  rows.reduce((latest, row) => (row.worker === "mainagent" && row.kind === "result" ? Math.max(latest, row.seq) : latest), 0);
const userSeq = (rows) =>
  rows.reduce((latest, row) => (row.worker === "mainagent" && row.kind === "user" ? Math.max(latest, row.seq) : latest), 0);

test("a main-agent terminal row closes the running state", () => {
  const rows = [
    { worker: "mainagent", kind: "user", seq: 1 },
    { worker: "mainagent", kind: "result", seq: 2, is_error: true },
  ];
  assert.equal(terminalSeq(rows) >= userSeq(rows), true);
});

test("a newer user message outranks an older result so a new turn is not closed", () => {
  const rows = [
    { worker: "mainagent", kind: "result", seq: 2 },
    { worker: "mainagent", kind: "user", seq: 5 },
  ];
  assert.equal(terminalSeq(rows) >= userSeq(rows), false);
});

test("background-role results never close the main-agent state", () => {
  const rows = [
    { worker: "mainagent", kind: "user", seq: 1 },
    { worker: "planner", kind: "result", seq: 9 },
    { worker: "work#2", kind: "result", seq: 12 },
  ];
  assert.equal(terminalSeq(rows), 0);
});
