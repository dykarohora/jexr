package app

import (
	"strings"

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
			m = cancelSuggestion(m)
			for _, r := range msg.Runes {
				m.query.Insert(r)
			}
			m = applyFilter(m)
		case tea.KeyBackspace:
			m = cancelSuggestion(m)
			m.query.DeleteBefore()
			m = applyFilter(m)
		case tea.KeyLeft, tea.KeyCtrlB:
			m = cancelSuggestion(m)
			m.query.MoveLeft()
		case tea.KeyRight, tea.KeyCtrlF:
			m = cancelSuggestion(m)
			m.query.MoveRight()
		case tea.KeyTab:
			m = handleTab(m)
		case tea.KeyEnter:
			if m.inSuggestion {
				m = cancelSuggestion(m)
			}
		case tea.KeyEsc:
			if m.inSuggestion {
				m.query.Set(m.queryBeforeSuggestion)
				m = cancelSuggestion(m)
				m = applyFilter(m)
			}
		}
	}
	return m, nil
}

func cancelSuggestion(m Model) Model {
	m.inSuggestion = false
	m.candidates = nil
	m.candidateIdx = 0
	m.queryBeforeSuggestion = ""
	return m
}

func handleTab(m Model) Model {
	if m.inSuggestion {
		if len(m.candidates) == 0 {
			return cancelSuggestion(m)
		}
		m.candidateIdx = (m.candidateIdx + 1) % len(m.candidates)
		m.query.Set(applyCandidate(m.queryBeforeSuggestion, m.candidates[m.candidateIdx]))
		return applyFilter(m)
	}

	candidates := m.suggester.Suggest(m.query.Get())
	if len(candidates) == 0 {
		return m
	}
	m.queryBeforeSuggestion = m.query.Get()
	m.candidates = candidates
	m.candidateIdx = 0
	m.inSuggestion = true
	m.query.Set(applyCandidate(m.queryBeforeSuggestion, candidates[0]))
	return applyFilter(m)
}

// applyCandidate はクエリの最後のドット以降を candidate に置き換える。
// candidate は Suggester.Suggest が返す部分キー（最後のドット以降のサフィックス）を想定する。
// 例: (".na", "name") → ".name" / (".users[0].na", "name") → ".users[0].name"
func applyCandidate(query, candidate string) string {
	idx := strings.LastIndex(query, ".")
	if idx < 0 {
		return "." + candidate
	}
	return query[:idx+1] + candidate
}
