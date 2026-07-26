# TODO

## 現在のタスク

アプリ仕様がv6で確定。実装タスク一覧はConfluence「実装タスク一覧」ページ（0.セットアップ〜8.E2Eの9セクション、51項目）に集約。
https://nekozame.atlassian.net/wiki/spaces/~712020e045fa8d39a5498aa4c3c4cc304d0ee2/pages/4718738

- [x] 0. プロジェクトセットアップ（PR #10、Issue #1、マージ済み）
- [x] 1. バックエンド: pricing_config（PR #11、Issue #2、マージ済み）
- [x] 2. バックエンド: 計算ロジック実装（PR #13、Issue #3、マージ済み）
- [ ] 3. バックエンド: REST API（Issue #4、次はここから着手）
- [ ] 4. バックエンド: テスト（Issue #5）
- [ ] 5. フロントエンド: 入力フォーム（Issue #6）
- [ ] 6. フロントエンド: 結果表示（Issue #7）
- [ ] 7. フロントエンド: テスト（Issue #8）
- [ ] 8. E2E（Issue #9）

運用: Issue単位でブランチ・PRを作成し、CI通過を確認したら自分でマージして次に進める（ユーザー確認済み）。

## レビュー

### Issue #1（0.プロジェクトセットアップ）
- Docker Compose開発環境（backend: Go+chi、frontend: Vite+React+TS）、golangci-lint設定、GitHub Actions CIを整備。
- backendのGoバージョンは1.22→1.25に変更（chi v5最新版がGo1.23必須、golangci-lint v2最新版がGo1.25必須だったため）。
- golangci-lint-action@v6はgolangci-lint v2非対応と判明し、v7に変更して解決。
- PR #10、CI（backend/frontend）green、squash-merge済み。

### Issue #2（1.バックエンド pricing_config）
- `backend/internal/pricingconfig`にアプリ仕様v6の全数値テーブルをカテゴリ別ファイルで実装。
- Yen/Rate/YenRange/RateRangeの共通型で固定値とレンジを統一表現。
- 市区町村緯度経度データはgeodataサブパッケージ（go:embed）としてプレースホルダのみ用意、実データ収集は別タスク。
- 世帯タイプ別テーブルの網羅性テストを追加。
- PR #11、CI green、squash-merge済み。

### Issue #3（2.バックエンド計算ロジック実装）
- `backend/internal/calc`にpricing_configを使った5カテゴリの計算関数を実装。
- CategoryResult{Fixed, Variable}で分岐確定額と自然変動レンジを分離保持。
- 家具家電⇔引越し業者費用チェックリストのカスケードはResolveChecklistを唯一の入口にして二重計上を防止（排他性テストで検証）。
- 距離解決（都道府県/市区町村→km）はスコープ外とし、Input.DistanceKMを呼び出し側解決済みの値として受け取る設計に決定。
- 節約シミュレーションはHouseholdMovingCostを月・曜日だけ差し替えて再利用（式の二重実装を回避）。
- 原状回復費用の居住3年デフォルトケースがアプリ仕様v6の検算値（150,000円〜250,000円）と一致することをテストで確認。
- PR #13、CI green、squash-merge済み。詳細な境界値網羅テストはIssue #5に持ち越し。
