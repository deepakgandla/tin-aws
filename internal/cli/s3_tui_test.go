package cli

import (
	"context"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestS3BrowserMovesSelectionWithArrowKeys(t *testing.T) {
	model := newS3BrowserModel(context.Background(), nil, []s3BucketInfo{
		{Name: "bucket-one"},
		{Name: "bucket-two"},
		{Name: "bucket-three"},
	})

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(s3BrowserModel)
	if model.selected != 1 {
		t.Fatalf("selected after down = %d, want 1", model.selected)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(s3BrowserModel)
	if model.selected != 2 {
		t.Fatalf("selected after second down = %d, want 2", model.selected)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
	model = updated.(s3BrowserModel)
	if model.selected != 1 {
		t.Fatalf("selected after up = %d, want 1", model.selected)
	}
}

func TestS3BrowserSelectionDoesNotMovePastBounds(t *testing.T) {
	model := newS3BrowserModel(context.Background(), nil, []s3BucketInfo{
		{Name: "only-bucket"},
	})

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyUp})
	model = updated.(s3BrowserModel)
	if model.selected != 0 {
		t.Fatalf("selected at upper bound = %d, want 0", model.selected)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(s3BrowserModel)
	if model.selected != 0 {
		t.Fatalf("selected at lower bound = %d, want 0", model.selected)
	}
}
