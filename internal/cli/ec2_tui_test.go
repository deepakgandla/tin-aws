package cli

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestEC2BrowserMovesSelectionWithArrowKeys(t *testing.T) {
	model := newEC2BrowserModel([]ec2InstanceInfo{
		{InstanceID: "i-one"},
		{InstanceID: "i-two"},
		{InstanceID: "i-three"},
	})

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(ec2BrowserModel)
	if model.selected != 1 {
		t.Fatalf("selected after down = %d, want 1", model.selected)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(ec2BrowserModel)
	if model.selected != 2 {
		t.Fatalf("selected after second down = %d, want 2", model.selected)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
	model = updated.(ec2BrowserModel)
	if model.selected != 1 {
		t.Fatalf("selected after up = %d, want 1", model.selected)
	}
}

func TestEC2BrowserSelectionBoundsAndDetailsNavigation(t *testing.T) {
	model := newEC2BrowserModel([]ec2InstanceInfo{{InstanceID: "i-only"}})

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyUp})
	model = updated.(ec2BrowserModel)
	if model.selected != 0 {
		t.Fatalf("selected at upper bound = %d, want 0", model.selected)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(ec2BrowserModel)
	if !model.showDetails {
		t.Fatal("Enter should open instance details")
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model = updated.(ec2BrowserModel)
	if model.showDetails {
		t.Fatal("Esc should return to instance list")
	}
}

func TestEC2BrowserEnterWithNoInstancesDoesNotOpenDetails(t *testing.T) {
	model := newEC2BrowserModel(nil)
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(ec2BrowserModel)
	if model.showDetails {
		t.Fatal("details should not open when there are no instances")
	}
}
