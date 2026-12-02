package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/norma/llm"
)

// The selected task directory is the SDK working directory, not merely prompt
// text. A relative Read must resolve there while internal artifacts stay under data.
func TestMainAgentReadsRelativeFileFromSelectedTaskWorkDir(t *testing.T) {
	dataDir := t.TempDir()
	selectedDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(selectedDir, "fixture.txt"), []byte("selected-workspace-content"), 0o600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	provider := captureUsageProvider{stream: func(_ context.Context, yield func(llm.StreamEvent, error) bool) {
		calls++
		events := []llm.StreamEvent{{Type: llm.SETextDelta, Text: "done"}, {Type: llm.SEMessageDelta, StopReason: "end_turn"}}
		if calls == 1 {
			events = []llm.StreamEvent{
				{Type: llm.SEToolUseStart, ToolID: "read-selected-workdir", ToolName: "Read"},
				{Type: llm.SEToolInputJSON, Text: `{"file_path":"fixture.txt"}`},
				{Type: llm.SEMessageDelta, StopReason: "tool_use"},
			}
		}
		for _, event := range events {
			if !yield(event, nil) {
				return
			}
		}
	}}
	dsn, _, err := db.DSN()
	if err != nil {
		t.Skip("no test database configured")
	}
	store, err := db.Open(dsn)
	if err != nil {
		t.Skipf("test database unavailable: %v", err)
	}
	defer store.Close()
	explorationID, err := store.CreateExploration("workspace fixture", "workspace fixture")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = store.Exec(`DELETE FROM explorations WHERE id=$1`, explorationID) }()
	main := NewMainAgent(provider, "fixture", dataDir, nil, 100000, 3)
	main.SetTaskWorkDir(selectedDir)
	var text string
	var activities []string
	text, err = main.Chat(t.Context(), explorationID, 0, nil, store.Exploration(explorationID), "", "read the fixture", func(activity db.Activity) {
		activities = append(activities, activity.Detail+"\n"+activity.Summary)
	}, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if text == "" {
		t.Fatal("main agent returned no result")
	}
	found := false
	for _, event := range activities {
		if strings.Contains(event, "selected-workspace-content") {
			found = true
		}
	}
	if !found {
		t.Fatal("relative Read did not return content from the selected task directory")
	}
}
