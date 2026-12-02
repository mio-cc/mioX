package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/llm"
)

func TestCapturePublishesSnapshotsWithoutPersistingFragments(t *testing.T) {
	var previews []CaptureDelta
	ctx, clear := WithCaptureDelta(context.Background(), func(delta CaptureDelta) { previews = append(previews, delta) })
	defer clear()
	provider := captureUsageProvider{stream: func(_ context.Context, yield func(llm.StreamEvent, error) bool) {
		if !yield(llm.StreamEvent{Type: llm.SEThinkingDelta, Text: "brief"}, nil) {
			return
		}
		if !yield(llm.StreamEvent{Type: llm.SETextDelta, Text: "hello "}, nil) {
			return
		}
		if !yield(llm.StreamEvent{Type: llm.SETextDelta, Text: "world"}, nil) {
			return
		}
		yield(llm.StreamEvent{Type: llm.SEMessageStop}, nil)
	}}
	var durable []db.Activity
	_, _, err := captureRun(ctx, agentcore.Options{Provider: provider, MaxTurns: 1}, "test", func(row db.Activity) {
		durable = append(durable, row)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(previews) < 4 {
		t.Fatalf("previews = %d, want thinking, text, aggregate and clear", len(previews))
	}
	var aggregated *CaptureDelta
	for index := range previews {
		if previews[index].Kind == "text" && previews[index].Text == "hello world" {
			aggregated = &previews[index]
		}
	}
	if previews[0].Kind != "thinking" || aggregated == nil {
		t.Fatalf("unexpected previews: %+v", previews)
	}
	last := previews[len(previews)-1]
	if last.Kind != "text" || last.Text != "" {
		t.Fatalf("last preview = %+v, want cleared text", last)
	}
	var texts []string
	for _, row := range durable {
		if row.Kind == "thinking" && row.Detail != "brief" {
			t.Errorf("thinking = %q", row.Detail)
		}
		if row.Kind == "text" || row.Kind == "result" {
			texts = append(texts, row.Detail)
		}
	}
	if strings.Join(texts, "|") != "hello world" {
		t.Fatalf("durable text = %q", texts)
	}
}
