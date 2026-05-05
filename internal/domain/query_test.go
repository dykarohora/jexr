package domain

import "testing"

func TestQuery_Insert(t *testing.T) {
	t.Run("末尾に文字を順に挿入できる", func(t *testing.T) {
		q := &Query{}
		q.Insert('a')
		q.Insert('b')
		if got := q.Get(); got != "ab" {
			t.Errorf("got %q, want %q", got, "ab")
		}
		if got := q.CursorIdx(); got != 2 {
			t.Errorf("cursorIdx=%d, want 2", got)
		}
	})

	t.Run("MoveLeftで戻した位置に文字を挿入できる", func(t *testing.T) {
		q := &Query{}
		q.Insert('a')
		q.Insert('c')
		q.MoveLeft()
		q.Insert('b')
		if got := q.Get(); got != "abc" {
			t.Errorf("got %q, want %q", got, "abc")
		}
		if got := q.CursorIdx(); got != 2 {
			t.Errorf("cursorIdx=%d, want 2", got)
		}
	})

	t.Run("日本語文字を挿入できる", func(t *testing.T) {
		q := &Query{}
		q.Insert('あ')
		q.Insert('い')
		q.Insert('う')
		if got := q.Get(); got != "あいう" {
			t.Errorf("got %q, want %q", got, "あいう")
		}
		if got := q.CursorIdx(); got != 3 {
			t.Errorf("cursorIdx=%d, want 3", got)
		}
	})
}

func TestQuery_DeleteBefore(t *testing.T) {
	t.Run("カーソル左の文字が削除される", func(t *testing.T) {
		q := &Query{}
		q.Insert('a')
		q.Insert('b')
		q.Insert('c')
		q.MoveLeft()
		q.DeleteBefore()
		if got := q.Get(); got != "ac" {
			t.Errorf("got %q, want %q", got, "ac")
		}
		if got := q.CursorIdx(); got != 1 {
			t.Errorf("cursorIdx=%d, want 1", got)
		}
	})

	t.Run("先頭でDeleteBeforeを呼んでもパニックしない", func(t *testing.T) {
		q := &Query{}
		q.DeleteBefore()
		if got := q.CursorIdx(); got != 0 {
			t.Errorf("cursorIdx=%d, want 0", got)
		}
	})

	t.Run("日本語文字を削除できる", func(t *testing.T) {
		q := &Query{}
		q.Insert('あ')
		q.Insert('い')
		q.DeleteBefore()
		if got := q.Get(); got != "あ" {
			t.Errorf("got %q, want %q", got, "あ")
		}
	})
}

func TestQuery_Move(t *testing.T) {
	t.Run("MoveLeftでカーソルが左に移動する", func(t *testing.T) {
		q := &Query{}
		q.Insert('a')
		q.MoveLeft()
		if got := q.CursorIdx(); got != 0 {
			t.Errorf("cursorIdx=%d, want 0", got)
		}
	})

	t.Run("先頭でMoveLeftを呼んでも0未満にならない", func(t *testing.T) {
		q := &Query{}
		q.MoveLeft()
		if got := q.CursorIdx(); got != 0 {
			t.Errorf("cursorIdx=%d, want 0", got)
		}
	})

	t.Run("MoveRightでカーソルが右に移動する", func(t *testing.T) {
		q := &Query{}
		q.Insert('a')
		q.MoveLeft()
		q.MoveRight()
		if got := q.CursorIdx(); got != 1 {
			t.Errorf("cursorIdx=%d, want 1", got)
		}
	})

	t.Run("末尾でMoveRightを呼んでもLength()を超えない", func(t *testing.T) {
		q := &Query{}
		q.Insert('a')
		q.MoveRight()
		if got := q.CursorIdx(); got != 1 {
			t.Errorf("cursorIdx=%d, want 1", got)
		}
	})
}

func TestQuery_Set(t *testing.T) {
	t.Run("文字列をまとめてセットしカーソルが末尾になる", func(t *testing.T) {
		q := &Query{}
		q.Set(".users")
		if got := q.Get(); got != ".users" {
			t.Errorf("got %q, want %q", got, ".users")
		}
		if got := q.CursorIdx(); got != 6 {
			t.Errorf("cursorIdx=%d, want 6", got)
		}
	})

	t.Run("日本語文字列をセットしカーソルが末尾になる", func(t *testing.T) {
		q := &Query{}
		q.Set("あいう")
		if got := q.Get(); got != "あいう" {
			t.Errorf("got %q, want %q", got, "あいう")
		}
		if got := q.CursorIdx(); got != 3 {
			t.Errorf("cursorIdx=%d, want 3", got)
		}
	})
}

func TestQuery_Length(t *testing.T) {
	t.Run("文字数を返す（バイト数ではない）", func(t *testing.T) {
		q := &Query{}
		q.Set("あいう")
		if got := q.Length(); got != 3 {
			t.Errorf("got %d, want %d", got, 3)
		}
	})

	t.Run("空のとき0を返す", func(t *testing.T) {
		q := &Query{}
		if got := q.Length(); got != 0 {
			t.Errorf("got %d, want %d", got, 0)
		}
	})
}
