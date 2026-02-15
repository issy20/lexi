# タスク一覧 (Tasks Document) - ui-polishing (Updated)

- [x] 1. pterm ライブラリの導入
- [x] 2. 共通テーマの定義
- [x] 3. UI スタイルコンポーネントの実装
- [x] 4. Formatter の刷新と各コマンドへの適用
- [x] 5. UI 関連のユニットテスト更新

- [x] 6. I18n メッセージ管理の実装 [New]
  - File: `internal/formatter/i18n.go`
  - 日本語と英語のメッセージカタログ（マップ）を定義し、キーに基づいた翻訳取得関数を実装する
  - 目的: 全てのシステムメッセージを多言語対応にする
  - _Leverage: なし_
  - _Requirements: 4_
  - _Prompt: Implement the task for spec ui-polishing, first run spec-workflow-guide to get the workflow guide then implement the task: Role: UI/Localization Engineer | Task: Create internal/formatter/i18n.go and implement a simple message catalog for 'en' and 'ja'. Include keys for error messages, help text, and results count | Success: T("key", "ja") returns the Japanese translation._

- [x] 7. スタイルコンポーネントの多言語化 [Refactor]
  - File: `internal/formatter/style.go`
  - 各表示関数が `i18n` パッケージを使用して、動的にメッセージを取得するように更新する
  - 目的: ユーザー設定に合わせたUIフィードバックを提供する
  - _Leverage: internal/formatter/i18n.go_
  - _Requirements: 4_
  - _Prompt: Implement the task for spec ui-polishing, first run spec-workflow-guide to get the workflow guide then implement the task: Role: UI Developer | Task: Refactor helper functions in internal/formatter/style.go to use the i18n translation system. Pass the current language code to these functions | Success: UI elements like spinner messages change based on language setting._
