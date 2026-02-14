# 設計書 (Design Document) - explain-command (Updated)

## 概要 (Overview)
多言語対応した `explain` コマンドの設計詳細を定義します。

## アーキテクチャ (Architecture)

```mermaid
graph TD
    CLI[lexi explain] --> Cmd[cmd/explain.go]
    Cmd --> Config[internal/config]
    Cmd --> Loader[internal/models/loader.go]
    Config -- Current Lang --> Loader
    Loader -- Path based on Lang --> Data[(commands.json)]
    Cmd --> Formatter[internal/formatter/formatter.go]
    Cmd -- Lang Specific Headers --> Formatter
```

## コンポーネントとインターフェース (Components and Interfaces)

### Explain Command (cmd/explain.go)
- 言語フラグおよび設定ファイルから現在の言語を決定し、`Loader` に渡す。

### Formatter (internal/formatter/formatter.go)
- `FormatCommand(cmd models.Command, lang string) string`: 指定された言語に応じたヘッダー（Usage vs 使用法等）を使用して整形する。

## エラーハンドリング (Error Handling)

### メッセージのローカライズ
- エラーメッセージを `internal/formatter` 等で定義された言語マップから取得します。

## テスト戦略 (Testing Strategy)

1. **Multi-language Output Test:** `en` 設定時に "Usage:"、`ja` 設定時に "使用法:" が表示されるかを確認。
