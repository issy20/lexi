# 設計書 (Design Document) - explain-command

## 概要 (Overview)

この設計書は、`lexi explain` コマンドの実装詳細を定義します。このコマンドは、ユーザーが指定したコマンド名をデータベース（JSON）から検索し、詳細な情報を整形して表示します。また、出力が長い場合には自動的にページャーを起動します。

## ステアリング文書との整合性 (Steering Document Alignment)

### 技術標準 (tech.md)
- Cobraフレームワークを使用してサブコマンドを実装します。
- カラー出力や太字の装飾には、標準ライブラリまたは検討中の `pterm` のようなライブラリを利用する準備をします。
- `os/exec` を使用してシステムページャー（`less`など）を起動します。

### プロジェクト構造 (structure.md)
- `cmd/explain.go`: コマンド定義と引数処理。
- `internal/formatter/`: 出力の整形ロジック。
- `internal/pager/`: ページャー制御ロジック。

## コード再利用分析 (Code Reuse Analysis)

### 活用する既存コンポーネント
- **`internal/models`**: `Command` 構造体および `LoadCommands` 関数を使用してデータを取得します。

### 統合ポイント
- **Cobra**: `root` コマンドに `explain` サブコマンドを追加します。
- **System Pager**: OSの `LESS` 環境変数や `less`, `more` コマンドと統合します。

## アーキテクチャ (Architecture)

コマンド層、ロジック層（整形）、ユーティリティ層（ページャー）に分離します。

### モジュール設計の原則
- **Service Separation**: `cmd` パッケージはデータの流れを制御し、実際の整形（`formatter`）や出力制御（`pager`）は `internal` パッケージが担当します。

```mermaid
graph TD
    CLI[lexi explain] --> Cmd[cmd/explain.go]
    Cmd --> Loader[internal/models/loader.go]
    Loader --> Data[(commands.json)]
    Cmd --> Formatter[internal/formatter/formatter.go]
    Cmd --> Pager[internal/pager/pager.go]
    Pager --> Terminal[Terminal Output]
```

## コンポーネントとインターフェース (Components and Interfaces)

### Explain Command (cmd/explain.go)
- **目的:** ユーザー入力を受け取り、全体の処理フローを調整する。
- **依存関係:** `internal/models`, `internal/formatter`, `internal/pager`

### Formatter (internal/formatter/formatter.go)
- **目的:** `Command` 構造体をターミナル表示用に整形する。
- **インターフェース:** `FormatCommand(cmd models.Command) string`
- **詳細:** セクションごとに色付けやインデントを適用します。

### Pager (internal/pager/pager.go)
- **目的:** コンテンツの長さに基づき、適切にページャーを起動する。
- **インターフェース:** `Display(content string) error`
- **詳細:** `os/exec` を使用し、コンテンツを `less -R` (カラー維持) などにパイプします。

## データモデル (Data Models)

`internal/models/command.go` で定義済みのモデルをそのまま使用します。

## エラーハンドリング (Error Handling)

### エラーシナリオ
1. **コマンド未検出:**
   - **対処:** 「コマンド 'xxx' は見つかりませんでした」と表示し、ステータスコード 1 で終了します。
2. **ページャー起動失敗:**
   - **対処:** ページャーを介さず、直接標準出力にダンプします。

## テスト戦略 (Testing Strategy)

### ユニットテスト
- **Formatter Test:** 各セクションが期待通りに整形（色付け、インデント）されているかを確認します。
- **Search Logic Test:** `LoadCommands` から取得したデータに対して、正しいコマンドが抽出されるかを確認します。

### 統合テスト
- `lexi explain ls` を実行し、正しく整形された情報が表示（またはページャーが起動）されることを確認します。
