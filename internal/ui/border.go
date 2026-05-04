package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var roundedBorder = lipgloss.RoundedBorder()

// renderWithTitle renders a bordered box with a title embedded in the top border line.
// width and height refer to the inner content dimensions.
func renderWithTitle(title, content string, width, height int) string {
	titlePart := "─" + title + "─"
	dashCount := max(width-lipgloss.Width(titlePart), 0)
	topLine := roundedBorder.TopLeft + titlePart + strings.Repeat(roundedBorder.Top, dashCount) + roundedBorder.TopRight

	box := lipgloss.NewStyle().
		Border(roundedBorder, false, true, true, true).
		Width(width).
		Height(height).
		Render(content)

	return topLine + "\n" + box
}
