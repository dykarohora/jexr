---
status: pending
---

## 目的
`--expand-depth N` CLI オプションでツリーの初期展開階層を指定できる

## 完了条件
- [ ] `jexr --expand-depth 1` で第 1 階層のみ展開した状態で起動する
- [ ] `jexr --expand-depth 0` で全ノードが折りたたまれた状態で起動する
- [ ] `jexr --expand-depth -1` で全ノードが展開された状態で起動する
- [ ] フラグ未指定時は `--expand-depth 2` と同じ動作になる

## 実装メモ
- `flag.IntVar(&expandDepth, "expand-depth", 2, "...")` で定義
- main.go で flag.Parse() 後に `domain.Build(jsonStr, expandDepth)` に渡す
- JX-010 完了後に実装可能
