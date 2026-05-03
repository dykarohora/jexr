---
status: pending
---

## 目的
ターミナルをリサイズしてもレイアウトが崩れず各ペインが追従する

## 完了条件
- [ ] ターミナルを縮小してもレイアウトが崩れない
- [ ] ターミナルを拡大すると各ペインが広がる
- [ ] リサイズ後に文字が欠けたり枠線が重なったりしない

## 実装メモ
- tea.WindowSizeMsg を Update で受け取り model.width / height を更新
- ペイン幅: leftW = width * 7 / 10、rightW = width - leftW - 2
- JX-002 で既に WindowSizeMsg を処理しているが、全ペインへの反映を確認
