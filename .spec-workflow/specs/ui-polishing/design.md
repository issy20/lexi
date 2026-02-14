# 設計書 (Design Document) - ui-polishing (Updated)

## 概要 (Overview)
多言語環境での UI メッセージ管理と、`pterm` を使用した洗練された表示ロジックを定義します。

## アーキテクチャ (Architecture)

```mermaid
graph TD
    Config[internal/config] --> I18n[internal/formatter/i18n.go]
    I18n --> Theme[internal/formatter/theme.go]
    Theme --> Styles[internal/formatter/style.go]
```

## コンポーネントとインターフェース (Components and Interfaces)

### I18n Manager (i18n.go) [New]
- **目的:** キーと言語コードに基づき、翻訳された文字列を返す。
- **インターフェース:**
    - `Translate(key string, lang string) string`
    - 簡易的な `T(key string, lang string) string` 関数。

### UI Components (style.go)
- 翻訳関数を利用して、スピナーや件数表示のテキストを取得するように変更。

## テスト戦略 (Testing Strategy)

1. **Translation Test:** 各言語コードに対して正しい訳語が返るか。
