---
status: pending
---

## 目的
JSON 表示ペインを Ctrl+J / Ctrl+K でスクロールできる

## 完了条件
- [ ] 縦に長い JSON で Ctrl+J を押すと表示が 1 行下にスクロールする
- [ ] 先頭で Ctrl+K を押しても `jsonOffset` が 0 のまま安定する
- [ ] クエリが変わって JSON が更新されると `jsonOffset` が 0 にリセットされる
- [ ] スクロール後にクエリ行が JSON で上書きされない

## 実装メモ
- model に `jsonOffset int` を追加
- View では filteredJSON を改行分割して jsonOffset 行目から表示
- JX-007 完了後に実装
