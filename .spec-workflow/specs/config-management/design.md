# 設計書 (Design Document) - config-management

## 概要 (Overview)
この設計書は、ユーザー設定の永続化を担当する `internal/config` パッケージの実装詳細を定義します。

## ステアリング文書との整合性 (Steering Document Alignment)

### 技術標準 (tech.md)
- `~/.config/lexi/config.json` への保存。
- デフォルト言語 `en`。

## アーキテクチャ (Architecture)

```mermaid
graph TD
    App[Main/Commands] --> ConfigPkg[internal/config]
    ConfigPkg --> FileSystem[~/.config/lexi/config.json]
    ConfigPkg --> Models[internal/models/config.go]
```

## コンポーネントとインターフェース (Components and Interfaces)

### Config Manager (internal/config/manager.go)
- **目的:** 設定のロード、保存、およびアクセス手段の提供。
- **インターフェース:**
    - `LoadConfig() (*models.Config, error)`
    - `SaveConfig(cfg *models.Config) error`
    - `GetConfigPath() string`: OSごとのパスを計算。

### Config Command (cmd/config.go)
- **目的:** ユーザー入力を受け取り、`Config Manager` を通じて設定を更新する。

## データモデル (Data Models)

`internal/models/config.go` で定義される `Config` 構造体を使用。

## エラーハンドリング (Error Handling)

1. **Permission Denied:** 設定ディレクトリが作成できない場合。
   - **対処:** メモリ上でのみ設定を保持し、終了時に保存されない旨を通知。

## テスト戦略 (Testing Strategy)

1. **Path Calculation Test:** 各OSで期待通りのパスが生成されるか。
2. **Persistence Test:** `SaveConfig` して `LoadConfig` した際に値が一致するか。
