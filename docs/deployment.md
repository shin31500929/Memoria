# Memoria デプロイ手順（Deployment）

Memoriaは、フロントエンド（Vite）とAPI（Go）を1つのDockerイメージで配信する。
同一オリジンで動くため、CORSやクロスサイトCookieの設定は不要。

## 1. 構成

| 役割 | 推奨サービス（例） | 備考 |
|---|---|---|
| アプリ（Dockerイメージ） | Google Cloud Run / Render / Fly.io など | `PORT`で待ち受け。HTTPS必須 |
| PostgreSQL | Neon / Supabase / Cloud SQL など | `DATABASE_URL`に`sslmode=require`を付ける |
| 写真の保存先 | Cloudflare R2（S3互換） | バケットは非公開のまま。写真はAPI経由で配信 |

コンテナのディスクは再起動で消えるため、本番では必ず`STORAGE_DRIVER=s3`を使う。

## 2. 事前準備

### 2.1 Google OAuth

1. Google Cloud Consoleで「OAuth クライアントID（ウェブアプリケーション）」を作成する。
2. 承認済みのリダイレクトURIに `https://<本番ドメイン>/api/v1/auth/google/callback` を登録する。
3. OAuth同意画面を「本番環境」に公開する（テスト中のままだと、登録したテストユーザーしかログインできない）。
   使用するスコープは `openid` のみ（基本スコープなのでGoogleの審査は不要）。
   公開前に「ブランディング」ページで次を登録しないと「アプリを公開」が押せない。
   - アプリのホームページ: `https://<本番ドメイン>/`
   - プライバシーポリシー: `https://<本番ドメイン>/privacy`
   - 利用規約: `https://<本番ドメイン>/terms`
   - 承認済みドメイン: `<本番ドメイン>`
   `src/pages/LegalPage.tsx` の運営者名・お問い合わせ先を実際の値に差し替えてからデプロイすること。

### 2.2 Cloudflare R2

1. バケットを作成する（公開アクセスは無効のまま）。
2. 「R2 APIトークン」でそのバケットへのオブジェクト読み書き権限を持つキーを発行する。
3. エンドポイント `https://<account_id>.r2.cloudflarestorage.com` を控える。

### 2.3 秘密鍵

以下をそれぞれ `openssl rand -base64 32` で生成する。変更すると既存のログイン・招待コードが無効になるため、安全に保管する。

- `OAUTH_ENCRYPTION_KEY`
- `INVITATION_CODE_SECRET`
- `ACCESS_TOKEN_SECRET`

## 3. 環境変数

| 変数 | 例 | 説明 |
|---|---|---|
| `DATABASE_URL` | `postgres://…?sslmode=require` | DB接続文字列 |
| `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` | | OAuthクライアント |
| `GOOGLE_REDIRECT_URL` | `https://<ドメイン>/api/v1/auth/google/callback` | |
| `FRONTEND_URL` | `https://<ドメイン>` | 同一オリジンのためアプリのURLと同じ |
| `OAUTH_ENCRYPTION_KEY` / `INVITATION_CODE_SECRET` / `ACCESS_TOKEN_SECRET` | | 2.3で生成 |
| `COOKIE_SECURE` | `true` | 本番は必ずtrue |
| `STORAGE_DRIVER` | `s3` | |
| `S3_ENDPOINT` / `S3_REGION` / `S3_BUCKET` / `S3_ACCESS_KEY_ID` / `S3_SECRET_ACCESS_KEY` | `…` / `auto` / `memoria-photos` | R2の値 |

Dockerイメージでは `AUTO_MIGRATE=true`・`STATIC_DIR=/app/dist`・`GIN_MODE=release`・`PORT=8080` が既定で設定される。
起動時に未適用のマイグレーションを自動で適用する。

## 4. ビルドとデプロイ（Cloud Runの例）

```bash
# リポジトリのルートで
gcloud builds submit --tag <region>-docker.pkg.dev/<project>/memoria/app
gcloud run deploy memoria \
  --image <region>-docker.pkg.dev/<project>/memoria/app \
  --region <region> --allow-unauthenticated \
  --set-env-vars COOKIE_SECURE=true,STORAGE_DRIVER=s3,S3_REGION=auto,... \
  --set-secrets DATABASE_URL=memoria-db-url:latest,ACCESS_TOKEN_SECRET=memoria-access:latest,...
```

ローカルで本番と同じ構成を確認する場合:

```bash
docker build -t memoria .
docker run --env-file backend/.env -p 8080:8080 memoria
```

## 5. 公開前チェックリスト

- [ ] OAuth同意画面を本番に公開し、リダイレクトURIを本番ドメインで登録した
- [ ] `COOKIE_SECURE=true`、HTTPSでのみ公開している
- [ ] 写真の保存先がR2（`STORAGE_DRIVER=s3`）になっている
- [ ] DBの自動バックアップを有効にした
- [ ] 利用規約・プライバシーポリシー（写真の取り扱い、削除方法）を用意した
- [ ] `/health` を監視している
- [ ] レート制限はインスタンスごとのメモリ管理のため、インスタンス数を増やす場合は見直す

## 6. 運用メモ

- 削除した写真は `r2_deletion_jobs` に登録され、アプリ内のWorkerが1分ごとにR2から削除する。10回失敗すると`failed`になる。
- リバースプロキシ（ロードバランサー）配下では、レート制限のIP判定のため`router.go`の`SetTrustedProxies`を設定する。
