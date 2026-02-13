# タスク一覧 (Tasks Document) - fuzzy-search

- [x] 1. 曖昧検索アルゴリズム（レーベンシュタイン距離）の実装
  - File: `internal/search/fuzzy.go`
  - 2つの文字列間のレーベンシュタイン距離を計算する `CalculateDistance` 関数を実装する
  - 指定された閾値に基づいて類似する文字列を抽出する `FindSimilar` 関数を実装する
  - 目的: 文字列の類似度を測定するためのコアアルゴリズムを提供する
  - _Leverage: なし_
  - _Requirements: 1_
  - _Prompt: Implement the task for spec fuzzy-search, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Developer | Task: Implement CalculateDistance(s1, s2 string) int and FindSimilar(target string, candidates []string, threshold int) []string in internal/search/fuzzy.go using the Levenshtein distance algorithm | Restrictions: Optimize for performance with small to medium strings | Success: Algorithm correctly calculates edit distance and filters candidates based on threshold. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 2. 検索エンジンへの曖昧一致スコアリングの統合
  - File: `internal/search/engine.go`
  - 既存のスコアリングロジックに曖昧一致による加点（例：キーワード不一致でも類似度が高い場合にスコアリング）を追加する
  - `internal/search/fuzzy.go` の機能を利用する
  - 目的: `search` コマンドにおいて、タイポがあっても関連コマンドが表示されるようにする
  - _Leverage: internal/search/fuzzy.go, internal/search/engine.go_
  - _Requirements: 3_
  - _Prompt: Implement the task for spec fuzzy-search, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Search Engineer | Task: Integrate fuzzy matching into the existing search engine scoring logic in internal/search/engine.go. Use internal/search/fuzzy.go to add scores for candidates that have high similarity even if they don't have a substring match | Restrictions: Maintain the priority: Exact > Substring > Fuzzy | Success: Search results include relevant candidates with minor typos. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 3. explain コマンドへの「もしかして」機能の統合
  - File: `cmd/explain.go`
  - 指定されたコマンドが見つからない場合、曖昧検索を実行して類似したコマンドを提案するロジックを追加する
  - 目的: `explain` コマンドにおいて、入力ミス時にユーザーを正しいコマンドへ導く
  - _Leverage: internal/search/fuzzy.go, internal/models/loader.go_
  - _Requirements: 2_
  - _Prompt: Implement the task for spec fuzzy-search, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go CLI Developer | Task: Update cmd/explain.go to use the fuzzy search logic when a command is not found. Display a "Did you mean: `<suggested_name>`?" message if a highly similar command exists | Restrictions: Follow the UX requirements for suggestions | Success: 'lexi explain grpe' suggests 'grep'. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 4. 曖昧検索ロジックのユニットテスト実装
  - File: `internal/search/fuzzy_test.go`
  - レーベンシュタイン距離の計算および候補抽出の正確性を検証するテストを記述する
  - 目的: アルゴリズムの正確性とエッジケースへの対応を保証する
  - _Leverage: internal/search/fuzzy.go_
  - _Requirements: 1_
  - _Prompt: Implement the task for spec fuzzy-search, first run spec-workflow-guide to get the workflow guide then implement the task: Role: QA Engineer | Task: Create unit tests for CalculateDistance and FindSimilar in internal/search/fuzzy_test.go covering various string patterns and typo scenarios | Restrictions: Include edge cases like empty strings or very different strings | Success: All fuzzy matching tests pass. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._
