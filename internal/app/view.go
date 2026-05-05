package app

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/dykarohora/jexr/internal/ui"
)

const queryEditorHeight = 1

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Hello, jexr\n"
	}

	innerLeft := m.leftW - 2
	innerRight := m.rightW - 2
	totalInnerH := m.height - 2

	queryH := queryEditorHeight
	jsonH := totalInnerH - queryH - 2

	queryPane := ui.QueryEditorView(m.query.Get(), m.query.CursorIdx(), innerLeft, queryH)
	jsonPane := ui.JsonView(m.filteredJSON, m.jsonError, innerLeft, jsonH)
	treePane := ui.TreeView(innerRight, totalInnerH)

	left := lipgloss.JoinVertical(lipgloss.Top, queryPane, jsonPane)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, treePane)
}
