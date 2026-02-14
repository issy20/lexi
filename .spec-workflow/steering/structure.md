# プロジェクト構造

## ディレクトリ構成

Go言語の標準的なレイアウトとCobraの慣習に従い、以下のような構成を想定します。

```
lexi/
├── cmd/                # Cobraのコマンド定義 (エントリーポイント)
│   ├── root.go         # ルートコマンド (lexi)
│   ├── explain.go      # explainサブコマンド
│   ├── search.go       # searchサブコマンド
│   └── config.go       # 設定管理サブコマンド (New!)
├── internal/           # 外部に公開しないアプリケーションロジック
│   ├── models/         # データ構造定義 (Command, Option, Example, Config)
│   ├── search/         # 検索ロジック (スコアリング、フィルタリング)
│   ├── formatter/      # 出力整形、色付けロジック
│   ├── pager/          # ページャー制御ロジック
│   └── config/         # 設定の読み書きロジック (New!)
├── data/               # データファイル
│   ├── ja/             # 日本語データ
│   │   └── commands.json
│   └── en/             # 英語データ
│       └── commands.json
├── pkg/                # (必要に応じて) 再利用可能な汎用パッケージ
├── main.go             # アプリケーションのメインエントリーポイント
├── go.mod              # 依存関係管理
└── go.sum              # 依存関係のチェックサム
```

## 命名規則

### ファイル

* **Goファイル**: `snake_case.go`
* **テストファイル**: `[filename]_test.go`
* **データファイル**: `snake_case.json`

### コード

* **パッケージ名**: 小文字のみ、アンダースコアなし
* **型/構造体**: `PascalCase`
* **関数/メソッド**: `PascalCase` (パブリック), `camelCase` (プライベート)
* **定数**: `UPPER_SNAKE_CASE` または `PascalCase`
* **変数**: `camelCase`

## インポートパターン

### インポート順序

1. 標準ライブラリ
2. サードパーティライブラリ (Cobraなど)
3. 内部モジュール (プロジェクト内の相対・絶対インポート)

```go
import (
    "fmt"
    "os"

    "github.com/spf13/cobra"

    "github.com/issy20/lexi/internal/models"
    "github.com/issy20/lexi/internal/config"
)
```

## コード構造パターン

### モジュール/構造体の構成

1. 型定義 (Struct/Interface)
2. コンストラクタ関数 (`New...`)
3. パブリックメソッド
4. プライベートメソッド/ヘルパー関数

### ファイル構成の原則

* **単一責任の原則**: 1つのパッケージまたはファイルは、1つの明確な役割を持つこと。
* **internalディレクトリの活用**: ライブラリとして公開する意図がないロジックは `internal/` に配置し、カプセル化を維持する。

## コード構成の原則

1. **Testability**: ロジックをI/Oから分離し、ユニットテストを容易にする。
2. **Consistency**: Cobraが生成するコード構造に従い、コマンドの追加が容易な状態を保つ。
3. **Small Functions**: 1つの関数は20〜30行程度を目安とし、複雑なロジックは適切に分割する。

## モジュールの境界

* **Cmd vs Internal**: `cmd/` パッケージはフラグの解析と引数の受け渡しのみを行い、実際のビジネスロジックは `internal/` が担当する。
* **Config Management**: 設定の読み書きは専用の `internal/config` が担当し、他のパッケージからはモデルを介して利用する。
* **Models**: `models` パッケージは他の多くのパッケージから参照されるため、依存関係を最小限にする。

## ドキュメント基準

* **Public API**: パブリックな関数や型には、Go Doc形式のコメントを必須とする。
* **README**: 各主要ディレクトリにその役割を説明するREADMEを配置することを推奨。