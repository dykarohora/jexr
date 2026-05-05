package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

var testJSON = []byte(`{"name":"Alice","age":30,"tags":["go","tdd"]}`)

func newModel(t *testing.T) Model {
	t.Helper()
	m, err := NewModel(testJSON)
	if err != nil {
		t.Fatalf("NewModel: %v", err)
	}
	return m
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
		if m.query.CursorIdx() != 1 {
			t.Errorf("cursorIdx=%d, want 1", m.query.CursorIdx())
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
		if m.query.CursorIdx() != 3 {
			t.Errorf("cursorIdx=%d, want 3", m.query.CursorIdx())
		}
	})

	t.Run("Backspaceでカーソル左の文字が削除される", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('a'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyBackspace})
		if got := m.query.Get(); got != "" {
			t.Errorf("query=%q, want empty", got)
		}
		if m.query.CursorIdx() != 0 {
			t.Errorf("cursorIdx=%d, want 0", m.query.CursorIdx())
		}
	})

	t.Run("先頭でBackspaceを押しても何も起きない", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyBackspace})
		if got := m.query.Get(); got != "" {
			t.Errorf("query=%q, want empty", got)
		}
		if m.query.CursorIdx() != 0 {
			t.Errorf("cursorIdx=%d, want 0", m.query.CursorIdx())
		}
	})

	t.Run("←でカーソルが左に移動する", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('a'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})
		if m.query.CursorIdx() != 0 {
			t.Errorf("cursorIdx=%d, want 0", m.query.CursorIdx())
		}
	})

	t.Run("→でカーソルが右に移動する", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('a'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})
		if m.query.CursorIdx() != 1 {
			t.Errorf("cursorIdx=%d, want 1", m.query.CursorIdx())
		}
	})

	t.Run("Ctrl+Bで←と同様にカーソルが左に移動する", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('a'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyCtrlB})
		if m.query.CursorIdx() != 0 {
			t.Errorf("cursorIdx=%d, want 0", m.query.CursorIdx())
		}
	})

	t.Run("Ctrl+Fで→と同様にカーソルが右に移動する", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('a'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyCtrlF})
		if m.query.CursorIdx() != 1 {
			t.Errorf("cursorIdx=%d, want 1", m.query.CursorIdx())
		}
	})

	t.Run("カーソルがクエリ長を超えない", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('a'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})
		if m.query.CursorIdx() != 1 {
			t.Errorf("cursorIdx=%d, want 1", m.query.CursorIdx())
		}
	})

	t.Run("カーソルが0未満にならない", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})
		if m.query.CursorIdx() != 0 {
			t.Errorf("cursorIdx=%d, want 0", m.query.CursorIdx())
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
		if m.query.CursorIdx() != 1 {
			t.Errorf("cursorIdx=%d, want 1", m.query.CursorIdx())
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
		if m.query.CursorIdx() != 3 {
			t.Errorf("cursorIdx=%d, want 3", m.query.CursorIdx())
		}
	})
}

func TestUpdate_JSONFilter(t *testing.T) {
	t.Run("起動直後はJSONペインに全体が表示される", func(t *testing.T) {
		m := newModel(t)
		if m.filteredJSON == "" {
			t.Error("filteredJSON is empty, want non-empty")
		}
		if m.jsonError != "" {
			t.Errorf("jsonError=%q, want empty", m.jsonError)
		}
	})

	t.Run("有効なクエリ入力でfilteredJSONが更新される", func(t *testing.T) {
		m := newModel(t)
		for _, r := range ".name" {
			m = sendKey(m, runeKey(r))
		}
		if !strings.Contains(m.filteredJSON, "Alice") {
			t.Errorf("filteredJSON=%q, want to contain \"Alice\"", m.filteredJSON)
		}
		if m.jsonError != "" {
			t.Errorf("jsonError=%q, want empty", m.jsonError)
		}
	})

	t.Run("不正なクエリのときjsonErrorがセットされる", func(t *testing.T) {
		m := newModel(t)
		for _, r := range ".nonexistent" {
			m = sendKey(m, runeKey(r))
		}
		if m.jsonError == "" {
			t.Error("jsonError is empty, want non-empty error message")
		}
	})

	t.Run("クエリを消してドットに戻るとJSONペインに全体が表示される", func(t *testing.T) {
		m := newModel(t)
		for _, r := range ".name" {
			m = sendKey(m, runeKey(r))
		}
		for range ".name" {
			m = sendKey(m, tea.KeyMsg{Type: tea.KeyBackspace})
		}
		if !strings.Contains(m.filteredJSON, "Alice") {
			t.Errorf("filteredJSON=%q, want to contain \"Alice\"", m.filteredJSON)
		}
		if m.jsonError != "" {
			t.Errorf("jsonError=%q, want empty", m.jsonError)
		}
	})
}

