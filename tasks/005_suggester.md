---
status: pending
---

## 目的
Suggester が現在のクエリから親ノードのキー一覧を prefix でフィルタした補完候補を返せる

## 完了条件
- [ ] `query=".users.na"` で `["name"]` が返る
- [ ] `query="."` でルートの全キーが返る
- [ ] 現在ノードが配列・スカラーのとき空スライスが返る
- [ ] Navigate エラー時にパニックしない

## 実装メモ
- 配置: `internal/domain/suggester.go`
- JSONProcessor.Navigate() に依存（JX-003 完了後に実装）
- クエリの LastIndex(".") で parentQuery と prefix に分解
