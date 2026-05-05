package main

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"
	"github.com/dykarohora/jexr/internal/app"
)

func newTestModel(t *testing.T) app.Model {
	t.Helper()
	m, err := app.NewModel([]byte(`{}`))
	if err != nil {
		t.Fatalf("NewModel: %v", err)
	}
	return m
}

func TestUpdate_CtrlC_Quits(t *testing.T) {
	tm := teatest.NewTestModel(t, newTestModel(t), teatest.WithInitialTermSize(80, 24))

	tm.Send(tea.KeyMsg{Type: tea.KeyCtrlC})
	tm.WaitFinished(t, teatest.WithFinalTimeout(time.Second))
}
