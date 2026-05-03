---
status: pending
---

## 目的
Bubble Tea / Lipgloss を導入し、"Hello, jexr" を表示して Ctrl+C で終了できる

## 完了条件
- [ ] `go mod init jexr` でモジュールが作成されている
- [ ] `go get github.com/charmbracelet/bubbletea` / `lipgloss` が追加されている
- [ ] `go run .` で起動し "Hello, jexr" が表示される
- [ ] Ctrl+C でターミナルが元の状態に戻って正常終了する
- [ ] 終了後にターミナルが TUI モードのままにならない

## 実装メモ
- internal/domain / app / ui の空ディレクトリも作成しておく
- Model / Update / View の最小実装のみ（ロジックは後のタスクで追加）
