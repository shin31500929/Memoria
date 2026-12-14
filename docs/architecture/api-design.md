# Memoria API設計書（API Design）

## 1. 目的

本ドキュメントでは、MemoriaのバックエンドAPIの仕様を定義する。

APIはフロントエンドとバックエンド間のデータ連携を担い、認証・認可・入力値検証を通じて安全なデータアクセスを提供する。

## 2. 基本方針

### 2.1 API設計方針

- REST APIを採用する
- JSON形式でデータを送受信する
- HTTPS通信を必須とする
- 認証が必要なAPIにはアクセストークンを要求する
- 認可処理はバックエンド側で実施する
- 入力値の検証をバックエンド側で実施する
- エラー形式を統一する

### 2.2 ベースURL

開発環境：

`http://localhost:8080/api/v1`

本番環境：

`https://<production-domain>/api/v1`

※本番ドメインはデプロイ環境確定後に決定する。

### 2.3 共通ヘッダー

リクエスト：

| Header | 説明 |
|---|---|
| Content-Type | application/json |
| Accept | application/json |
| Authorization | Bearer {access_token} |

認証APIなど、アクセストークンを必要としないAPIではAuthorizationヘッダーを省略する。

Refresh TokenはHttpOnly Cookieで送信する。

### 2.4 共通レスポンス形式

成功時：

```json
{
  "data": {}
}
```

