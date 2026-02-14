# 設計書 (Design Document) - core-models (Updated)

## 概要 (Overview)
この設計書は、多言語対応したコマンドデータモデルと、言語設定に基づいたデータ読み込みロジックを定義します。

## ステアリング文書との整合性 (Steering Document Alignment)

### 技術標準 (tech.md)
- `data/ja/` および `data/en/` からのデータ取得。
- デフォルト言語 `en` のフォールバック。

## アーキテクチャ (Architecture)

```mermaid
graph TD
    Config[internal/config] --> Loader[internal/models/loader.go]
    Loader -- Path: data/ja|en/commands.json --> JSON[(JSON Files)]
    Loader --> Models[internal/models/command.go]
```

## コンポーネントとインターフェース (Components and Interfaces)

### Command Model (command.go)
- `Command`, `Option`, `Example` 構造体（変更なし）。

### Config Model (config.go) [New]
- `Config` 構造体: `Language string` フィールドを持つ。

### Command Loader (loader.go)
- **インターフェース:**
    - `LoadCommands(lang string) ([]Command, error)`: 指定された言語のデータをロードする。
    - `GetDefaultDataPath(lang string) string`: `data/<lang>/commands.json` を返す内部関数。

## データモデル (Data Models)

### Config
```go
type Config struct {
    Language string `json:"language"`
}
```

## エラーハンドリング (Error Handling)

1. **指定言語のデータ欠落:** `ja` が指定されたがファイルがない場合。
   - **対処:** `en` のファイルを読み込みます。両方ない場合はエラー。

## テスト戦略 (Testing Strategy)

1. **Fallback Test:** 不正な言語コードが渡された際に英語データが読み込まれるか。
2. **JSON Model Test:** 日本語のキーワードが正しくパースされるか。
