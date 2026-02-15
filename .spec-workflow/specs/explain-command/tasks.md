# タスク一覧 (Tasks Document) - explain-command (Updated)

- [x] 1. 出力整形ロジック (Formatter) の実装
- [x] 2. ページャー制御ロジック (Pager) の実装
- [x] 3. explain サブコマンドの実装
- [x] 4. Formatter のユニットテスト実装

- [x] 5. Formatter の多言語対応 [Refactor]
  - File: `internal/formatter/formatter.go`
  - セクションヘッダー（Usage, Options等）を、引数で渡された言語コードに応じて切り替えるように更新する
  - 目的: 出力のローカライズを完了させる
  - _Leverage: internal/formatter/formatter.go_
  - _Requirements: 1_
  - _Prompt: Implement the task for spec explain-command, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Developer | Task: Refactor 'FormatCommand' to support localization of section headers. Use a map or helper function to return headers based on the language code ('ja' or 'en') | Success: 'FormatCommand(cmd, "ja")' returns Japanese headers._

- [x] 6. explain コマンドの多言語データ取得への移行 [Refactor]
  - File: `cmd/explain.go`
  - `Config` から言語情報を取得し、`LoadCommands` に渡して言語別データを検索・表示するように更新する
  - 目的: 保存された設定に従って情報を表示する
  - _Leverage: internal/config/manager.go, internal/models/loader.go_
  - _Requirements: 1, 2_
  - _Prompt: Implement the task for spec explain-command, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go CLI Developer | Task: Update 'cmd/explain.go' to retrieve the current language setting and pass it to the loader and formatter. Ensure error messages are also localized | Success: Command output respects the saved language configuration._
