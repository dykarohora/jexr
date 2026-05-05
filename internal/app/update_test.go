package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func newModel(t *testing.T) Model {
	t.Helper()
	return NewModel()
}

func sendKey(m Model, msg tea.KeyMsg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

func runeKey(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func TestUpdate_QueryEditor(t *testing.T) {
	t.Run("文字入力でクエリに文字が追加される", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('a'))
		if got := m.query.Get(); got != "a" {
			t.Errorf("query=%q, want %q", got, "a")
		}
		if m.cursorIdx != 1 {
			t.Errorf("cursorIdx=%d, want 1", m.cursorIdx)
		}
	})

	t.Run("複数文字を順に入力できる", func(t *testing.T) {
		m := newModel(t)
		for _, r := range "abc" {
			m = sendKey(m, runeKey(r))
		}
		if got := m.query.Get(); got != "abc" {
			t.Errorf("query=%q, want %q", got, "abc")
		}
		if m.cursorIdx != 3 {
			t.Errorf("cursorIdx=%d, want 3", m.cursorIdx)
		}
	})

	t.Run("Backspaceでカーソル左の文字が削除される", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('a'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyBackspace})
		if got := m.query.Get(); got != "" {
			t.Errorf("query=%q, want empty", got)
		}
		if m.cursorIdx != 0 {
			t.Errorf("cursorIdx=%d, want 0", m.cursorIdx)
		}
	})

	t.Run("先頭でBackspaceを押しても何も起きない", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyBackspace})
		if got := m.query.Get(); got != "" {
			t.Errorf("query=%q, want empty", got)
		}
		if m.cursorIdx != 0 {
			t.Errorf("cursorIdx=%d, want 0", m.cursorIdx)
		}
	})

	t.Run("←でカーソルが左に移動する", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('a'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})
		if m.cursorIdx != 0 {
			t.Errorf("cursorIdx=%d, want 0", m.cursorIdx)
		}
	})

	t.Run("→でカーソルが右に移動する", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('a'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})
		if m.cursorIdx != 1 {
			t.Errorf("cursorIdx=%d, want 1", m.cursorIdx)
		}
	})

	t.Run("Ctrl+Bで←と同様にカーソルが左に移動する", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('a'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyCtrlB})
		if m.cursorIdx != 0 {
			t.Errorf("cursorIdx=%d, want 0", m.cursorIdx)
		}
	})

	t.Run("Ctrl+Fで→と同様にカーソルが右に移動する", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('a'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyCtrlF})
		if m.cursorIdx != 1 {
			t.Errorf("cursorIdx=%d, want 1", m.cursorIdx)
		}
	})

	t.Run("カーソルがクエリ長を超えない", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('a'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})
		if m.cursorIdx != 1 {
			t.Errorf("cursorIdx=%d, want 1", m.cursorIdx)
		}
	})

	t.Run("カーソルが0未満にならない", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})
		if m.cursorIdx != 0 {
			t.Errorf("cursorIdx=%d, want 0", m.cursorIdx)
		}
	})

	t.Run("カーソル位置に文字が挿入される", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('b'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})
		m = sendKey(m, runeKey('a'))
		if got := m.query.Get(); got != "ab" {
			t.Errorf("query=%q, want %q", got, "ab")
		}
		if m.cursorIdx != 1 {
			t.Errorf("cursorIdx=%d, want 1", m.cursorIdx)
		}
	})

	t.Run("日本語文字を入力できる", func(t *testing.T) {
		m := newModel(t)
		for _, r := range "あいう" {
			m = sendKey(m, runeKey(r))
		}
		if got := m.query.Get(); got != "あいう" {
			t.Errorf("query=%q, want %q", got, "あいう")
		}
		if m.cursorIdx != 3 {
			t.Errorf("cursorIdx=%d, want 3", m.cursorIdx)
		}
	})
}
