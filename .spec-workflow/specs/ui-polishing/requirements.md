# 要件定義書 (Requirements Document) - ui-polishing (Updated)

## 導入 (Introduction)
この仕様書は、多言語環境に対応した `lexi` CLI の UI/UX 洗練に関する要件を定義します。

## 要件 (Requirements)

### 要件 4: UI メッセージの多言語化 (Localization of UI Messages) [New]
**ユーザーストーリー:** ユーザーとして、操作ガイドやシステムからの通知を選択した言語で受け取りたい。

#### 受け入れ条件 (Acceptance Criteria)
1. 以下のメッセージが、言語設定に応じて切り替わること：
   - ヘルプテキスト、フラグの説明
   - 検索中（スピナー）のメッセージ
   - 検索結果の件数表示（例：「x件見つかりました」）
   - エラーメッセージ、警告
2. 言語リソースを管理する仕組みを導入し、翻訳の追加を容易にすること。

## 非機能要件 (Non-Functional Requirements)

### コードアーキテクチャとモジュール性
- **メッセージカタログ**: 言語別のメッセージを `internal/formatter/i18n.go` 等に集約する。
