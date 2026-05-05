---
status: done
---

## 目的
JSONProcessor が stdin の JSON をパースし、ドットパス記法でフィルタリングした結果を返せる

## 完了条件
- [x] `Filter(".")` でルート JSON 全体が整形済み文字列で返る
- [x] `Filter(".users[0].name")` でネストしたフィールドが返る
- [x] 存在しないキーを指定するとエラーが返り、パニックしない
- [x] `.` だけの入力でパニックしない
- [x] `Navigate(query)` がノード探索の内部ロジックとして切り出されている（Suggester と共用）

## 実装メモ
- 配置: `internal/domain/json_processor.go`
- github.com/bitly/go-simplejson でパース
- github.com/json-iterator/go で MarshalIndent
- Navigate() は Suggester（JX-005）が依存するため必ず切り出す
