package cli

import (
	"context"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestEC2BrowserMovesSelectionWithArrowKeys(t *testing.T) {
	model := newEC2BrowserModel(context.Background(), []ec2InstanceInfo{{InstanceID:"i-one"},{InstanceID:"i-two"},{InstanceID:"i-three"}}, nil)
	updated, _ := model.Update(tea.KeyMsg{Type:tea.KeyDown}); model = updated.(ec2BrowserModel)
	if model.selected != 1 { t.Fatalf("selected after down = %d, want 1", model.selected) }
	updated, _ = model.Update(tea.KeyMsg{Type:tea.KeyDown}); model = updated.(ec2BrowserModel)
	if model.selected != 2 { t.Fatalf("selected after second down = %d, want 2", model.selected) }
	updated, _ = model.Update(tea.KeyMsg{Type:tea.KeyUp}); model = updated.(ec2BrowserModel)
	if model.selected != 1 { t.Fatalf("selected after up = %d, want 1", model.selected) }
}

func TestEC2BrowserDetailsNavigation(t *testing.T) {
	model := newEC2BrowserModel(context.Background(), []ec2InstanceInfo{{InstanceID:"i-only"}}, nil)
	updated, _ := model.Update(tea.KeyMsg{Type:tea.KeyEnter}); model = updated.(ec2BrowserModel)
	if !model.showDetails { t.Fatal("Enter should open instance details") }
	updated, _ = model.Update(tea.KeyMsg{Type:tea.KeyEsc}); model = updated.(ec2BrowserModel)
	if model.showDetails { t.Fatal("Esc should return to instance list") }
}

func TestEC2BrowserActionAvailabilityByState(t *testing.T) {
	tests := []struct { state string; want []ec2Action }{
		{"running", []ec2Action{ec2ActionStop, ec2ActionReboot, ec2ActionTerminate}},
		{"stopped", []ec2Action{ec2ActionStart, ec2ActionTerminate}},
		{"pending", nil}, {"stopping", nil}, {"shutting-down", nil}, {"terminated", nil},
	}
	for _, tt := range tests {
		model := newEC2BrowserModel(context.Background(), []ec2InstanceInfo{{InstanceID:"i-test", State:tt.state}}, nil)
		got := model.actionsForSelected()
		if len(got) != len(tt.want) { t.Errorf("state %s: got actions %v, want %v", tt.state, got, tt.want); continue }
		for i := range got { if got[i] != tt.want[i] { t.Errorf("state %s: got actions %v, want %v", tt.state, got, tt.want); break } }
	}
}

func TestEC2BrowserRequiresTwoStepTerminationConfirmation(t *testing.T) {
	model := newEC2BrowserModel(context.Background(), []ec2InstanceInfo{{InstanceID:"i-running", State:"running"}}, nil)
	model.openActions()
	model.actionIndex = 2
	updated, _ := model.Update(tea.KeyMsg{Type:tea.KeyEnter}); model = updated.(ec2BrowserModel)
	if !model.confirming || model.pendingAction != ec2ActionTerminate { t.Fatal("terminate should first request normal confirmation") }
	updated, _ = model.Update(tea.KeyMsg{Type:tea.KeyRunes, Runes:[]rune{'y'}}); model = updated.(ec2BrowserModel)
	if !model.confirmingTerminate { t.Fatal("terminate should require final confirmation") }
	updated, _ = model.Update(tea.KeyMsg{Type:tea.KeyEsc}); model = updated.(ec2BrowserModel)
	if model.confirmingTerminate || model.confirming { t.Fatal("Esc should cancel final termination confirmation") }
}

func TestEC2BrowserEnterWithNoInstancesDoesNotOpenDetails(t *testing.T) {
	model := newEC2BrowserModel(context.Background(), nil, nil)
	updated, _ := model.Update(tea.KeyMsg{Type:tea.KeyEnter}); model = updated.(ec2BrowserModel)
	if model.showDetails { t.Fatal("details should not open when there are no instances") }
}
