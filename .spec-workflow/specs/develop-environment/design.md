# 設計書 (Design Document) - develop-environment (Updated)

## 概要 (Overview)

この設計書は、多言語対応と設定の永続化を考慮した `lexi` アプリケーションの初期基盤設計を定義します。ディレクトリ構造の整理、Goモジュールの初期化、および将来の機能拡張を見据えた階層型アーキテクチャの準備を対象とします。

## ステアリング文書との整合性 (Steering Document Alignment)

### 技術標準 (tech.md)
- `data/ja/` および `data/en/` による言語別データ管理。
- ユーザー設定の `~/.config/lexi/config.json` への永続化方針。
- デフォルト言語 `en` の採用。

### プロジェクト構造 (structure.md)
- `internal/config/` および `internal/models/` 等の新しいディレクトリレイアウトを厳格に適用します。

## コード再利用分析 (Code Reuse Analysis)

### 活用する既存コンポーネント
- **Cobra**: コマンドディスパッチおよびフラグ管理。
- **Pterm**: ユーザーフレンドリーなUIの構築。

## アーキテクチャ (Architecture)

設定管理とデータアクセスを独立させた階層型設計を採用します。

```mermaid
graph TD
    Main[main.go] --> RootCmd[cmd/root.go]
    RootCmd --> ConfigCmd[cmd/config.go]
    RootCmd --> ConfigLogic[internal/config/config.go]
    ConfigLogic --> UserJSON[~/.config/lexi/config.json]
    RootCmd --> Models[internal/models/loader.go]
    Models --> LangJSON[data/ja|en/commands.json]
```

## コンポーネントとインターフェース (Components and Interfaces)

### Config Entry (cmd/config.go)
- **目的:** ユーザーが言語設定などを変更・保存するためのインターフェース。
- **インターフェース:** `lexi config --lang [ja|en]`

### Config Manager (internal/config/config.go)
- **目的:** 設定ファイルの読み書きおよびデフォルト値の管理。

## データモデル (Data Models)

### Config Data
```json
{
  "language": "en"
}
```

### Command Data (Language Specific)
`data/en/commands.json` および `data/ja/commands.json` の雛形。

## エラーハンドリング (Error Handling)

1. **設定ファイルアクセスエラー:** ホームディレクトリへの書き込み権限がない場合。
   - **対処:** 警告を表示し、その実行中のみデフォルト値を適用します。

## テスト戦略 (Testing Strategy)

1. **Directory Verification:** 必要なディレクトリがすべて存在するかチェック。
2. **Multi-lang Load Test:** `ja` と `en` 両方のディレクトリからファイルが読み込めるか検証。
