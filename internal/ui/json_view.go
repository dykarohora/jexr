package ui

import "github.com/charmbracelet/lipgloss"

var errorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))

func JsonView(content, jsonError string, width, height int) string {
	body := content
	if jsonError != "" {
		body = errorStyle.Render(jsonError)
	}
	return renderWithTitle("[2] Filtered JSON", body, width, height)
}
