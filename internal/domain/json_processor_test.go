package domain

import (
	"strings"
	"testing"
)

var sampleJSON = []byte(`{
  "users": [
    {"name": "alice", "age": 30},
    {"name": "bob",   "age": 25}
  ],
  "count": 2
}`)

func newProc(t *testing.T) *JSONProcessor {
	t.Helper()
	jp, err := NewJSONProcessor(sampleJSON)
	if err != nil {
		t.Fatalf("NewJSONProcessor: %v", err)
	}
	return jp
}

func TestNewJSONProcessor(t *testing.T) {
	t.Run("不正なJSONはエラーを返す", func(t *testing.T) {
		_, err := NewJSONProcessor([]byte(`not json`))
		if err == nil {
			t.Error("エラーが返ることを期待したが nil だった")
		}
	})
}

func TestFilter(t *testing.T) {
	t.Run("ドットのみでルートJSON全体を返す", func(t *testing.T) {
		got, err := newProc(t).Filter(".")
		if err != nil {
			t.Fatalf("予期しないエラー: %v", err)
		}
		if !strings.Contains(got, `"users"`) {
			t.Errorf("ルートJSONが含まれていない: got %q", got)
		}
	})

	t.Run("空文字列はドットと同じくルートを返す", func(t *testing.T) {
		got, err := newProc(t).Filter("")
		if err != nil {
			t.Fatalf("予期しないエラー: %v", err)
		}
		if !strings.Contains(got, `"users"`) {
			t.Errorf("ルートJSONが含まれていない: got %q", got)
		}
	})

	t.Run("オブジェクトのスカラーフィールドを返す", func(t *testing.T) {
		got, err := newProc(t).Filter(".count")
		if err != nil {
			t.Fatalf("予期しないエラー: %v", err)
		}
		if strings.TrimSpace(got) != "2" {
			t.Errorf("got %q, want %q", got, "2")
		}
	})

	t.Run("配列フィールドをJSON配列として返す", func(t *testing.T) {
		got, err := newProc(t).Filter(".users")
		if err != nil {
			t.Fatalf("予期しないエラー: %v", err)
		}
		if !strings.Contains(got, `"alice"`) || !strings.Contains(got, `"bob"`) {
			t.Errorf("配列要素が含まれていない: got %q", got)
		}
	})

	t.Run("配列インデックスで要素を返す", func(t *testing.T) {
		got, err := newProc(t).Filter(".users[0]")
		if err != nil {
			t.Fatalf("予期しないエラー: %v", err)
		}
		if !strings.Contains(got, `"alice"`) {
			t.Errorf("got %q, want object containing alice", got)
		}
		if strings.Contains(got, `"bob"`) {
			t.Errorf("got %q, don't want object containingbob", got)
		}
	})

	t.Run("ネストしたフィールドを返す", func(t *testing.T) {
		got, err := newProc(t).Filter(".users[0].name")
		if err != nil {
			t.Fatalf("予期しないエラー: %v", err)
		}
		if strings.TrimSpace(got) != `"alice"` {
			t.Errorf("got %q, want %q", got, `"alice"`)
		}
	})

	t.Run("存在しないキーはエラーを返す", func(t *testing.T) {
		_, err := newProc(t).Filter(".missing")
		if err == nil {
			t.Error("エラーが返ることを期待したが nil だった")
		}
	})

	t.Run("配列の範囲外インデックスはエラーを返す", func(t *testing.T) {
		_, err := newProc(t).Filter(".users[99]")
		if err == nil {
			t.Error("エラーが返ることを期待したが nil だった")
		}
	})

	t.Run("配列でないフィールドへのインデックスアクセスはエラーを返す", func(t *testing.T) {
		_, err := newProc(t).Filter(".count[0]")
		if err == nil {
			t.Error("エラーが返ることを期待したが nil だった")
		}
	})
}

func TestNavigate(t *testing.T) {
	t.Run("ドットのみでルートノードを返す", func(t *testing.T) {
		node, err := newProc(t).Navigate(".")
		if err != nil {
			t.Fatalf("予期しないエラー: %v", err)
		}
		m, err := node.Map()
		if err != nil {
			t.Fatalf("ルートはオブジェクトのはずだが Map() に失敗: %v", err)
		}
		if _, ok := m["users"]; !ok {
			t.Error(`ルートに "users" キーが存在しない`)
		}
	})

	t.Run("オブジェクトノードのキー一覧を取得できる", func(t *testing.T) {
		node, err := newProc(t).Navigate(".users[0]")
		if err != nil {
			t.Fatalf("予期しないエラー: %v", err)
		}
		m, err := node.Map()
		if err != nil {
			t.Fatalf("Map() に失敗: %v", err)
		}
		if _, ok := m["name"]; !ok {
			t.Error(`"name" キーが存在しない`)
		}
	})

	t.Run("存在しないパスはエラーを返す", func(t *testing.T) {
		_, err := newProc(t).Navigate(".missing")
		if err == nil {
			t.Error("エラーが返ることを期待したが nil だった")
		}
	})
}
