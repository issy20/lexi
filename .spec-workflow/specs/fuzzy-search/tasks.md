# タスク一覧 (Tasks Document) - fuzzy-search (Updated)

- [x] 1. 曖昧検索アルゴリズム（レーベンシュタイン距離）の実装
- [x] 2. 検索エンジンへの曖昧一致スコアリングの統合
- [x] 3. explain コマンドへの「もしかして」機能の統合
- [x] 4. 曖昧検索ロジックのユニットテスト実装

- [x] 5. 「もしかして」メッセージの多言語化 [Refactor]
  - File: `cmd/explain.go`
  - 提案メッセージを `internal/formatter/i18n.go` から取得するように更新する
  - 目的: ユーザーの言語設定に合わせた親切なフィードバックを提供する
  - _Leverage: internal/formatter/i18n.go_
  - _Requirements: 2_
  - _Prompt: Implement the task for spec fuzzy-search, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go CLI Developer | Task: Refactor the "Did you mean" suggestion in 'cmd/explain.go' to use localized messages from the i18n system | Success: Suggestion message changes based on language._
