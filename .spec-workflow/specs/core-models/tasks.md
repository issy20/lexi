# タスク一覧 (Tasks Document) - core-models

- [x] 1. データ構造（構造体）の定義
  - File: `internal/models/command.go`
  - `Command`, `Option`, `Example` 構造体を定義する
  - `encoding/json` タグを適切に付与する
  - 目的: アプリケーション全体で使用する標準的なデータ構造を確立する
  - _Leverage: なし_
  - _Requirements: 1_
  - _Prompt: Implement the task for spec core-models, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Developer | Task: Define Command, Option, and Example structs in internal/models/command.go with appropriate JSON tags as specified in the design document | Restrictions: Follow Go naming conventions and the data structure defined in SPECIFICATION.md | Success: Structs are correctly defined and exported. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 2. データ読み込みロジックの実装
  - File: `internal/models/loader.go`
  - JSONファイルからデータを読み込み、`Command` 構造体のスライスに変換する `LoadCommands` 関数を実装する
  - ファイル未検出や形式不正などのエラーハンドリングを行う
  - 目的: 外部ソースからデータを取得し、プログラム内で扱えるようにする
  - _Leverage: internal/models/command.go_
  - _Requirements: 2_
  - _Prompt: Implement the task for spec core-models, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Backend Developer | Task: Implement LoadCommands(path string) ([]Command, error) in internal/models/loader.go to read and parse the commands.json file | Restrictions: Use standard libraries (os, encoding/json), ensure robust error handling | Success: Function correctly reads and parses valid JSON into the defined structs. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 3. ユニットテストの実装
  - File: `internal/models/loader_test.go`
  - `LoadCommands` 関数の正常系（有効なJSON）および異常系（ファイルなし、不正な形式）のテストを記述する
  - 目的: 読み込みロジックの信頼性を確保し、バグの混入を防ぐ
  - _Leverage: internal/models/loader.go_
  - _Requirements: 2_
  - _Prompt: Implement the task for spec core-models, first run spec-workflow-guide to get the workflow guide then implement the task: Role: QA Engineer | Task: Create unit tests for LoadCommands in internal/models/loader_test.go covering success and error scenarios (file not found, invalid JSON) | Restrictions: Use standard Go testing package | Success: All tests pass with good coverage. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._
