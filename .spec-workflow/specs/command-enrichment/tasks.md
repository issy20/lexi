# タスク一覧 (Tasks Document) - command-enrichment (Updated)

- [x] 1. データバリデーションテストの作成
- [x] 2. ファイル・ディレクトリ操作およびテキスト処理コマンドの追加
- [x] 3. システム管理、ネットワーク、およびその他の重要コマンドの追加
- [x] 4. 最終バリデーションと検索性の検証

- [ ] 5. データの多言語分離と拡充 [Refactor]
  - File: `data/ja/commands.json`, `data/en/commands.json`
  - 既存のデータを `en` と `ja` に適切に分離・翻訳し、それぞれのディレクトリに配置する
  - 日本語データには英語キーワードを積極的に追加する
  - 目的: 多言語サポートのための実データを準備する
  - _Leverage: なし_
  - _Requirements: 1, 2, 3_
  - _Prompt: Implement the task for spec command-enrichment, first run spec-workflow-guide to get the workflow guide then implement the task: Role: Localization Expert | Task: Split and translate the existing command data into 'data/ja/commands.json' and 'data/en/commands.json'. Ensure 'ja' entries contain relevant English keywords | Success: Both language files are populated and valid._

- [ ] 6. 多言語データ整合性テストの更新 [Refactor]
  - File: `internal/models/data_test.go`
  - 両方のディレクトリの JSON ファイルを検証するようにテストを更新する
  - 目的: 複数ファイル運用時のデータ品質を維持する
  - _Leverage: internal/models/data_test.go_
  - _Requirements: 2_
  - _Prompt: Implement the task for spec command-enrichment, first run spec-workflow-guide to get the workflow guide then implement the task: Role: QA Engineer | Task: Update the data validation tests to check both 'data/ja/commands.json' and 'data/en/commands.json'. Verify that they have consistent structures | Success: Validation tests cover all data files._
