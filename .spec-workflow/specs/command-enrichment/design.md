# 設計書 (Design Document) - command-enrichment

## 概要 (Overview)

この設計書は、`lexi` のデータベースである `commands.json` を拡充し、実用的な数の主要Linuxコマンドを網羅するためのデータ設計と組織化の指針を定義します。単なるデータの追加にとどまらず、情報の質と検索性を担保するための構造化を行います。

## ステアリング文書との整合性 (Steering Document Alignment)

### 技術標準 (tech.md)
- プライマリストレージとして `JSON` ファイルを使用するという方針に従います。
- データの整合性を保つため、`encoding/json` でパース可能な形式を維持します。

### プロジェクト構造 (structure.md)
- データファイルは `data/commands.json` に配置します。
- 必要に応じて、カテゴリごとの分割管理（ビルド時に統合）も検討しますが、初期段階では単一の JSON ファイルで管理します。

## コード再利用分析 (Code Reuse Analysis)

### 活用する既存コンポーネント
- **`internal/models`**: `Command` 構造体の定義をそのまま使用し、データの整合性を担保します。

### 統合ポイント
- **`data/commands.json`**: アプリケーションが実行時に読み込む唯一のデータソースです。

## アーキテクチャ (Architecture)

データの拡充は以下のステップで行います：

### データ組織化の原則
- **カテゴリベースの収集**: ファイル操作、テキスト処理、ネットワークなどのカテゴリごとにコマンドを収集し、情報の偏りを防ぎます。
- **テンプレートの遵守**: すべてのコマンドに対して、概要、使用法、オプション、例、キーワードを漏れなく記述します。

```mermaid
graph TD
    RawData[各種ソース/マニュアル] --> Refiner[データ整形・翻訳]
    Refiner --> JSON[data/commands.json]
    JSON --> App[lexi Application]
```

## コンポーネントとインターフェース (Components and Interfaces)

### Command Dataset (data/commands.json)
- **目的:** ユーザーに提供するコマンド情報の集合体。
- **データ形式:** JSON。

## データモデル (Data Models)

`internal/models/command.go` で定義されている構造を厳格に守ります。

### Command
- 必須フィールド: `name`, `description`, `usage`, `examples`, `keywords`
- オプションフィールド: `options`

## エラーハンドリング (Error Handling)

### エラーシナリオ
1. **JSON構文エラー:** 手動編集時にカンマの欠落などが発生した場合。
   - **対処:** `go test` 内で JSON のデコードチェックを行い、ビルド前にエラーを検出します。
2. **必須フィールドの欠落:** 概要やキーワードが空のコマンドが混入した場合。
   - **対処:** バリデーションスクリプト（またはテスト）でフィールドの空チェックを行います。

## テスト戦略 (Testing Strategy)

### データ整合性テスト
- `internal/models` のテストを拡張し、`data/commands.json` を実際にロードして、すべての項目が正しくパースされることを確認します。
- 重複するコマンド名がないかチェックします。

### 検索性テスト
- 主要なキーワード（例：「検索」, "file"）で検索した際に、期待するコマンド（`grep`, `ls` など）がヒットするかを確認します。
