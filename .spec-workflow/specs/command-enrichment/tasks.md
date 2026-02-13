# タスク一覧 (Tasks Document) - command-enrichment

- [x] 1. データバリデーションテストの作成
  - File: `internal/models/data_test.go`
  - `data/commands.json` の各項目が必須フィールド（name, description, usage, examples, keywords）をすべて持っているか、およびJSONが有効かを検証するテストを実装する
  - 目的: データの拡充作業中に誤った形式のデータが混入するのを防ぐ
  - _Leverage: internal/models/command.go, internal/models/loader.go_
  - _Requirements: 2_
  - _Prompt: Implement the task for spec command-enrichment, first run spec-workflow-guide to get the workflow guide then implement the task: Role: QA Engineer | Task: Create a validation test in internal/models/data_test.go that reads data/commands.json and ensures every command entry has non-empty required fields: name, description, usage, examples, and keywords | Restrictions: Must fail if any required field is missing or empty | Success: Test correctly identifies invalid data entries in commands.json. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 2. ファイル・ディレクトリ操作およびテキスト処理コマンドの追加
  - File: `data/commands.json`
  - 主要なファイル操作（cp, mv, rm, mkdir, find等）およびテキスト処理（grep, sed, awk, cat, tail等）の計20件以上のコマンドを追加する
  - 目的: 最も頻繁に使用されるコマンド群を網羅する
  - _Leverage: なし_
  - _Requirements: 1, 2, 3_
  - _Prompt: Implement the task for spec command-enrichment, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Technical Writer | Task: Add at least 20 commands covering File/Directory operations and Text Processing to data/commands.json. Ensure each has 3-5 options, 2-3 examples, and 5+ keywords in both English and Japanese | Restrictions: Maintain strict JSON syntax | Success: commands.json contains the new commands with high-quality descriptions. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 3. システム管理、ネットワーク、およびその他の重要コマンドの追加
  - File: `data/commands.json`
  - システム管理（ps, top, kill等）、ネットワーク（ip, curl, ssh等）、権限管理、アーカイブ等の計30件以上のコマンドを追加する
  - 目的: 幅広いユースケースに対応できる実用的なデータベースを完成させる
  - _Leverage: なし_
  - _Requirements: 1, 2, 3_
  - _Prompt: Implement the task for spec command-enrichment, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Technical Writer | Task: Add at least 30 commands covering System/Process management, Networking, Permissions, and Archiving to data/commands.json. Follow the same quality standards as previous tasks | Restrictions: Ensure no duplicate command names | Success: commands.json reaches a total of 50+ high-quality command entries. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._

- [x] 4. 最終バリデーションと検索性の検証
  - File: なし
  - 作成したバリデーションテストを実行し、すべてのデータが正常であることを確認する
  - 実際のコマンド（explain, search）を使用して、主要なキーワードで期待通りにヒットするか目視確認する
  - 目的: 公開可能な品質であることを保証する
  - _Leverage: internal/models/data_test.go_
  - _Requirements: 2, 3_
  - _Prompt: Implement the task for spec command-enrichment, first run spec-workflow-guide to get the workflow guide then implement the task: Role: QA Engineer | Task: Run the data validation tests and manually verify search results for 10 common use cases (e.g., searching for "search" or "権限") to ensure high relevance | Restrictions: All tests must pass | Success: Database is verified as accurate, complete, and highly searchable. Instructions: Set this task to in-progress [-] in tasks.md, log implementation with log-implementation tool after completion, then mark as complete [x] in tasks.md._
