# Design Document: embed-data

## Overview

Go の `embed` パッケージを使用して、`data/` ディレクトリ内の `commands.json` ファイルをバイナリに埋め込む。これにより、ファイルシステムへの依存を排除し、単一バイナリでの配布を実現する。

## Steering Document Alignment

### Technical Standards (tech.md)
- Go 標準ライブラリの `embed` パッケージを使用（外部依存の追加なし）
- 「シングルバイナリでの配布」目標に直接合致
- 既存のレイヤー構造（Command Layer → Service Layer → Data Access Layer）を維持

### Project Structure (structure.md)
- `internal/models/loader.go` にデータ読み込みロジックを集約する方針を維持
- `cmd/` パッケージは引数の解析と受け渡しのみを担当する方針を維持
- 命名規則・インポート順序に従う

## Code Reuse Analysis

### Existing Components to Leverage
- **`internal/models/loader.go`**: 既存の `LoadCommands` 関数の JSON パース処理を内部で再利用
- **`internal/models/command.go`**: `Command`, `Option`, `Example` 構造体はそのまま使用
- **`cmd/root.go`**: 言語設定の取得ロジック（`GetLanguage()`）はそのまま使用

### Integration Points
- **`cmd/explain.go`**: `getBaseDir()` + `LoadCommandsForLang()` の呼び出しを `LoadCommandsFromFS()` に置き換え
- **`cmd/search.go`**: 同様に `LoadCommandsFromFS()` に置き換え

## Architecture

`embed.FS` は `main.go`（プロジェクトルート）で宣言し、`cmd` パッケージのパッケージ変数を経由して `models` パッケージの新しい `LoadCommandsFromFS` 関数に渡す。

```mermaid
graph TD
    A["main.go<br/>//go:embed data<br/>var dataFS embed.FS"] -->|"cmd.DataFS = dataFS"| B["cmd/root.go<br/>var DataFS fs.FS"]
    B --> C["cmd/explain.go<br/>models.LoadCommandsFromFS(lang, DataFS)"]
    B --> D["cmd/search.go<br/>models.LoadCommandsFromFS(lang, DataFS)"]
    C --> E["internal/models/loader.go<br/>LoadCommandsFromFS(lang, fsys fs.FS)"]
    D --> E
    E -->|"fs.ReadFile(fsys, path)"| F["data/en/commands.json<br/>data/ja/commands.json<br/>(embedded)"]
```

## Components and Interfaces

### Component 1: 埋め込みデータの宣言 (`main.go`)
- **Purpose:** `data/` ディレクトリをバイナリに埋め込む `embed.FS` を宣言し、`cmd` パッケージに渡す
- **Interfaces:** `//go:embed data` ディレクティブによる `embed.FS` 変数
- **Dependencies:** `embed` 標準パッケージ
- **Reuses:** なし（新規追加）

### Component 2: FS 変数の受け渡し (`cmd/root.go`)
- **Purpose:** `main.go` から渡された `fs.FS` を保持し、各コマンドからアクセス可能にする
- **Interfaces:** `var DataFS fs.FS`（パッケージレベル変数）
- **Dependencies:** `io/fs` 標準パッケージ
- **Reuses:** 既存の `cmd/root.go` にパッケージ変数を追加

### Component 3: 埋め込みFS からの読み込み (`internal/models/loader.go`)
- **Purpose:** `fs.FS` インターフェースからコマンドデータを読み込む
- **Interfaces:**
  - `LoadCommandsFromFS(lang string, dataFS fs.FS) ([]Command, error)` — 新規追加
  - `LoadCommands(path string) ([]Command, error)` — 既存維持（テスト互換性）
  - `LoadCommandsForLang(lang, baseDir string) ([]Command, error)` — 既存維持（テスト互換性）
  - `parseCommands(data []byte) ([]Command, error)` — 既存 `LoadCommands` の JSON パース処理を抽出したプライベート関数
- **Dependencies:** `io/fs`, `encoding/json` 標準パッケージ
- **Reuses:** 既存の JSON パースロジック

### Component 4: 呼び出し元の更新 (`cmd/explain.go`, `cmd/search.go`)
- **Purpose:** 埋め込みデータを使用するように呼び出しを更新
- **Interfaces:** 変更なし（内部実装のみ変更）
- **Dependencies:** `internal/models` パッケージ
- **Reuses:** 既存のコマンド処理ロジック全体

## Data Models

データモデルの変更なし。既存の `Command`, `Option`, `Example` 構造体をそのまま使用する。

### embed.FS のパス構造
```
data/
├── en/
│   └── commands.json
└── ja/
    └── commands.json
```

`fs.FS` 内のパスは常にスラッシュ区切り（`data/en/commands.json`）。`filepath.Join` ではなく `path.Join` または文字列結合を使用する。

## Error Handling

### Error Scenarios
1. **指定言語のデータが埋め込みに存在しない**
   - **Handling:** 英語（`DefaultLanguage`）にフォールバック
   - **User Impact:** 英語でコマンド情報が表示される（現在と同じ動作）

2. **英語フォールバックも存在しない**
   - **Handling:** エラーメッセージを返す
   - **User Impact:** エラーメッセージが表示される
   - **備考:** `embed` はコンパイル時に検証されるため、実際にはこのケースは発生しない

3. **埋め込みデータの JSON パースエラー**
   - **Handling:** パースエラーを返す
   - **User Impact:** エラーメッセージが表示される
   - **備考:** コンパイル時にファイルが埋め込まれるため、ファイルが壊れることはないが、防御的にハンドリングする

## Testing Strategy

### Unit Testing
- **`LoadCommandsFromFS` のテスト**: `testing/fstest.MapFS` を使用してインメモリ FS を作成し、テストする
  - 正常系: 指定言語のデータを読み込めること
  - フォールバック: 指定言語が存在しない場合に英語にフォールバックすること
  - エラー系: 両方の言語が存在しない場合にエラーを返すこと
- **既存テストの維持**: `LoadCommands` と `LoadCommandsForLang` のテストはそのまま動作すること
- **`data_test.go` の更新**: `getDataFilePath` によるファイルシステム参照に加え、埋め込みデータのテストも追加

### Integration Testing
- ビルド後のバイナリを `/tmp` にコピーし、`data/` ディレクトリなしで正常動作することを確認（手動テスト）

## 削除対象コード

- `cmd/explain.go`: `getBaseDir()` 関数を削除
- `cmd/explain.go`, `cmd/search.go`: `getBaseDir()` の呼び出しを削除
