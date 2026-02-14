# 設計書 (Design Document) - search-command (Updated)

## 概要 (Overview)
多言語およびクロスランゲージ検索（英語キーワードでの日本語結果取得）に対応した検索エンジンの詳細を定義します。

## アーキテクチャ (Architecture)

```mermaid
graph TD
    CLI[lexi search] --> Engine[internal/search/engine.go]
    Engine --> Config[internal/config]
    Config -- Current Lang --> Engine
    Engine -- Load based on Lang --> Loader[internal/models/loader.go]
```

## クロスランゲージ検索の設計
- **実装方針**: 日本語データ (`data/ja/commands.json`) の各コマンドの `Keywords` フィールドに、主要な英語キーワードをあらかじめ含める運用とします（例: `ls` のキーワードに "list", "files" を含める）。
- 検索エンジン自体は、与えられたキーワードリストを現在のデータセットの `Keywords` フィールドに対して一律に検索します。これにより、コードの複雑さを抑えつつ要件を満たします。

## 検索ロジックとスコアリング (Scoring Logic)
（既存のロジックを維持しつつ、キーワードマッチの重要性を再認識）

## テスト戦略 (Testing Strategy)

1. **Cross-lang Test:** 言語設定が `ja` のときに、"list" というキーワードで `ls` (日本語版) がヒットするか確認。
