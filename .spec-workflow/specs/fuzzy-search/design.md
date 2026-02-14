# 設計書 (Design Document) - fuzzy-search (Updated)

## 概要 (Overview)
多言語環境での曖昧検索と、ローカライズされた「もしかして」提案の設計を定義します。

## アーキテクチャ (Architecture)

```mermaid
graph TD
    Engine[internal/search/engine.go] --> Fuzzy[internal/search/fuzzy.go]
    Explain[cmd/explain.go] -- If Not Found --> Fuzzy
    Explain -- Similar found --> I18n[internal/formatter/i18n.go]
    I18n --> Output[Styled Output]
```

## 多言語対応の統合
- `internal/search/fuzzy.go` のアルゴリズム自体は言語に依存しません。
- `cmd/explain.go` において候補が見つかった際、`internal/formatter/i18n.go` を通じて現在の言語に合わせた提案メッセージを生成します。

## テスト戦略 (Testing Strategy)

1. **Localize Suggestion Test:** `ja` 設定時に「もしかして: `xxx` ?」という日本語の提案が表示されるか確認。
