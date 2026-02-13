# 設計書 (Design Document) - ui-polishing

## 概要 (Overview)

この設計書は、`lexi` CLIアプリケーションの視覚的な質を向上させるための設計詳細を定義します。`pterm` ライブラリを活用した共通テーマの確立、`explain` および `search` コマンドの出力整形の高度化、およびブランド要素（ロゴ、スタイル）の導入を対象とします。

## ステアリング文書との整合性 (Steering Document Alignment)

### 技術標準 (tech.md)
- 検討中であった `pterm` ライブラリを正式に採用し、カラー、スタイル、テーブル、スピナーなどのUI要素を実装します。
- カラー表示がサポートされていない環境への対応も `pterm` の機能を利用して行います。

### プロジェクト構造 (structure.md)
- `internal/formatter/theme.go`: アプリケーション全体のスタイルとカラーテーマを定義します。
- `internal/formatter/style.go`: 特定のUIコンポーネント（ヘッダー、リスト等）の表示ロジック。

## コード再利用分析 (Code Reuse Analysis)

### 活用する既存コンポーネント
- **`internal/formatter`**: `explain-command` で作成した既存の整形ロジックを `pterm` ベースに刷新します。

### 統合ポイント
- **`cmd/explain.go`, `cmd/search.go`**: 新しいテーマとスタイルを適用するように更新します。

## アーキテクチャ (Architecture)

テーマ設定を中央集約し、各コマンドからは抽象化されたスタイルを呼び出す形にします。

### モジュール設計の原則
- **Theme Centralization**: 全ての色やスタイルは `theme.go` で定義された変数を経由して使用し、ハードコードを避けます。

```mermaid
graph TD
    Theme[internal/formatter/theme.go] --> Styles[internal/formatter/style.go]
    Styles --> Explain[cmd/explain.go]
    Styles --> Search[cmd/search.go]
    Styles --> Root[cmd/root.go]
```

## コンポーネントとインターフェース (Components and Interfaces)

### Theme Configuration (theme.go)
- **目的:** アプリケーション全体の配色とフォントスタイルを一元管理する。
- **インターフェース:**
    - `PrimaryStyle`, `SecondaryStyle`, `HeaderStyle`, `SuccessStyle`, `ErrorStyle` (pterm.Style型)

### UI Components (style.go)
- **目的:** 構造化されたデータを美しく表示するための高レベルなコンポーネント。
- **インターフェース:**
    - `PrintHeader(title string)`: セクション見出しを表示。
    - `PrintCommandList(results []SearchResult)`: 検索結果をテーブル形式で表示。
    - `PrintLogo()`: アプリケーションロゴ（ASCIIアート）を表示。

## データモデル (Data Models)

### UI Theme Model
```go
type Theme struct {
    Primary   pterm.Style
    Secondary pterm.Style
    Header    pterm.Style
    Info      pterm.Style
    Error     pterm.Style
}
```

## エラーハンドリング (Error Handling)

### エラーシナリオ
1. **ターミナルのカラー非対応:**
   - **対処:** `pterm` の自動検出機能を使用し、色を表示せずプレーンテキストとして出力します。
2. **画面サイズが小さすぎる:**
   - **対処:** テーブルの列を省略するか、折り返しを適切に処理します。

## テスト戦略 (Testing Strategy)

### ユニットテスト
- **Theme Consistency:** 各スタイルが正しく初期化されているかを確認します。
- **Output Logic:** 特定の入力に対して、適切なインデントやセパレーターが挿入されているかを確認します。

### 視覚的確認 (Manual Verification)
- ライトテーマとダークテーマの両方のターミナルで、可読性が保たれているかを目視で確認します。
