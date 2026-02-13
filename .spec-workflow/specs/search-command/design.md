# 設計書 (Design Document) - search-command

## 概要 (Overview)

この設計書は、`lexi search` コマンドの実装詳細を定義します。ユーザーが入力したキーワードを基に、`commands.json` から最適なコマンドを検索し、関連性の高い順にリスト表示する機能を提供します。

## ステアリング文書との整合性 (Steering Document Alignment)

### 技術標準 (tech.md)
- Cobraフレームワークを使用してサブコマンドを実装します。
- 検索ロジックは `internal/search` パッケージにカプセル化し、他のモジュールから独立させます。
- Goの標準的な文字列処理（`strings` パッケージ）を使用して、大文字小文字を区別しない部分一致検索を実装します。

### プロジェクト構造 (structure.md)
- `cmd/search.go`: CLI引数の処理と結果の表示。
- `internal/search/engine.go`: 検索、フィルタリング、およびスコアリングのロジック。

## コード再利用分析 (Code Reuse Analysis)

### 活用する既存コンポーネント
- **`internal/models`**: `Command` 構造体および `LoadCommands` 関数を使用してデータを取得します。

### 統合ポイント
- **Cobra**: `root` コマンドに `search` サブコマンドを追加します。

## アーキテクチャ (Architecture)

検索エンジンをビジネスロジックとして分離し、表示層（CLI）と疎結合にします。

### モジュール設計の原則
- **Service Layer Separation**: 検索の具体的な重み付けやマッチングロジックは `internal/search` に閉じ込め、`cmd` パッケージは結果を受け取って表示するだけにします。

```mermaid
graph TD
    CLI[lexi search keywords] --> Cmd[cmd/search.go]
    Cmd --> Loader[internal/models/loader.go]
    Cmd --> SearchEngine[internal/search/engine.go]
    SearchEngine --> Scorer[Scoring Logic]
    Data[(commands.json)] --> Loader
    Loader --> SearchEngine
    SearchEngine --> Cmd
    Cmd --> Terminal[Terminal Output]
```

## コンポーネントとインターフェース (Components and Interfaces)

### Search Command (cmd/search.go)
- **目的:** ユーザーのキーワードを受け取り、検索エンジンを呼び出し、結果をリスト表示する。
- **依存関係:** `internal/models`, `internal/search`

### Search Engine (internal/search/engine.go)
- **目的:** 与えられたキーワードでコマンドを検索し、スコアリングしてソートされた結果を返す。
- **インターフェース:**
    - `Search(commands []models.Command, keywords []string) []SearchResult`
- **データ構造:**
    ```go
    type SearchResult struct {
        Command models.Command
        Score   int
    }
    ```

## 検索ロジックとスコアリング (Scoring Logic)

各キーワードに対して、以下の重み付けで合計スコアを算出します：

1. **Name (コマンド名)**:
   - 完全一致: 100点
   - 前方一致: 50点
   - 部分一致: 20点
2. **Keywords (キーワード)**:
   - 完全一致: 40点
   - 部分一致: 10点
3. **Description (概要)**:
   - 部分一致: 5点

※ 複数のキーワードが入力された場合、すべてのキーワードを含むコマンドのみを対象とします（AND検索）。

## エラーハンドリング (Error Handling)

### エラーシナリオ
1. **検索結果なし:**
   - **対処:** ユーザーに「一致するコマンドが見つかりませんでした」というメッセージを表示します。
2. **キーワード未指定:**
   - **対処:** Cobraの必須引数チェックを利用し、自動的にヘルプを表示します。

## テスト戦略 (Testing Strategy)

### ユニットテスト
- **Scoring Test:** 特定のキーワードに対して、期待通りの順序（スコア）で結果が返されるかを確認します。
- **AND Logic Test:** 複数のキーワードが正しくAND条件で機能しているかを確認します。

### 統合テスト
- `lexi search list files` を実行し、`ls` コマンドが上位に表示されることを確認します。
