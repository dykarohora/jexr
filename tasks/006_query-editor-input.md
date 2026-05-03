---
status: pending
---

## 目的
クエリエディタペインで文字入力・Backspace・←→カーソル移動ができる

## 完了条件
- [ ] 文字入力するとクエリエディタペインに反映される
- [ ] Backspace でカーソル左の文字が削除される
- [ ] ← / → （および Ctrl+B / Ctrl+F）でカーソルが移動し、カーソル位置に文字が挿入される
- [ ] 日本語入力が文字化けしない
- [ ] カーソルがクエリ長を超えない

## 実装メモ
- model に `query *domain.Query` と `cursorIdx int` を追加
- tea.KeyMsg の KeyRunes / KeyBackspace / KeyLeft / KeyRight / KeyCtrlB / KeyCtrlF を処理
- JX-003・JX-004 完了後に実装
