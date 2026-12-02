import { CENTER_MIN, computeColumns, RIGHTBAR_MIN } from "./columns.ts";
import assert from "node:assert/strict";
import test from "node:test";

test("right panel yields its entire track when the center needs the space", () => {
  const columns = computeColumns({
    viewport: 900,
    sidebarExpanded: 280,
    sidebarCollapsed: false,
    rightOpen: true,
    rightWidth: 500,
  });
  assert.equal(columns.right, 0);
  assert.equal(columns.center, 900 - 280);
});

test("right panel retains its usable minimum when space permits", () => {
  const columns = computeColumns({
    viewport: 1440,
    sidebarExpanded: 280,
    sidebarCollapsed: false,
    rightOpen: true,
    rightWidth: 500,
  });
  assert.equal(columns.right, 500);
  assert.ok(columns.center >= CENTER_MIN);
  assert.ok(columns.right >= RIGHTBAR_MIN);
});
