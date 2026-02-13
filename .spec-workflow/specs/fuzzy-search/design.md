# 設計書 (Design Document) - fuzzy-search

## 概要 (Overview)

この設計書は、`lexi` CLIアプリケーションに曖昧検索（ファジー検索）機能を導入するための設計詳細を定義します。レーベンシュタイン距離アルゴリズムを用いて文字列間の類似度を計算し、`explain` コマンドでの入力ミス救済（Did-you-mean）および `search` コマンドの検索精度向上を実現します。

## ステアリング文書との整合性 (Steering Document Alignment)

### 技術標準 (tech.md)
- 外部ライブラリに頼らず、Goで効率的なレーベンシュタイン距離アルゴリズムを実装するか、実績のある軽量なGoライブラリ（検討対象）を使用します。
- 既存の `internal/search` パッケージを拡張し、曖昧一致を検索スコアリングに統合します。

### プロジェクト構造 (structure.md)
- `internal/search/fuzzy.go`: 曖昧検索アルゴリズム本体。
- `internal/search/engine.go`: 曖昧検索を統合した検索エンジン（既存ファイルの拡張）。

## コード再利用分析 (Code Reuse Analysis)

### 活用する既存コンポーネント
- **`internal/search/engine.go`**: 既存のスコアリングロジックをベースに、ファジーマッチの加算スコアを追加します。
- **`cmd/explain.go`**: 検索結果がゼロの場合のフォールバックロジックとして統合します。

### 統合ポイント
- **`explain` サブコマンド**: コマンド未検出時のエラーハンドラ。
- **`search` サブコマンド**: キーワードマッチングエンジン。

## アーキテクチャ (Architecture)

曖昧検索機能を独立したユーティリティとして実装し、既存の検索エンジンおよびコマンド層から呼び出せるようにします。

### モジュール設計の原則
- **Utility Modularity**: アルゴリズム自体はステートレスな関数として実装し、テストを容易にします。

```mermaid
graph TD
    UserIn[User Input] --> Explain[cmd/explain.go]
    UserIn --> Search[cmd/search.go]
    Explain -- If Not Found --> Fuzzy[internal/search/fuzzy.go]
    Search --> Engine[internal/search/engine.go]
    Engine --> Fuzzy
    Fuzzy --> Suggestions[Candidates with Scores]
```

## コンポーネントとインターフェース (Components and Interfaces)

### Fuzzy Matcher (internal/search/fuzzy.go)
- **目的:** 文字列間の類似度（距離）を計算し、候補を絞り込む。
- **インターフェース:**
    - `CalculateDistance(s1, s2 string) int`
    - `FindSimilar(target string, candidates []string, threshold int) []string`
- **依存関係:** なし

### Search Engine Integration (internal/search/engine.go)
- **目的:** 曖昧一致の結果を既存のスコアリングに統合する。
- **詳細:** キーワードが完全一致・部分一致しない場合でも、一定以上の類似度があればスコアを付与します。

## データモデル (Data Models)

### Fuzzy Result
```go
type FuzzyResult struct {
    Target   string
    Distance int
    Score    int
}
```

## エラーハンドリング (Error Handling)

### エラーシナリオ
1. **候補が全く見つからない:**
   - **対処:** 既存の「見つかりませんでした」エラーをそのまま返します。
   - **ユーザーへの影響:** 期待通り、候補が表示されません。

2. **計算負荷:** 大量のデータセットに対して距離計算を行う場合。
   - **対処:** 文字列長の差が著しいものを事前に除外するなどの最適化を行います。

## テスト戦略 (Testing Strategy)

### ユニットテスト
- **Algorithm Test:** `ls` と `sl`、`grep` と `grpe` など、典型的なタイポに対して正しい距離が計算されるかを確認します。
- **Threshold Test:** 閾値によって候補の質が適切にフィルタリングされるかを確認します。

### 統合テスト
- `lexi explain grpe` を実行し、`grep` が提案されることを確認します。
