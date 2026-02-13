# 要件定義書 (Requirements Document) - command-enrichment

## 導入 (Introduction)
この仕様書は、`lexi` アプリケーションの価値の源泉であるコマンドデータベース（`commands.json`）の拡充に関する要件を定義します。初期段階のサンプルデータから、実用的な数の主要なLinuxコマンドを網羅し、各コマンドに対して質の高い解説、オプション、使用例、および逆引き用のキーワードを提供します。

## プロダクトビジョンとの整合性 (Alignment with Product Vision)
この取り組みは、`product.md` で掲げられている「教育的価値」と「実用性」を直接的に高めるものです。豊富なデータセットにより、ユーザーは `man` ページを引く手間を省き、より多様なタスクに対して `lexi` を活用できるようになります。また、適切なキーワード設定により「逆引き検索」の正確性を担保します。

## 要件 (Requirements)

### 要件 1: 主要コマンドカテゴリの網羅 (Coverage of Major Command Categories)
**ユーザーストーリー:** ユーザーとして、日常的に使用する主要なLinuxコマンドが `lexi` で網羅されていることで、ブラウザを開かずにターミナル内で完結したい。

#### 受け入れ条件 (Acceptance Criteria)
1. 以下のカテゴリに含まれる主要なコマンド（合計 50〜100件程度を目安）が追加されていること：
   - ファイル/ディレクトリ操作 (ls, cp, mv, rm, mkdir, find, etc.)
   - テキスト処理 (grep, sed, awk, cat, tail, head, sort, etc.)
   - システム/プロセス管理 (ps, top, kill, df, free, uptime, etc.)
   - ネットワーク (ip, curl, wget, ssh, ping, netstat, etc.)
   - 権限/ユーザー管理 (chmod, chown, sudo, useradd, etc.)
   - アーカイブ/圧縮 (tar, zip, gzip, etc.)

### 要件 2: データ品質の標準化 (Standardization of Data Quality)
**ユーザーストーリー:** ユーザーとして、どのコマンドを調べても、同じくらい詳細で分かりやすい解説と実用的な例を確認したい。

#### 受け入れ条件 (Acceptance Criteria)
1. 各コマンドが `SPECIFICATION.md` で定義された `Command` 構造体のすべての必須フィールドを満たしていること。
2. `Description` は簡潔かつ明快な日本語で記述されていること。
3. `Options` には、一般的によく使われる主要なフラグ（最低 3〜5個程度）が含まれていること。
4. `Examples` には、初心者がそのままコピー＆ペーストして使える実用的な例が 2〜3個含まれていること。

### 要件 3: 逆引きキーワードの最適化 (Optimization of Reverse Lookup Keywords)
**ユーザーストーリー:** ユーザーとして、曖昧な目的（例：「ファイルを探したい」）から、適切なコマンド（例：`find`, `locate`）に辿り着きたい。

#### 受け入れ条件 (Acceptance Criteria)
1. 各コマンドの `Keywords` フィールドに、コマンド名そのものではなく「目的」や「動作」を表すキーワードが 5つ以上設定されていること。
2. キーワードには、英語と日本語の両方（例："search", "検索", "find"）を含めること。

## 非機能要件 (Non-Functional Requirements)

### 信頼性
- すべてのコマンドの使用例（`Examples`）が、標準的なLinux環境で動作する正確なものであること。

### 保守性
- JSONデータの構造が壊れていないことを、既存の `core-models` のテスト等を利用して検証できること。

### ユーザビリティ
- 解説文が長くなりすぎず、ターミナルの 1画面（または適度なスクロール）に収まる情報量であること。
