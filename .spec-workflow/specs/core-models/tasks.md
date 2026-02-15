# タスク一覧 (Tasks Document) - core-models (Updated)

- [x] 1. データ構造（構造体）の定義
- [x] 2. データ読み込みロジックの実装
- [x] 3. ユニットテストの実装

- [x] 4. 多言語対応のための読み込みロジック更新 [Refactor]
  - File: `internal/models/loader.go`
  - `LoadCommands` 関数を、言語コードを引数に取るように変更し、`data/<lang>/commands.json` を読み込むように更新する
  - デフォルト言語（en）へのフォールバックを実装する
  - 目的: 設定に応じたデータを動的に取得できるようにする
  - _Leverage: internal/models/command.go_
  - _Requirements: 2_
  - _Prompt: Implement the task for spec core-models, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Backend Developer | Task: Update 'LoadCommands' in 'internal/models/loader.go' to accept a language string and load data from `data/<lang>/commands.json`. Implement fallback to 'en' if the specified language file is missing | Restrictions: Maintain backward compatibility where possible | Success: Data is loaded from the correct directory based on language. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 5. 設定モデル (Config) の追加
  - File: `internal/models/config.go`
  - `language` フィールドを持つ `Config` 構造体を定義する
  - 目的: ユーザー設定を表現する統一されたモデルを提供する
  - _Leverage: なし_
  - _Requirements: 3_
  - _Prompt: Implement the task for spec core-models, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Developer | Task: Create 'internal/models/config.go' and define the 'Config' struct with a 'Language' field | Restrictions: Include JSON tags | Success: Config struct is defined and ready for use. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._
