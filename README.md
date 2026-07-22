# MovingHouseSimurator
引越し費用のシミュレーションをしてくれるアプリ

## 開発環境の起動（Docker）

```
docker compose up
```

- フロントエンド（Vite dev server）: http://localhost:5173
- バックエンド（Go API）: http://localhost:8081 （ヘルスチェック: `GET /api/health`）

ソースコードは `./frontend`, `./backend` をコンテナにマウントしているため、ローカルでの変更がそのまま反映される。
- フロントエンドはVite標準のホットリロードが効く
- バックエンドはコンテナ起動時に依存解決（`go mod tidy`）してから `go run .` するため、コード変更を反映するにはコンテナの再起動が必要（`docker compose restart backend`）

初回起動時は依存関係のダウンロードでネットワークアクセスが必要。

