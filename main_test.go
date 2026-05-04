package main

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"
)

func TestView_ShowsHelloJexr(t *testing.T) {
	m := newModel()
	got := m.View()
	if got != "Hello, jexr\n" {
		t.Errorf("View() = %q, want %q", got, "Hello, jexr\n")
	}
}

func TestUpdate_CtrlC_Quits(t *testing.T) {
	tm := teatest.NewTestModel(t, newModel(), teatest.WithInitialTermSize(80, 24))

	tm.Send(tea.KeyMsg{Type: tea.KeyCtrlC})
	tm.WaitFinished(t, teatest.WithFinalTimeout(time.Second))
}
