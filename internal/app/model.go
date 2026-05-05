package app

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/dykarohora/jexr/internal/domain"
)

type Model struct {
	width     int
	height    int
	leftW     int
	rightW    int
	query     domain.Query
	cursorIdx int
}

func NewModel() Model {
	return Model{}
}

func (m Model) Init() tea.Cmd {
	return nil
}
