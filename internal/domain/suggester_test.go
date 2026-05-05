package domain

import (
	"testing"
)

var suggesterJSON = []byte(`{
  "users": [
    {"name": "Alice", "age": 30},
    {"name": "Bob",   "age": 25}
  ],
  "count": 2,
  "meta": {"version": "1.0"}
}`)

func newSuggester(t *testing.T) *Suggester {
	t.Helper()
	jp, err := NewJSONProcessor(suggesterJSON)
	if err != nil {
		t.Fatalf("NewJSONProcessor: %v", err)
	}
	return NewSuggester(jp)
}

func TestSuggester(t *testing.T) {
	t.Run("ドットのみでルートの全キーが返る", func(t *testing.T) {
		s := newSuggester(t)
		got := s.Suggest(".")
		want := []string{"count", "meta", "users"}
		if len(got) != len(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("got[%d]=%q, want %q", i, got[i], want[i])
			}
		}
	})

	t.Run("prefixにマッチするキーのみ返る", func(t *testing.T) {
		s := newSuggester(t)
		got := s.Suggest(".us")
		want := []string{"users"}
		if len(got) != len(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		if got[0] != want[0] {
			t.Errorf("got %q, want %q", got[0], want[0])
		}
	})

	t.Run(".users.naでnameが返る", func(t *testing.T) {
		s := newSuggester(t)
		got := s.Suggest(".users[0].na")
		want := []string{"name"}
		if len(got) != len(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		if got[0] != want[0] {
			t.Errorf("got %q, want %q", got[0], want[0])
		}
	})

	t.Run("現在ノードが配列のとき空スライスが返る", func(t *testing.T) {
		s := newSuggester(t)
		got := s.Suggest(".users.")
		if len(got) != 0 {
			t.Errorf("got %v, want empty", got)
		}
	})

	t.Run("現在ノードがスカラーのとき空スライスが返る", func(t *testing.T) {
		s := newSuggester(t)
		got := s.Suggest(".count.")
		if len(got) != 0 {
			t.Errorf("got %v, want empty", got)
		}
	})

	t.Run("Navigateエラー時にパニックせず空スライスが返る", func(t *testing.T) {
		s := newSuggester(t)
		got := s.Suggest(".nonexistent.")
		if len(got) != 0 {
			t.Errorf("got %v, want empty", got)
		}
	})
}
