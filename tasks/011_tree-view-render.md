---
status: pending
---

## 目的
TreeView が展開済みノードをフラット化し、インデントと ▼/▶ アイコンつきで描画できる

## 完了条件
- [ ] 展開中の Object/Array ノードは `▼`、折りたたみ中は `▶` が表示される
- [ ] 深さに応じて 2 スペースでインデントされる
- [ ] Scalar ノードは `key: value` 形式で表示される
- [ ] 折りたたんだノードの子ノードが表示されない

## 実装メモ
- `Flatten(root *TreeNode) []*TreeNode` と `RenderNode(node, depth) string` を実装
- 配置: `internal/ui/tree_view.go`
- JX-010 完了後に実装
