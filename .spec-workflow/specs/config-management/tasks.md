# タスク一覧 (Tasks Document) - config-management

- [ ] 1. 設定マネージャーの実装
  - File: `internal/config/manager.go`
  - ユーザー設定の読み込み（`LoadConfig`）および保存（`SaveConfig`）ロジックを実装する
  - OSごとの適切な設定ディレクトリ（`~/.config/lexi` など）を特定するロジックを含む
  - 目的: 設定の永続化を可能にするコア機能を提供する
  - _Leverage: internal/models/config.go_
  - _Requirements: 1_
  - _Prompt: Implement the task for spec config-management, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Backend Developer | Task: Implement LoadConfig and SaveConfig in internal/config/manager.go. Handle path calculation for user config directory using os.UserConfigDir() | Restrictions: Use standard libraries only where possible | Success: Config can be saved to and loaded from a local JSON file._

- [ ] 2. config コマンドの機能実装
  - File: `cmd/config.go`
  - `lexi config --lang` フラグにより設定を更新し保存するロジックを実装する
  - 現在の設定を表示する `show` サブコマンドを実装する
  - 目的: ユーザーがCLIから直接設定を操作できるようにする
  - _Leverage: internal/config/manager.go_
  - _Requirements: 2_
  - _Prompt: Implement the task for spec config-management, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go CLI Developer | Task: Complete the implementation of 'cmd/config.go' to update the language setting using Config Manager and provide a way to show current config | Restrictions: Validate language input (ja/en) | Success: 'lexi config --lang ja' persists the change to the config file._

- [ ] 3. グローバルフラグによる設定オーバーライドの統合
  - File: `cmd/root.go`
  - `--lang` 永続フラグを定義し、各実行時に最優先で適用されるように調整する
  - 目的: 特定の実行時のみ言語を切り替えられるようにする
  - _Leverage: cmd/root.go, internal/config/manager.go_
  - _Requirements: 3_
  - _Prompt: Implement the task for spec config-management, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go CLI Developer | Task: Add a persistent '--lang' flag to the root command. Update the initialization logic to prefer flag value over saved config | Success: '--lang en' works even if saved setting is 'ja'._
