import { workspaceTaskQuery } from "./workspace-query.ts";
import assert from "node:assert/strict";
import test from "node:test";

test("workspace task query preserves URL query separators", () => {
  assert.equal(workspaceTaskQuery("12", false), "?task_id=12");
  assert.equal(workspaceTaskQuery("12", true), "&task_id=12");
  assert.equal(workspaceTaskQuery("a/b", false), "?task_id=a%2Fb");
  assert.equal(workspaceTaskQuery(null, false), "");
});
