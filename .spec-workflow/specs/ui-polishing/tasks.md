# タスク一覧 (Tasks Document) - ui-polishing

- [x] 1. pterm ライブラリの導入
  - File: `go.mod`
  - `pterm` ライブラリをプロジェクトの依存関係に追加する
  - 目的: モダンなCLI UIコンポーネントを使用可能にする
  - _Leverage: なし_
  - _Requirements: 全般_
  - _Prompt: Implement the task for spec ui-polishing, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Developer | Task: Add github.com/pterm/pterm as a dependency to the project using 'go get' and update go.mod | Restrictions: Ensure the version is compatible with the current Go version | Success: pterm is listed in go.mod and available for import. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 2. 共通テーマの定義
  - File: `internal/formatter/theme.go`
  - `pterm` を使用して、アプリケーション全体のカラーテーマ（Primary, Secondary, Header, Error等）を定義する
  - 目的: 視覚的一貫性を確保し、スタイルの管理を容易にする
  - _Leverage: なし_
  - _Requirements: 1_
  - _Prompt: Implement the task for spec ui-polishing, first run spec-workflow-guide to get the workflow guide then implement the task: Role: UI Developer | Task: Create internal/formatter/theme.go and define a set of pterm styles for Primary, Secondary, Header, Success, and Error as specified in the design document | Restrictions: Ensure styles are accessible and provide good contrast | Success: Theme variables are defined and exported. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 3. UI スタイルコンポーネントの実装
  - File: `internal/formatter/style.go`
  - `PrintHeader`, `PrintLogo` などの再利用可能な表示関数を実装する
  - `pterm` のテーブル機能やヘッダー機能を利用する
  - 目的: 構造化されたデータを美しく表示するための共通部品を提供する
  - _Leverage: internal/formatter/theme.go_
  - _Requirements: 2, 3_
  - _Prompt: Implement the task for spec ui-polishing, first run spec-workflow-guide to get the workflow guide then implement the task: Role: UI Developer | Task: Implement PrintHeader(title string), PrintLogo(), and other UI helper functions in internal/formatter/style.go using pterm and the defined theme | Restrictions: Use pterm's built-in components where possible | Success: UI helper functions are implemented and display correctly in a terminal. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 4. Formatter の刷新と各コマンドへの適用
  - File: `internal/formatter/formatter.go`, `cmd/explain.go`, `cmd/search.go`, `cmd/root.go`
  - 既存の `FormatCommand` を `pterm` ベースに更新し、各コマンドの出力を新しいスタイルに移行する
  - `search` 結果を `pterm` のテーブル形式で表示するように更新する
  - 目的: 全てのユーザー接点に新しいUIデザインを適用する
  - _Leverage: internal/formatter/style.go, internal/formatter/theme.go_
  - _Requirements: 1, 2_
  - _Prompt: Implement the task for spec ui-polishing, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Developer | Task: Refactor internal/formatter/formatter.go to use pterm for styling, and update explain.go and search.go to use the new UI styles and components (like tables for search results) | Restrictions: Maintain the same information output but with enhanced styling | Success: Commands output structured, styled information using the new theme. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 5. UI 関連のユニットテスト更新
  - File: `internal/formatter/formatter_test.go`
  - 新しい整形ロジックが正しく動作することを検証する
  - 目的: UIの変更による回帰バグを防ぎ、品質を維持する
  - _Leverage: internal/formatter/formatter.go_
  - _Requirements: 1, 2_
  - _Prompt: Implement the task for spec ui-polishing, first run spec-workflow-guide to get the workflow guide then implement the task: Role: QA Engineer | Task: Update unit tests in internal/formatter/formatter_test.go to verify that the pterm-based formatting works as expected | Restrictions: Focus on validating the structure and presence of expected styled content | Success: All UI-related tests pass. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._
