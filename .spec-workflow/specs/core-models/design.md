# 設計書 (Design Document) - core-models

## 概要 (Overview)
この設計書は、`lexi` アプリケーションの基盤となるデータ構造（コマンド、オプション、使用例）と、それらを JSON ファイルから読み込むためのロジックを定義します。このコンポーネントは、将来の `explain` および `search` 機能にデータを提供します。

## ステアリング文書との整合性 (Steering Document Alignment)

### 技術標準 (tech.md)
- Go の標準ライブラリ `encoding/json` を使用して JSON データを処理します。
- `internal/` ディレクトリを使用してカプセル化を維持します。

### プロジェクト構造 (structure.md)
- データモデルは `internal/models/` パッケージに配置します。
- 読み込みロジック（リポジトリパターンを簡略化したもの）もこのレイヤーに含めます。

## コード再利用分析 (Code Reuse Analysis)

### 活用する既存コンポーネント
- なし（プロジェクトの初期段階のため）。

### 統合ポイント
- **JSON Storage**: `data/commands.json` と直接統合します。
- **Standard Library**: `os` および `encoding/json` パッケージを使用します。

## アーキテクチャ (Architecture)

データモデルと読み込みロジックを明確に分離します。将来的にデータベースに移行する場合でも、モデル定義は変更を最小限に抑えられるようにします。

### モジュール設計の原則
- **単一責任の原則**: モデル定義ファイル (`command.go`) は構造体定義のみを担当し、サービス層やコマンド層からは独立させます。

```mermaid
graph TD
    JSON[data/commands.json] --> Loader[Loader/Service]
    Loader --> Models[internal/models]
    Models --> ExplainCmd[cmd/explain]
    Models --> SearchCmd[cmd/search]
```

## コンポーネントとインターフェース (Components and Interfaces)

### Command Model
- **目的:** Linuxコマンドのデータ構造の定義。
- **インターフェース:** `Command`, `Option`, `Example` 構造体。
- **依存関係:** なし。

### Command Loader (Service Layer)
- **目的:** 外部ソース（JSONファイル）からデータを読み込み、モデルに変換する。
- **インターフェース:**
    - `LoadCommands(path string) ([]Command, error)`
- **依存関係:** `internal/models`, `os`, `encoding/json`

## データモデル (Data Models)

### Command
```go
type Command struct {
    Name        string   `json:"name"`
    Description string   `json:"description"`
    Usage       string   `json:"usage"`
    Options     []Option `json:"options"`
    Examples    []Example `json:"examples"`
    Keywords    []string `json:"keywords"`
}
```

### Option
```go
type Option struct {
    Flag        string `json:"flag"`
    Description string `json:"description"`
}
```

### Example
```go
type Example struct {
    Description string `json:"description"`
    Command     string `json:"command"`
}
```

## エラーハンドリング (Error Handling)

### エラーシナリオ
1. **ファイル未検出:** `data/commands.json` が存在しない場合。
   - **対処:** カスタムエラーまたは `os.ErrNotExist` を返します。
   - **ユーザーへの影響:** アプリケーションが「データが見つかりません」というエラーを表示します。

2. **JSON形式エラー:** ファイルはあるが形式が正しくない場合。
   - **対処:** JSONパースエラーを返し、問題の箇所を特定しやすくします。
   - **ユーザーへの影響:** メンテナンスが必要な旨をエラーメッセージで表示します。

## テスト戦略 (Testing Strategy)

### ユニットテスト
- **JSONパーステスト**: モックのJSON文字列を使用して、構造体へのデコードが正しく行われるか確認します。
- **必須フィールドバリデーション**: コマンド名などの必須項目が空でないかチェックするテスト。

### 統合テスト
- 実際に `data/commands.json` を作成し、`LoadCommands` 関数で正しくデータが取得できるか確認します。
