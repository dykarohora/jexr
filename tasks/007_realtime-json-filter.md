---
status: pending
---

## 目的
クエリを変更するたびに JSON 表示ペインがリアルタイムで更新される

## 完了条件
- [ ] 文字入力・削除のたびに JSON ペインがリアルタイムで更新される
- [ ] クエリが不正なとき JSON ペインにエラーメッセージが赤字で表示される
- [ ] クエリを消して `.` に戻ると元の JSON 全体が表示される

## 実装メモ
- model に `filteredJSON string` と `jsonError string` を追加
- Update 内でクエリ変更後に applyFilter() を呼ぶ
- JX-006 完了後に実装
