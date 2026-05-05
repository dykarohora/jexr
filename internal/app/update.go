package app

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.leftW = m.width * 7 / 10
		m.rightW = m.width - m.leftW
		return m, nil
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyRunes:
			for _, r := range msg.Runes {
				m.query.Insert(r, m.cursorIdx)
				m.cursorIdx++
			}
		case tea.KeyBackspace:
			if m.cursorIdx > 0 {
				m.cursorIdx--
				m.query.Delete(m.cursorIdx)
			}
		case tea.KeyLeft, tea.KeyCtrlB:
			if m.cursorIdx > 0 {
				m.cursorIdx--
			}
		case tea.KeyRight, tea.KeyCtrlF:
			if m.cursorIdx < m.query.Length() {
				m.cursorIdx++
			}
		}
	}
	return m, nil
}
