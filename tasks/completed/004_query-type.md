---
status: done
---

## 目的
Query 型が rune 列でクエリ文字列を保持し、カーソル位置への挿入・削除ができる

## 完了条件
- [x] `Insert(r rune, idx int)` でカーソル位置に文字が挿入される
- [x] `Delete(idx int)` で指定位置の文字が削除される
- [x] 空の状態で `Delete` を呼んでもパニックしない
- [x] 日本語など Unicode 文字が正しく扱われる
- [x] `Set / Get / Length` が正しく動作する

## 実装メモ
- 配置: `internal/domain/query.go`
- slices.Insert / slices.Delete を使う（Go 1.21+）