func TestUpdate_TabCompletion(t *testing.T) {
	t.Run("ドットの状態でTabを押すとルートキーの候補が表示される", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('.'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyTab})
		if !m.inSuggestion {
			t.Error("inSuggestion=false, want true")
		}
		if len(m.candidates) == 0 {
			t.Fatal("candidates is empty")
		}
		// testJSON のルートキーは age/name/tags (ソート済み)
		if m.candidates[0] != "age" {
			t.Errorf("candidates[0]=%q, want %q", m.candidates[0], "age")
		}
	})

	t.Run("前方マッチするキーのみ候補に出る", func(t *testing.T) {
		m := newModel(t)
		for _, r := range ".na" {
			m = sendKey(m, runeKey(r))
		}
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyTab})
		if len(m.candidates) != 1 {
			t.Fatalf("candidates=%v, want [name]", m.candidates)
		}
		if m.candidates[0] != "name" {
			t.Errorf("candidates[0]=%q, want %q", m.candidates[0], "name")
		}
		if got := m.query.Get(); got != ".name" {
			t.Errorf("query=%q, want %q", got, ".name")
		}
	})

	t.Run("Tab複数回で候補が循環する", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('.'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyTab}) // age
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyTab}) // name
		if got := m.query.Get(); got != ".name" {
			t.Errorf("query=%q, want %q", got, ".name")
		}
		if m.candidateIdx != 1 {
			t.Errorf("candidateIdx=%d, want 1", m.candidateIdx)
		}
	})

	t.Run("Tab循環でインデックスが末尾を超えると先頭に戻る", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('.'))
		// 3つの候補を3回Tabで循環し、4回目で先頭に戻る
		for range 3 {
			m = sendKey(m, tea.KeyMsg{Type: tea.KeyTab})
		}
		// age/name/tags の3つを巡回した後、もう1回でageに戻る
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyTab})
		if m.candidateIdx != 0 {
			t.Errorf("candidateIdx=%d, want 0", m.candidateIdx)
		}
		if got := m.query.Get(); got != ".age" {
			t.Errorf("query=%q, want %q", got, ".age")
		}
	})

	t.Run("Enterで補完候補がクエリに確定される", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('.'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyTab}) // age を選択
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyEnter})
		if m.inSuggestion {
			t.Error("inSuggestion=true, want false")
		}
		if got := m.query.Get(); got != ".age" {
			t.Errorf("query=%q, want %q", got, ".age")
		}
		if len(m.candidates) != 0 {
			t.Errorf("candidates=%v, want empty", m.candidates)
		}
	})

	t.Run("ESCでクエリが補完前に戻り候補リストが消える", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('.'))
		before := m.query.Get()
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyTab})
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyEsc})
		if m.inSuggestion {
			t.Error("inSuggestion=true, want false")
		}
		if got := m.query.Get(); got != before {
			t.Errorf("query=%q, want %q", got, before)
		}
		if len(m.candidates) != 0 {
			t.Errorf("candidates=%v, want empty", m.candidates)
		}
	})

	t.Run("オブジェクトでないとき候補が表示されない", func(t *testing.T) {
		m := newModel(t)
		// tags は配列なので候補なし
		for _, r := range ".tags." {
			m = sendKey(m, runeKey(r))
		}
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyTab})
		if m.inSuggestion {
			t.Error("inSuggestion=true, want false (array node)")
		}
		if len(m.candidates) != 0 {
			t.Errorf("candidates=%v, want empty", m.candidates)
		}
	})

	t.Run("補完中に文字入力すると補完が解除される", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('.'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyTab})
		m = sendKey(m, runeKey('x'))
		if m.inSuggestion {
			t.Error("inSuggestion=true, want false after rune input")
		}
		if len(m.candidates) != 0 {
			t.Errorf("candidates=%v, want empty", m.candidates)
		}
	})

	t.Run("補完中にBackspaceすると補完が解除される", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('.'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyTab})
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyBackspace})
		if m.inSuggestion {
			t.Error("inSuggestion=true, want false after backspace")
		}
		if len(m.candidates) != 0 {
			t.Errorf("candidates=%v, want empty", m.candidates)
		}
	})

	t.Run("補完中にカーソル移動すると補完が解除される", func(t *testing.T) {
		m := newModel(t)
		m = sendKey(m, runeKey('.'))
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyTab})
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})
		if m.inSuggestion {
			t.Error("inSuggestion=true, want false after cursor move")
		}
		if len(m.candidates) != 0 {
			t.Errorf("candidates=%v, want empty", m.candidates)
		}
	})
}
