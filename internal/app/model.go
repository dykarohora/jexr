package app

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/dykarohora/jexr/internal/domain"
)

type Model struct {
	width        int
	height       int
	leftW        int
	rightW       int
	query        domain.Query
	jp           *domain.JSONProcessor
	suggester    *domain.Suggester
	filteredJSON string
	jsonError    string

	inSuggestion          bool
	candidates            []string
	candidateIdx          int
	queryBeforeSuggestion string
}

func NewModel(data []byte) (Model, error) {
	jp, err := domain.NewJSONProcessor(data)
	if err != nil {
		return Model{}, err
	}
	m := Model{jp: jp, suggester: domain.NewSuggester(jp)}
	return applyFilter(m), nil
}

func (m Model) Init() tea.Cmd {
	return nil
}

func applyFilter(m Model) Model {
	q := m.query.Get()
	if q == "" {
		q = "."
	}
	result, err := m.jp.Filter(q)
	if err != nil {
		m.jsonError = err.Error()
		m.filteredJSON = ""
	} else {
		m.filteredJSON = result
		m.jsonError = ""
	}
	return m
}
