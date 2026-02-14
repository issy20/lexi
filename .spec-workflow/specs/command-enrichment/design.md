# 設計書 (Design Document) - command-enrichment (Updated)

## 概要 (Overview)
多言語環境に対応したデータセットの設計指針を定義します。

## アーキテクチャ (Architecture)

```mermaid
graph TD
    RawData[ソース] --> Refiner[データ整形]
    Refiner --> JA[data/ja/commands.json]
    Refiner --> EN[data/en/commands.json]
    JA -- Include English Keywords --> JA
```

## データ整合性の設計
- 各言語のファイルは、同一のコマンドリストを持つことを目指します。
- `name` フィールドをキーとして、両者の同期状態をチェックするテストを導入可能です。

## テスト戦略 (Testing Strategy)

1. **Dual Language Load Test:** 両方の言語ファイルが正常にパースできるか。
2. **Keyword Test:** `ja` データに期待される英語キーワードが含まれているか。
