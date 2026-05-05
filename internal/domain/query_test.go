package domain

import "testing"

func TestQuery_Insert(t *testing.T) {
	t.Run("末尾に文字を挿入できる", func(t *testing.T) {
		q := &Query{}
		q.Insert('a', 0)
		q.Insert('b', 1)
		if got := q.Get(); got != "ab" {
			t.Errorf("got %q, want %q", got, "ab")
		}
	})

	t.Run("カーソル位置に文字を挿入できる", func(t *testing.T) {
		q := &Query{}
		q.Insert('a', 0)
		q.Insert('c', 1)
		q.Insert('b', 1) // a と c の間に挿入
		if got := q.Get(); got != "abc" {
			t.Errorf("got %q, want %q", got, "abc")
		}
	})

	t.Run("日本語文字を挿入できる", func(t *testing.T) {
		q := &Query{}
		q.Insert('あ', 0)
		q.Insert('い', 1)
		q.Insert('う', 2)
		if got := q.Get(); got != "あいう" {
			t.Errorf("got %q, want %q", got, "あいう")
		}
	})
}

func TestQuery_Delete(t *testing.T) {
	t.Run("指定位置の文字を削除できる", func(t *testing.T) {
		q := &Query{}
		q.Insert('a', 0)
		q.Insert('b', 1)
		q.Insert('c', 2)
		q.Delete(1) // 'b' を削除
		if got := q.Get(); got != "ac" {
			t.Errorf("got %q, want %q", got, "ac")
		}
	})

	t.Run("空の状態で Delete を呼んでもパニックしない", func(t *testing.T) {
		q := &Query{}
		q.Delete(0) // パニックしないこと
	})

	t.Run("日本語文字を削除できる", func(t *testing.T) {
		q := &Query{}
		q.Insert('あ', 0)
		q.Insert('い', 1)
		q.Delete(0) // 'あ' を削除
		if got := q.Get(); got != "い" {
			t.Errorf("got %q, want %q", got, "い")
		}
	})
}

func TestQuery_Set(t *testing.T) {
	t.Run("文字列をまとめてセットできる", func(t *testing.T) {
		q := &Query{}
		q.Set(".users")
		if got := q.Get(); got != ".users" {
			t.Errorf("got %q, want %q", got, ".users")
		}
	})

	t.Run("日本語文字列をセットできる", func(t *testing.T) {
		q := &Query{}
		q.Set("あいう")
		if got := q.Get(); got != "あいう" {
			t.Errorf("got %q, want %q", got, "あいう")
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
