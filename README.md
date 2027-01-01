# Memoria

写真とメッセージで「思い出のアルバム」をつくり、招待した人と一緒に見られるWebサービス。
最後のページでは、参加者みんなが追加した写真が一つの花束になり、画像として保存できる。

## できること

- Googleアカウントでログイン
- **ホスト**（プロジェクトの作成者）
  - プロジェクトの作成・削除
  - 思い出のページ（写真とテキスト、複数の写真を並べるコラージュ）・メッセージのページの編集
  - 招待コード（招待リンク）の発行・無効化、参加者の管理
- **ビュワー**（招待コードで参加した人）
  - アルバムの閲覧
- **ホスト・ビュワー共通**
  - 最終ページの花束に写真を追加（複数の写真で花束の形を作る）
  - 花束を画像（PNG）としてダウンロード

ロールはプロジェクトごとに決まり、誰でもプロジェクトを作ってホストになれる。

## 構成

- フロントエンド: React + TypeScript + Vite（`src/`）
- バックエンド: Go + Gin + PostgreSQL（`backend/`）
- 写真: Cloudflare R2（S3互換）またはローカルディスク
- 設計書: `docs/`（API: `docs/architecture/api-design.md`、デプロイ: `docs/deployment.md`）

## ローカル開発

```bash
# DB
cd backend && cp .env.example .env   # 値を設定する（COOKIE_SECURE=false, FRONTEND_URL=http://localhost:5173）
docker compose up -d
AUTO_MIGRATE=true go run ./cmd/api   # http://localhost:8080

# フロントエンド（/api は 8080 に転送される）
npm install
npm run dev                           # http://localhost:5173
```

Google Cloud Consoleのリダイレクト URI に `http://localhost:8080/api/v1/auth/google/callback` を登録しておく。

## テスト

```bash
npm test && npm run lint && npm run build
cd backend && go test ./...
# DBを使うテスト: MEMORIA_TEST_DATABASE_URL にマイグレーション済みのテスト用DBを指定する
```

## デプロイ

`docs/deployment.md` を参照。リポジトリ直下の `Dockerfile` でフロントエンドとAPIを1つのイメージにまとめる。