失敗時：

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "入力内容が正しくありません"
  }
}
```

エラーコードはAPI全体で統一する。

## 3. HTTPステータスコード

| Status | 用途 |
|---|---|
| 200 | 正常終了 |
| 201 | リソース作成成功 |
| 204 | 正常終了・レスポンスボディなし |
| 400 | リクエスト不正 |
| 401 | 未認証 |
| 403 | 権限不足 |
| 404 | リソースが存在しない |
| 409 | リソースの競合 |
| 422 | 入力値の意味的な検証エラー |
| 429 | リクエスト制限超過 |
| 500 | サーバー内部エラー |

## 4. 認証API

### 4.1 Googleログイン開始

`GET /auth/google`

Google OAuth 2.0 Authorization Code Flowを開始する。

処理：

1. state、nonce、PKCE関連情報を生成する
2. サーバー側に一時保存する
3. Googleの認証画面へリダイレクトする

認証情報はサーバー側で管理し、クライアントから受け取った値を信用しない。

### 4.2 Googleログインコールバック

`GET /auth/google/callback`

Googleからの認証結果を受け取る。

処理：

1. stateを検証する
2. Authorization Codeを検証する
3. Googleからトークンを取得する
4. ID Tokenを検証する
5. `AuthIdentity`を検索する
6. 登録済みならログイン処理を行う
7. 未登録なら初回登録処理へ進む

初回登録の場合は、登録専用セッションを発行する。

### 4.3 ログインユーザー取得

`GET /auth/me`

認証済みユーザーの情報を取得する。

成功レスポンス例：

```json
{
  "data": {
    "viewer": {
      "id": "viewer-001"
    }
  }
}
```

### 4.4 トークン更新

`POST /auth/refresh`

Refresh Tokenを使用して新しいAccess TokenとRefresh Tokenを発行する。

Refresh TokenはHttpOnly Cookieで送信する。

トークンのローテーションと再利用検知を実施する。

### 4.5 ログアウト

`POST /auth/logout`

現在のRefresh Tokenを無効化し、Cookieを削除する。

## 5. 初回登録API

### 5.1 招待コード検証

`POST /registration/verify-invitation`

リクエスト：

```json
{
  "invitationCode": "example-invitation-code"
}
```

処理：

1. 登録専用セッションを検証する
2. 招待コードを検証する
3. 有効期限と失効状態を確認する
4. 登録対象のアルバムを特定する

成功レスポンス：

```json
{
  "data": {
    "valid": true,
    "album": {
      "id": "album-001",
      "title": "Our Memories"
    }
  }
}
```

このAPIでの検証は事前確認であり、登録完了時にも招待コードを再検証する。

### 5.2 初回登録完了

`POST /registration/complete`

リクエスト：

```json
{
  "invitationCode": "AB23CD45",
  "username": "shin"
}
```

招待コードは英大文字と数字からなる8文字とする（読み間違えやすい O/0・I/1/L・U/V は使用しない）。入力時の小文字・空白・ハイフンは無視する。DBにはサーバーの秘密鍵によるHMAC-SHA256のみを保存する。

`username`は1〜30文字、前後の空白なし、大文字・小文字を区別せず一意とする（`viewers.username`の制約に従う）。

成功時は201を返し、Refresh TokenをHttpOnly Cookieで発行して登録用セッションのCookieを削除する。

成功レスポンス：

```json
{
  "data": {
    "viewer": { "id": "viewer-001", "username": "shin" },
    "album": { "id": "album-001", "title": "Our Memories" }
  }
}
```

処理：

1. 登録専用セッションを検証する
2. セッションに紐づくProviderとProvider User IDを取得する
3. 招待コードを再検証する
4. Viewerを作成する
5. AuthIdentityを作成する
6. AlbumViewerを作成する
7. 登録専用セッションを使用済みにする
8. 通常の認証セッションを発行する

Viewer、AuthIdentity、AlbumViewerの作成は1つのトランザクションで実行する。

## 6. アルバムAPI

### 6.1 アルバム一覧取得

`GET /albums`

ログインユーザーが所属するアルバム一覧を取得する。

成功レスポンス：

```json
{
  "data": {
    "albums": [
      {
        "id": "album-001",
        "title": "Our Memories",
        "description": "一緒に過ごした日々を、もう一度。"
      }
    ]
  }
}
```

### 6.2 アルバム詳細取得

`GET /albums/:albumId`

指定されたアルバムの詳細情報を取得する。

対象アルバムへの所属を確認する。

### 6.3 アルバム参加

`POST /albums/join`

既存ユーザーが招待コードを使用して別のアルバムに参加する。

リクエスト：

```json
{
  "invitationCode": "example-invitation-code"
}
```

処理：

1. ログインユーザーを特定する
2. 招待コードを検証する
3. 招待対象のアルバムを特定する
4. AlbumViewerを作成する

既存のViewer、AuthIdentityは新規作成しない。

## 7. Memory API

### 7.1 Memory一覧取得

`GET /albums/:albumId/memories`

指定されたアルバムのMemory一覧を取得する。

アルバムへの所属を確認する。

### 7.2 Memory詳細取得

`GET /albums/:albumId/memories/:memoryId`

指定されたMemoryの詳細を取得する。

Memoryが指定されたアルバムに所属していることを確認する。

## 8. Message API

### 8.1 Message一覧取得

`GET /albums/:albumId/messages`

指定されたアルバムのMessage一覧を取得する。

アルバムへの所属を確認する。

### 8.2 Message詳細取得

`GET /albums/:albumId/messages/:messageId`

指定されたMessageの詳細を取得する。

Messageが指定されたアルバムに所属していることを確認する。

## 9. 認証・認可方針

### 9.1 認証

保護対象APIではAccess Tokenを検証する。

認証に失敗した場合は401を返す。

### 9.2 認可

アルバムおよびアルバム配下のリソースにアクセスする場合、AlbumViewerによる所属確認を行う。

MVPでは以下の方針とする。

- Host：すべての管理操作を許可
- Viewer：所属アルバムの閲覧のみ許可
- Editor：MVPでは未実装

権限のない操作には403を返す。

他ユーザーのリソースの存在を開示しない場合は404を返す。

## 10. バリデーション

バックエンドでは以下を検証する。

- 必須項目の存在
- データ型
- 文字列の長さ
- 不正な形式
- UUIDなどの識別子の形式
- 招待コードの有効性
- リソース間の関連性
- ユーザーの所属関係

フロントエンドのバリデーションは補助とし、バックエンド側の検証を必須とする。

## 11. エラーハンドリング

| Error Code | HTTP Status | 説明 |
|---|---:|---|
| VALIDATION_ERROR | 400 | 入力値不正 |
| UNAUTHORIZED | 401 | 認証失敗 |
| FORBIDDEN | 403 | 権限不足 |
| NOT_FOUND | 404 | リソース不存在 |
| CONFLICT | 409 | データ競合 |
| INVITATION_INVALID | 422 | 招待コード無効 |
| INVITATION_EXPIRED | 422 | 招待コード期限切れ |
| REGISTRATION_SESSION_EXPIRED | 401 | 登録用セッション期限切れ |
| REGISTRATION_SESSION_USED | 401 | 登録用セッション使用済み |
| USERNAME_TAKEN | 409 | ユーザー名が使用済み |
| RATE_LIMITED | 429 | リクエスト制限超過 |
| INTERNAL_ERROR | 500 | サーバー内部エラー |

エラー応答には内部実装情報、SQL、スタックトレース、秘密情報を含めない。

## 12. セキュリティ要件

- HTTPSを必須とする
- OAuthのstate、nonce、PKCEを検証する
- Access TokenとRefresh Tokenを適切に管理する
- Refresh TokenをCookieで安全に送信する
- CSRF対策を実施する
- 招待コードを平文で保存しない
- 招待コードの試行回数を制限する
- 登録完了時に招待コードを再検証する
- 認証・認可をすべてバックエンドで実施する
- 不正なリソースアクセスを防止する
- ログにトークンや招待コードを出力しない

## 13. テスト方針

### 13.1 認証

- Googleログイン成功
- OAuth state不正
- ID Token不正
- 未登録ユーザーの初回登録
- 登録済みユーザーのログイン
- Refresh Token更新成功
- Refresh Token再利用拒否
- ログアウト後のRefresh Token利用拒否

### 13.2 アルバム

- 所属アルバム一覧取得
- 所属アルバム詳細取得
- 未所属アルバムへのアクセス拒否
- 招待コードによる参加成功
- 無効・期限切れ招待コードによる参加拒否
- 同一アルバムへの重複参加防止

### 13.3 Memory・Message

- 所属アルバムのデータ取得
- 未所属アルバムのデータ取得拒否
- 別アルバムに属するIDを指定した取得拒否

## 14. MVP対象外

以下はMVP後に実装する。

- Memoryの作成・更新・削除API
- Messageの作成・更新・削除API
- Editor権限の付与・剥奪API
- アルバムの高度な管理API
- 操作履歴の取得API
- Appleログイン

## 15. 実装順序

1. API共通仕様とエラー形式
2. Google OAuth認証
3. 初回登録API
4. Access Token・Refresh Token管理
5. アルバム一覧・詳細API
6. 招待コードによるアルバム参加API
7. Memory取得API
8. Message取得API
9. 認証・認可テスト
10. セキュリティレビュー