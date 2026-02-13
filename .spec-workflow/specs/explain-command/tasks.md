# タスク一覧 (Tasks Document) - explain-command

- [x] 1. 出力整形ロジック (Formatter) の実装
  - File: `internal/formatter/formatter.go`
  - `Command` 構造体を受け取り、ターミナル表示用に整形された文字列を返す `FormatCommand` 関数を実装する
  - セクションヘッダーの強調、インデント、使用例のハイライト処理を含む
  - 目的: ユーザーに読みやすい形式でコマンド情報を提供する
  - _Leverage: internal/models/command.go_
  - _Requirements: 3_
  - _Prompt: Implement the task for spec explain-command, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Developer | Task: Implement FormatCommand(cmd models.Command) string in internal/formatter/formatter.go to format command data for terminal output with bold headers and proper indentation as specified in the design | Restrictions: Follow the formatting requirements in explain-command requirements, use standard ANSI escape codes for styling if not using a library | Success: Function returns a correctly formatted and styled string for any given Command. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 2. ページャー制御ロジック (Pager) の実装
  - File: `internal/pager/pager.go`
  - 文字列を受け取り、必要に応じてシステムページャー（lessなど）を起動して表示する `Display` 関数を実装する
  - ターミナルの高さを取得し、コンテンツが収まらない場合にのみページャーを使用する
  - 目的: 長い出力に対する快適な閲覧体験を提供する
  - _Leverage: なし_
  - _Requirements: 4_
  - _Prompt: Implement the task for spec explain-command, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go System Developer | Task: Implement Display(content string) error in internal/pager/pager.go using os/exec to pipe content to 'less -R' if it exceeds terminal height | Restrictions: Ensure ANSI color codes are preserved in the pager, handle cases where less is not available gracefully | Success: Function correctly triggers a pager for long content and maintains styling. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 3. explain サブコマンドの実装
  - File: `cmd/explain.go`
  - `lexi explain <command_name>` コマンドを追加する
  - `internal/models` を使用してデータを検索し、`formatter` と `pager` を組み合わせて結果を表示する
  - 目的: 順引き機能のメインエントリーポイントを完成させる
  - _Leverage: cmd/root.go, internal/models/loader.go, internal/formatter/formatter.go, internal/pager/pager.go_
  - _Requirements: 1, 2_
  - _Prompt: Implement the task for spec explain-command, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go CLI Developer | Task: Create cmd/explain.go, add the explain subcommand to Cobra root, and implement the logic to search for a command by name and display its details following requirements 1 and 2 | Restrictions: Implement proper error handling for missing commands, follow existing Cobra patterns | Success: 'lexi explain ls' displays formatted information or an appropriate error if not found. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 4. Formatter のユニットテスト実装
  - File: `internal/formatter/formatter_test.go`
  - 様々なデータパターン（オプションあり/なし、例あり/なし等）に対して、整形結果が正しいか検証する
  - 目的: 出力整形ロジックの正確性を保証する
  - _Leverage: internal/formatter/formatter.go_
  - _Requirements: 3_
  - _Prompt: Implement the task for spec explain-command, first run spec-workflow-guide to get the workflow guide then implement the task: Role: QA Engineer | Task: Create unit tests for FormatCommand in internal/formatter/formatter_test.go covering different Command data structures | Restrictions: Verify that ANSI codes and indentation are correctly applied | Success: All tests pass, ensuring reliable output formatting. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._
