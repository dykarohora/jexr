---
status: pending
---

## 目的
TreeBuilder が JSON 文字列から expandDepth に応じた初期展開状態の TreeNode ツリーを構築できる

## 完了条件
- [ ] `expandDepth=2` で第 2 階層まで `Expanded=true` になる
- [ ] `expandDepth=0` で root 以外すべて `Expanded=false` になる
- [ ] `expandDepth=-1` で全ノード `Expanded=true` になる
- [ ] 不正な JSON を渡すとエラーが返り、パニックしない

## 実装メモ
- 配置: `internal/domain/tree_builder.go`
- NodeKind（NodeObject / NodeArray / NodeScalar）と TreeNode 型もここで定義
- encoding/json で Unmarshal して再帰的に TreeNode を構築
- デフォルト値は main.go 側で 2 を渡す（JX-017 で CLI フラグ化）
