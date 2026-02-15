# Requirements Document: embed-data

## Introduction

`lexi` CLIツールは、コマンドデータベース（`commands.json`）をファイルシステムから実行時に読み込む設計になっている。そのため、バイナリを `/usr/local/bin` などの別ディレクトリに移動すると、`data/` ディレクトリが見つからずエラーになる。

本機能は、Go の `embed` パッケージを使用して `data/` ディレクトリ内の JSON ファイルをバイナリに埋め込み、単一バイナリでどこからでも実行可能にすることを目的とする。

## Alignment with Product Vision

プロダクトの原則「CLIファースト」「スピード」に直結する改善である。

- **配布の簡易化**: `go install` やバイナリコピーだけで完全に動作するツールを実現する（tech.md の「シングルバイナリでの配布」目標に合致）
- **ユーザビリティ向上**: インストール後にデータファイルの配置を気にする必要がなくなる
- **パフォーマンス維持**: `embed` はコンパイル時に埋め込まれるため、ファイルI/Oのオーバーヘッドが削減される

## Requirements

### Requirement 1: データファイルのバイナリ埋め込み

**User Story:** ユーザーとして、`lexi` バイナリを任意のディレクトリに配置しても正常に動作させたい。これにより、`go install` や `mv` でのインストールが簡単になる。

#### Acceptance Criteria

1. WHEN バイナリが `/usr/local/bin/` に配置されている THEN `lexi explain ls` SHALL 正常にコマンド情報を表示する
2. WHEN バイナリが任意のディレクトリに配置されている THEN `lexi search list files` SHALL 正常に検索結果を返す
3. WHEN `data/` ディレクトリがファイルシステム上に存在しない THEN システム SHALL 埋め込みデータから正常に読み込む

### Requirement 2: 多言語データの埋め込み対応

**User Story:** ユーザーとして、バイナリ内に日本語と英語の両方のコマンドデータが含まれていてほしい。これにより、言語切り替えがどの環境でも動作する。

#### Acceptance Criteria

1. WHEN `--lang ja` フラグが指定されている THEN システム SHALL 埋め込みデータから日本語の `commands.json` を読み込む
2. WHEN `--lang en` フラグが指定されている THEN システム SHALL 埋め込みデータから英語の `commands.json` を読み込む
3. WHEN 指定された言語のデータが存在しない THEN システム SHALL 英語（デフォルト）にフォールバックする

### Requirement 3: 既存インターフェースの維持

**User Story:** 開発者として、既存の `LoadCommands` や `LoadCommandsForLang` のインターフェースが大きく変わらないようにしたい。これにより、他のコードへの影響を最小限に抑えられる。

#### Acceptance Criteria

1. WHEN `cmd/explain.go` が `LoadCommandsForLang` を呼び出す THEN 既存の呼び出しパターンで動作 SHALL する（呼び出し側の変更は最小限）
2. WHEN `cmd/search.go` が `LoadCommandsForLang` を呼び出す THEN 既存の呼び出しパターンで動作 SHALL する
3. WHEN `getBaseDir()` 関数が存在する THEN ファイルシステムからの読み込みロジック SHALL 削除される（不要になるため）

## Non-Functional Requirements

### Code Architecture and Modularity
- **Single Responsibility Principle**: `embed` ディレクティブと埋め込みデータの定義は `internal/models/` パッケージ内に集約する
- **Modular Design**: 埋め込みデータの読み込みロジックは `loader.go` 内に統合し、新しいファイルの追加は最小限にする
- **Clear Interfaces**: `LoadCommandsForLang` のシグネチャを簡略化し、`baseDir` パラメータを不要にする

### Performance
- `embed` はコンパイル時の埋め込みであるため、実行時のファイルI/Oが不要になり、起動時間が改善される
- メモリ使用量の増加はバイナリサイズの増加分のみ（JSON ファイル 2 つ分、数十KB程度）

### Reliability
- ファイルシステムの状態に依存しなくなるため、データファイルの欠損や権限問題によるエラーが発生しない
- `embed` はコンパイル時に検証されるため、埋め込みファイルが存在しない場合はビルドエラーになる

### Usability
- ユーザーの操作フローに変更なし
- `go install github.com/issy20/lexi@latest` だけで完全に動作するツールが得られる
