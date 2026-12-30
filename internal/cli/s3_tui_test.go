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


func TestS3BrowserOpensObjectBrowserForSelectedBucket(t *testing.T) {
	model := newS3BrowserModel(context.Background(), nil, []s3BucketInfo{
		{Name: "bucket-one"},
		{Name: "bucket-two"},
	})
	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	model = updated.(s3BrowserModel)
	if !model.showObjects {
		t.Fatal("expected object browser to open")
	}
	if model.objects.bucket != "bucket-one" {
		t.Fatalf("object browser bucket = %q, want bucket-one", model.objects.bucket)
	}
	if cmd == nil {
		t.Fatal("expected object listing command")
	}
}

func TestS3BrowserReturnsFromObjectBrowserToBucketList(t *testing.T) {
	model := newS3BrowserModel(context.Background(), nil, []s3BucketInfo{{Name: "bucket-one"}})
	model.showObjects = true
	model.objects = newS3ObjectBrowserModel(context.Background(), nil, "bucket-one", "")
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	model = updated.(s3BrowserModel)
	if model.showObjects {
		t.Fatal("expected to return to bucket list")
	}
}


func TestS3BrowserKeepsBucketDetailsAction(t *testing.T) {
	model := newS3BrowserModel(context.Background(), nil, []s3BucketInfo{{Name: "bucket-one"}})
	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(s3BrowserModel)
	if !model.showDetails {
		t.Fatal("expected Enter to open existing bucket details")
	}
	if cmd == nil {
		t.Fatal("expected bucket details loading command")
	}
}
