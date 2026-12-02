import assert from "node:assert/strict";
import test from "node:test";
import { applyDelta, reconcilePreview } from "./live-preview.ts";

test("each delta replaces a whole preview and a boundary clears it", () => {
  const first = applyDelta(null, { main_seg: 0, kind: "text", text: "hel" });
  const next = applyDelta(first, { main_seg: 0, kind: "text", text: "hello" });
  assert.equal(next.text, "hello");
  assert.equal(applyDelta(next, { main_seg: 0, kind: "text", text: "" }), null);
});

test("matching durable text replaces the preview but a different message does not", () => {
  const preview = { mainSeg: 0, kind: "text", text: "hello" };
  assert.equal(reconcilePreview(preview, { kind: "text", detail: "hello", main_seg: 0 }), null);
  assert.equal(reconcilePreview(preview, { kind: "text", detail: "another answer", main_seg: 0 }), preview);
  assert.equal(reconcilePreview(preview, { kind: "result", detail: "hello", main_seg: 0 }), preview);
});
