# Tasks Document: embed-data

- [x] 1. `LoadCommandsFromFS` 関数の追加（`internal/models/loader.go`）
  - File: `internal/models/loader.go`, `internal/models/loader_test.go`
  - `fs.FS` インターフェースからコマンドデータを読み込む `LoadCommandsFromFS(lang string, dataFS fs.FS) ([]Command, error)` 関数を追加する
  - 既存の JSON パースロジックを `parseCommands(data []byte) ([]Command, error)` プライベート関数に抽出し、`LoadCommands` と `LoadCommandsFromFS` の両方から利用する
  - 言語フォールバックロジック（指定言語 → 英語）を実装する
  - TDD: `testing/fstest.MapFS` を使用したテストを先に書く
  - Purpose: 埋め込み FS からデータを読み込む中核ロジックの実装
  - _Leverage: 既存の `LoadCommands`, `LoadCommandsForLang` のロジック_
  - _Requirements: 1, 2, 3_
  - _Prompt: Implement the task for spec embed-data, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Developer specializing in standard library and file system abstractions | Task: `internal/models/loader.go` に `LoadCommandsFromFS(lang string, dataFS fs.FS) ([]Command, error)` 関数を追加する。既存の `LoadCommands` 内の JSON パース処理を `parseCommands(data []byte) ([]Command, error)` プライベート関数に抽出し、`LoadCommands` と `LoadCommandsFromFS` の両方から利用する。`LoadCommandsFromFS` は `fs.FS` 内の `data/<lang>/commands.json` を読み込み、見つからない場合は `data/en/commands.json` にフォールバックする。TDD で `testing/fstest.MapFS` を使ったテストを先に書くこと。fs.FS のパスは常にスラッシュ区切り（`path.Join` を使用）。 | Restrictions: 既存の `LoadCommands` と `LoadCommandsForLang` のシグネチャを変更しない。既存テストが壊れないようにする。 | Success: `LoadCommandsFromFS` が正常に動作し、全テストがパスする。 | Instructions: tasks.md で当タスクを `[-]` に更新してから実装開始。完了後 `log-implementation` で記録し、`[x]` に更新する。_

- [x] 2. `main.go` に `embed.FS` を宣言し `cmd` パッケージに渡す
  - File: `main.go`, `cmd/root.go`
  - `main.go` に `//go:embed data` ディレクティブと `embed.FS` 変数を追加する
  - `cmd/root.go` に `var DataFS fs.FS` パッケージ変数を追加する
  - `main.go` の `main()` で `cmd.DataFS = dataFS` を設定してから `cmd.Execute()` を呼び出す
  - Purpose: 埋め込みデータを `cmd` パッケージに受け渡す基盤の構築
  - _Leverage: 既存の `main.go`, `cmd/root.go`_
  - _Requirements: 1_
  - _Prompt: Implement the task for spec embed-data, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Developer | Task: `main.go` に `//go:embed data` ディレクティブと `var dataFS embed.FS` を追加する。`cmd/root.go` に `var DataFS fs.FS` パッケージ変数を追加する。`main.go` の `main()` 関数で `cmd.DataFS = dataFS` を設定した後に `cmd.Execute()` を呼び出す。 | Restrictions: `cmd.Execute()` の前に必ず `DataFS` を設定する。既存の `rootCmd` の設定を変更しない。 | Success: `go build` が成功し、`embed.FS` がバイナリに組み込まれる。 | Instructions: tasks.md で当タスクを `[-]` に更新してから実装開始。完了後 `log-implementation` で記録し、`[x]` に更新する。_

- [x] 3. `cmd/explain.go` と `cmd/search.go` を埋め込みデータ使用に更新
  - File: `cmd/explain.go`, `cmd/search.go`
  - `explain.go`: `getBaseDir()` 関数を削除し、`models.LoadCommandsForLang(lang, getBaseDir())` を `models.LoadCommandsFromFS(lang, DataFS)` に置き換える
  - `search.go`: 同様に `models.LoadCommandsFromFS(lang, DataFS)` に置き換える
  - `explain.go` から不要になった `os`, `path/filepath` のインポートを削除する
  - Purpose: 呼び出し元をファイルシステム依存から埋め込みデータ依存に移行
  - _Leverage: タスク 1 の `LoadCommandsFromFS`, タスク 2 の `DataFS`_
  - _Requirements: 1, 3_
  - _Prompt: Implement the task for spec embed-data, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Developer | Task: `cmd/explain.go` から `getBaseDir()` 関数を削除し、`models.LoadCommandsForLang(lang, getBaseDir())` の呼び出しを `models.LoadCommandsFromFS(lang, DataFS)` に置き換える。`cmd/search.go` でも同様に `models.LoadCommandsFromFS(lang, DataFS)` に置き換える。不要なインポート（`os`, `path/filepath`）を削除する。 | Restrictions: コマンドの動作ロジック（findCommand, findSimilarCommands, 検索処理など）は変更しない。 | Success: `go build` が成功し、`lexi explain ls` と `lexi search list files` が正常に動作する。 | Instructions: tasks.md で当タスクを `[-]` に更新してから実装開始。完了後 `log-implementation` で記録し、`[x]` に更新する。_

- [x] 4. `data_test.go` に埋め込みデータのテストを追加
  - File: `internal/models/data_test.go`
  - 埋め込み FS を使った `LoadCommandsFromFS` のインテグレーションテストを追加する
  - `getDataFilePath` の相対パス解決ロジックは既存テストのために維持する
  - 新しいテスト: 埋め込みデータから全言語のコマンドが正しく読み込めることを確認
  - Purpose: 埋め込みデータの整合性を検証するテストの追加
  - _Leverage: 既存の `data_test.go` のテストパターン, タスク 1 の `LoadCommandsFromFS`_
  - _Requirements: 2_
  - _Prompt: Implement the task for spec embed-data, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Go Test Engineer | Task: `internal/models/data_test.go` に `LoadCommandsFromFS` を使ったテストを追加する。`testing/fstest.MapFS` またはプロジェクトルートの `data/` ディレクトリを `os.DirFS` で参照してテストする。テスト内容: (1) 英語データの読み込み (2) 日本語データの読み込み (3) 言語フォールバック。既存テストは変更しない。 | Restrictions: 既存の `getDataFilePath` ベースのテストを削除・変更しない。 | Success: 新しいテストがパスし、既存テストもすべてパスする。 | Instructions: tasks.md で当タスクを `[-]` に更新してから実装開始。完了後 `log-implementation` で記録し、`[x]` に更新する。_

- [x] 5. ビルド・動作確認
  - `go build` でバイナリをビルドし、`/tmp/lexi` にコピーして `data/` ディレクトリなしで動作確認する
  - `go test ./...` で全テストがパスすることを確認する
  - Purpose: エンドツーエンドの動作確認
  - _Requirements: 1, 2, 3_
  - _Prompt: Implement the task for spec embed-data, first run spec-workflow-guide to get the workflow guide then implement the task: Role: QA Engineer | Task: (1) `go test ./...` で全テストがパスすることを確認 (2) `go build -o /tmp/lexi` でビルド (3) `/tmp/lexi explain ls` が正常動作することを確認 (4) `/tmp/lexi --lang ja explain ls` が日本語で表示されることを確認 (5) `/tmp/lexi search list files` が正常動作することを確認。 | Restrictions: テスト失敗やビルドエラーがあれば修正してから完了とする。 | Success: 全テストパス、バイナリが `data/` なしの環境で正常動作する。 | Instructions: tasks.md で当タスクを `[-]` に更新してから実装開始。完了後 `log-implementation` で記録し、`[x]` に更新する。_
