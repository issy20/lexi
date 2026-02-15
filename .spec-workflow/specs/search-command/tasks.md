# タスク一覧 (Tasks Document) - search-command (Updated)

- [x] 1. 検索エンジン (Search Engine) の実装
- [x] 2. search サブコマンドの実装
- [x] 3. 検索エンジンのユニットテスト実装

- [x] 4. 多言語検索への対応 [Refactor]
  - File: `cmd/search.go`
  - `Config` から言語情報を取得し、適切なデータセットを対象に検索を実行するように更新する
  - 目的: 保存された設定に従ってコマンドを検索する
  - _Leverage: internal/config/manager.go, internal/search/engine.go_
  - _Requirements: 1_
  - _Prompt: Implement the task for spec search-command, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go CLI Developer | Task: Update 'cmd/search.go' to retrieve current language setting and perform search against the language-specific data | Success: Search respects user language setting._

- [x] 5. クロスランゲージ検索の検証テスト [New]
  - File: `internal/search/engine_test.go`
  - 日本語データに英語キーワードが含まれている場合に、正しくヒットすることを検証するテストを追加する
  - 目的: 要件 2 の実現を確認する
  - _Leverage: internal/search/engine.go_
  - _Requirements: 2_
  - _Prompt: Implement the task for spec search-command, first run spec-workflow-guide to get the workflow guide then implement the task: Role: QA Engineer | Task: Add tests to verify cross-language search. Ensure that English keywords in a Japanese dataset lead to correct results | Success: Tests pass for English keywords against Japanese commands._
