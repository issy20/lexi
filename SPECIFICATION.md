# lexi CLI Application Specification

## 1. 概要 (Overview)

本アプリケーション `lexi` は、Linuxコマンドの学習者を支援するためのCLIツールです。コマンド名から詳細な情報を参照する「順引き」機能と、操作内容を示すキーワードから関連するコマンドを検索する「逆引き」機能を提供します。

## 2. アプリケーション名 (Application Name)

`lexi`

## 3. 使用技術 (Technology Stack)

*   **言語 (Language):** Go
*   **CLIフレームワーク (CLI Framework):** Cobra

## 4. 主要機能 (Core Features)

### 4.1. 順引き (Forward Lookup) - `explain` コマンド

*   **目的:** ユーザーが指定したLinuxコマンド名に対応する詳細情報を表示します。
*   **CLI Usage:**
    ```bash
    lexi explain <command_name>
    ```
*   **出力内容:**
    *   **各セクションの強調:** コマンド名、概要説明、使用法、一般的なオプションと説明、使用例など、各セクションヘッダーは太字や色で強調表示する。
    *   **整形された出力:** オプションは適切にインデントし、使用例のコマンド文字列はハイライト表示するなど、視認性を高める形式で出力する。
*   **ページネーション:**
    *   出力内容がターミナル画面の高さよりも長い場合、自動的に `less` や `more` などのページャーを介して表示する。これにより、ユーザーは長い説明文も快適に閲覧できるようになる。
*   **エラーハンドリング:** 指定されたコマンドが見つからない場合、適切なエラーメッセージを表示します。

### 4.2. 逆引き (Reverse Lookup) - `search` コマンド

*   **目的:** ユーザーが指定したキーワードに基づいて、関連するLinuxコマンドを検索し、一覧で表示します。
*   **CLI Usage:**
    ```bash
    lexi search <keywords>
    ```
    *`<keywords>` は、複数の単語を含む場合はクォーテーションで囲むことができます。
*   **出力内容 (例):**
    *   合致したコマンド名 (Name)
    *   簡潔な概要説明 (Description)
    *   複数のコマンドが合致した場合、リスト形式で表示します。
*   **検索ロジック:**
    *   **キーワードの結合:** デフォルトでは、入力されたすべてのキーワードがAND条件で結合され、検索対象フィールドに含まれるコマンドを検索する。
    *   **検索対象フィールド:** `Name` (コマンド名), `Description` (概要説明), `Keywords` (逆引き検索用のキーワード) のすべてのフィールドを検索対象とする。
    *   **順序付け:** 検索結果は、ヒットしたキーワードのフィールド（`Name` > `Keywords` > `Description` の順に優先）と、検索キーワードとの合致度（完全一致を優先）に基づいてスコア付けされ、関連性の高いものから順に表示する。
    *   **大文字・小文字を区別しない部分一致検索** を基本とする。
*   **エラーハンドリング:** 検索キーワードが短すぎる場合や、合致するコマンドが見つからない場合、適切なメッセージを表示します。
*   **将来的な拡張:**
    *   **ファジー検索:** Levenshtein距離などのアルゴリズムを導入し、ユーザーの入力ミスや曖昧なキーワードに対しても関連性の高いコマンドを提示できるようにする。
    *   **検索オプション:** OR検索の指定など、ユーザーが検索ロジックをより細かく制御できるオプションの追加を検討する。

## 5. データ構造 (Data Structure)

コマンド情報はJSONファイル (`commands.json` を想定) に格納されます。各コマンドは以下のフィールドを持つGoの構造体に対応します。

```go
type Command struct {
    Name        string   `json:"name"`        // コマンド名 (e.g., "ls")
    Description string   `json:"description"` // コマンドの概要説明
    Usage       string   `json:"usage"`       // コマンドの一般的な使用法
    Options     []Option `json:"options"`     // 主要なオプションのリスト (Optional)
    Examples    []Example `json:"examples"`   // 使用例のリスト
    Keywords    []string `json:"keywords"`    // 逆引き検索用のキーワードリスト (e.g., ["list", "files", "directory content"])
}

type Option struct {
    Flag        string `json:"flag"`        // オプションフラグ (e.g., "-l", "--all")
    Description string `json:"description"` // オプションの説明
}

type Example struct {
    Description string `json:"description"` // 使用例の説明
    Command     string `json:"command"`     // 実際のコマンド文字列 (e.g., "ls -l")
}
```

## 6. その他 (Miscellaneous)

*   **ビルドと実行:** Goの標準ツールチェイン (`go build`, `go run`) を使用してビルドおよび実行が可能です。
*   **テスト:** 主要な機能に対するユニットテストを実装します。
*   **ドキュメンテーション:** `README.md` にインストール方法、使用法、機能概要を記述します。
