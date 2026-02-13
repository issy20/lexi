# タスク一覧 (Tasks Document) - search-command

- [x] 1. 検索エンジン (Search Engine) の実装
  - File: `internal/search/engine.go`
  - `SearchResult` 構造体を定義する
  - キーワードに基づいてコマンドを検索し、スコアリングしてソートする `Search` 関数を実装する
  - 設計書に基づいた重み付け（Name: 100/50/20, Keywords: 40/10, Description: 5）を適用する
  - 目的: 関連性の高い検索結果を提供するためのコアロジックを確立する
  - _Leverage: internal/models/command.go_
  - _Requirements: 1, 2_
  - _Prompt: Implement the task for spec search-command, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Developer | Task: Implement the Search function and SearchResult struct in internal/search/engine.go following the scoring logic defined in the design document | Restrictions: Must support AND search for multiple keywords, use case-insensitive matching | Success: Search function returns sorted results based on the defined weights. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 2. search サブコマンドの実装
  - File: `cmd/search.go`
  - `lexi search <keywords>` コマンドを追加する
  - `internal/models` でデータを読み込み、`internal/search` を呼び出して結果を取得し、ターミナルにリスト表示する
  - 目的: 逆引き検索機能のユーザーインターフェースを完成させる
  - _Leverage: cmd/root.go, internal/models/loader.go, internal/search/engine.go_
  - _Requirements: 1, 3, 4_
  - _Prompt: Implement the task for spec search-command, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go CLI Developer | Task: Create cmd/search.go, register the search subcommand, and implement the logic to handle user input, call the search engine, and display results in the 'Name: Description' format | Restrictions: Handle "no results found" cases gracefully, follow existing Cobra patterns | Success: 'lexi search list files' displays relevant commands in the correct order. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 3. 検索エンジンのユニットテスト実装
  - File: `internal/search/engine_test.go`
  - 様々なキーワードとデータセットに対して、正しいスコアリングと順序で結果が返されるか検証する
  - AND検索のロジックが正しく機能しているか確認する
  - 目的: 検索品質の正確性と安定性を保証する
  - _Leverage: internal/search/engine.go_
  - _Requirements: 2_
  - _Prompt: Implement the task for spec search-command, first run spec-workflow-guide to get the workflow guide then implement the task: Role: QA Engineer | Task: Create unit tests for the Search function in internal/search/engine_test.go covering various scoring scenarios and multi-keyword AND logic | Restrictions: Test both exact and partial matches | Success: All tests pass, confirming the accuracy of the search and scoring logic. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._
