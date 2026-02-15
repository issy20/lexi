# タスク一覧 (Tasks Document) - develop-environment (Updated)

- [x] 1. Goモジュールの初期化と基本ディレクトリ構造の作成
- [x] 2. Cobraフレームワークの導入とルートコマンドの作成
- [x] 3. 初期データファイルの作成
- [x] 4. ビルドと基本動作の検証

- [x] 5. 多言語対応のためのディレクトリ構造再編 [Refactor]
  - File: `data/ja/`, `data/en/`, `internal/config/`
  - 既存の `data/commands.json` を `data/en/commands.json` に移動し、`data/ja/` ディレクトリを作成する
  - `internal/config/` ディレクトリを作成する
  - 目的: 多言語データ管理と設定保存のための基盤を整える
  - _Leverage: なし_
  - _Requirements: 1_
  - _Prompt: Implement the task for spec develop-environment, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Developer | Task: Reorganize the project structure by moving 'data/commands.json' to 'data/en/commands.json', creating 'data/ja/' directory, and creating 'internal/config/' directory as defined in the updated design | Restrictions: Ensure no data is lost during move | Success: Directory structure matches the updated design document. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 6. 設定管理サブコマンドの追加
  - File: `cmd/config.go`
  - 言語設定を表示・変更するための `config` サブコマンドを追加する
  - 目的: ユーザーが実行環境をカスタマイズできるようにする
  - _Leverage: cmd/root.go_
  - _Requirements: 2_
  - _Prompt: Implement the task for spec develop-environment, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go CLI Developer | Task: Create 'cmd/config.go' and register the 'config' subcommand to Cobra root. Implement basic logic to handle '--lang' flag | Restrictions: Follow Cobra patterns | Success: 'lexi config --help' displays correct information. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._
