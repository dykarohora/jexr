---
status: pending
---

## 目的
Tab 補完で候補表示・循環・Enter 確定・ESC キャンセルができる

## 完了条件
- [ ] `.` の状態で Tab を押すとルートキーの候補が表示される
- [ ] `.na` の状態で Tab を押すと `na` に前方マッチするキーのみ候補に出る
- [ ] Tab 複数回で候補が循環する
- [ ] Enter で選択候補がクエリに反映される
- [ ] ESC でクエリが補完前に戻り、候補リストが消える
- [ ] JSON がオブジェクトでないとき候補が表示されない

## 実装メモ
- model に `inSuggestion / candidates / candidateIdx / queryBeforeSuggestion` を追加
- JX-005・JX-007 完了後に実装
