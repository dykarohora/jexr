package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var cursorStyle = lipgloss.NewStyle().Reverse(true)

func QueryEditorView(query string, cursorIdx int, width, height int) string {
	runes := []rune(query)
	var sb strings.Builder
	sb.WriteString("> ")
	for i, r := range runes {
		if i == cursorIdx {
			sb.WriteString(cursorStyle.Render(string(r)))
		} else {
			sb.WriteRune(r)
		}
	}
	if cursorIdx >= len(runes) {
		sb.WriteString(cursorStyle.Render(" "))
	}
	return renderWithTitle("[1] Query Editor", sb.String(), width, height)
}
