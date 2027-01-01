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

`GET /auth/me`（Access Token必須）

```json
{ "data": { "viewer": { "id": "…", "username": "shin" } } }
```

### 4.4 トークン更新

`POST /auth/refresh`（`Content-Type: application/json` 必須。CSRF対策）

Refresh Token（HttpOnly Cookie）をローテーションし、新しいAccess Tokenを返す。

```json
{ "data": { "accessToken": "…", "expiresAt": "2026-12-16T05:00:00Z", "viewer": { "id": "…", "username": "shin" } } }
```

- Access TokenはHS256署名のJWT（有効期限15分）。フロントエンドはメモリにのみ保持する。
- ローテーション済みのトークンが再送された場合、30秒以内なら複数タブの同時更新とみなして`409 REFRESH_RACED`を返す（クライアントは再試行）。それ以降の再送は再利用とみなし、トークンファミリー全体を失効させて401を返す。

### 4.5 ログアウト

`POST /auth/logout`（`Content-Type: application/json` 必須）

Refresh Tokenのファミリーを失効させ、Cookieを削除する。204を返す。

## 5. 初回登録API

Googleログイン後、未登録のユーザーはユーザー名を登録する。招待コードは任意（誰でも登録してプロジェクトを作成できる）。

### 5.1 招待コード検証

`POST /registration/verify-invitation`

```json
{ "invitationCode": "AB23CD45" }
```

登録前に招待コードを事前確認する。登録完了時にも再検証する。

### 5.2 初回登録完了

`POST /registration/complete`

```json
{ "username": "shin", "invitationCode": "AB23CD45" }
```

- `invitationCode`は任意。指定した場合は登録と同時にそのプロジェクトへビュワーとして参加する。
  ホスト用・ゲスト用のコードは指定できない（`INVITATION_INVALID`）。登録後に`POST /albums/join`で参加する。
- 画面からは`invitationCode`を送らない。招待リンクのコードは登録・ログイン後まで保持し、マイプロジェクトを開いたときに`POST /albums/join`で参加してから「閲覧しますか？」と確認する（全ロール共通）。
- 招待コードは英大文字と数字からなる8文字（O/0・I/1/L・U/V は使用しない）。小文字・空白・ハイフンは無視する。DBにはHMAC-SHA256のみを保存する。
- `username`は1〜30文字、前後の空白なし、大文字・小文字を区別せず一意。
- 成功時は201を返し、Refresh TokenをHttpOnly Cookieで発行して登録用セッションのCookieを削除する。`album`は招待コードを指定しなかった場合`null`。

```json
{ "data": { "viewer": { "id": "…", "username": "shin" }, "album": { "id": "…", "title": "Our Memories" } } }
```

## 6. プロジェクトAPI

画面上の「プロジェクト」はDB・APIでは`album`と呼ぶ。以下はすべてAccess Tokenが必要。

| Method | Endpoint | 権限 | 説明 |
|---|---|---|---|
| GET | /albums | ログイン | 参加しているプロジェクト一覧（`role`付き） |
| POST | /albums | ログイン | プロジェクト作成。作成者がホストになる（1人20件まで） |
| POST | /albums/join/preview | ログイン | 招待コードが指すプロジェクトのタイトル・ホスト名・参加済みか・ゲスト名（ゲスト用コードの場合）・ロール・表示名の初期値（`suggestedName`）を返す（参加はしない） |
| PATCH | /account | ログイン | アカウントのユーザー名を変更 `{ "username": "…" }`（1〜30文字、重複は409 `USERNAME_TAKEN`） |
| POST | /albums/join | ログイン | 招待コードで参加 `{ "invitationCode": "…", "displayName": "…" }`（表示名は任意。空ならゲスト・ホスト用コードの名前、なければアカウント名。ビュワー用は何人でも同じコードで参加できる）（メンバー用はビュワー、ゲスト用はそのゲスト）。参加済みなら200（ロールは変えない。ただしホスト用のコードではホストになる）、新規参加は201 |
| PATCH | /albums/:albumId/membership | 参加者 | このプロジェクトでの自分の表示名を設定 `{ "displayName": "…" }`（1〜50文字）。`album.nameConfirmed`がtrueになる。招待コードで`displayName`なしに参加した直後はfalseで、画面でははじめて閲覧するときに設定する |
| GET | /albums/:albumId | 参加者 | 全ページの内容（album・memories・messages・bouquet）。ゲストの`messages`は自分宛てと宛先なしのみ |
| PATCH | /albums/:albumId | ホスト | タイトル・説明の更新 |
| DELETE | /albums/:albumId | ホスト | プロジェクト削除（写真は削除ジョブで非同期に削除） |
| DELETE | /albums/:albumId/membership | 参加者 | 退出（ホストは、ほかにホストがいる場合のみ退出できる） |
| GET | /albums/:albumId/members | ホスト | 参加者一覧（`username`はプロジェクトでの表示名、`accountName`はアカウント名） |
| DELETE | /albums/:albumId/members/:memberId | ホスト | ビュワー・ゲストを外す（ゲストの紐付けも外れ、そのゲストのコードを再び使える） |
| GET | /albums/:albumId/invitations | ホスト | 発行済みのビュワー用招待コード一覧（平文は含まない。ゲスト用は含まない） |
| POST | /albums/:albumId/invitations | ホスト | 招待コード発行 `{ "expiresInDays": 7, "role": "viewer", "name": "田中さん" }`（1〜30日、既定7日。`role`は`viewer`（既定）または`host`。ホスト用は招待する人の`name`が必須で、参加時の表示名の初期値になる）。ホスト用は1回だけ使え、参加した人はホストになる（参加済みのビュワー・ゲストはホストに変わる。1プロジェクト10人まで）。平文のコードはこのレスポンスでのみ返す |
| DELETE | /albums/:albumId/invitations/:invitationId | ホスト | 招待コードを無効にする |
| GET | /albums/:albumId/guests | ホスト | ゲスト（メッセージを贈る相手）の一覧。参加済みユーザー名・有効なコードの期限付き |
| POST | /albums/:albumId/guests | ホスト | ゲストを登録 `{ "name": "佐藤先生" }`（1プロジェクト100人まで） |
| PATCH | /albums/:albumId/guests/:guestId | ホスト | 名前を変更（宛先にしているメッセージの宛名も変わる） |
| DELETE | /albums/:albumId/guests/:guestId | ホスト | ゲストを削除。宛先にしているメッセージがあれば409 `GUEST_IN_USE`。参加済みならプロジェクトからも外す |
| POST | /albums/:albumId/guests/:guestId/invitation | ホスト | ゲスト専用の招待コードを発行 `{ "expiresInDays": 30 }`（既定30日）。以前のコードは無効になる。1つのゲストに参加できるのは1人 |

`POST /albums/join`と`POST /albums/join/preview`は合わせて接続元IP・ユーザーごとに10分間で20回までに制限する。

## 7. ページ編集API（ホストのみ）

| Method | Endpoint | 説明 |
|---|---|---|
| POST | /albums/:albumId/memories | 思い出のページ追加（multipart: `photo`, `title`, `date`(YYYY-MM-DD), `description`, `photoCaption`） |
| PATCH | /albums/:albumId/memories/:memoryId | 更新（multipart。`photo`は任意） |
| POST | /albums/:albumId/collages | コラージュのページ追加（multipart: `title`, `date`, `description`, `layout`(`grid`/`feature`/`scatter`), `photoOrder`, `photos`）。写真は2〜9枚 |
| PATCH | /albums/:albumId/collages/:memoryId | コラージュの更新（項目は追加と同じ）。`photoOrder`に含まれない既存の写真は削除する |
| DELETE | /albums/:albumId/memories/:memoryId | 削除（コラージュも同じ） |
| PUT | /albums/:albumId/memories/order | 並び替え `{ "ids": [...] }`（コラージュを含む全件を指定） |
| POST | /albums/:albumId/messages | メッセージ追加（JSON: `senderName`, `recipientName`, `guestId`, `content`, `signature`）。`guestId`を指定すると宛名はゲストの名前になり、そのゲストとホスト・ビュワーにだけ表示される。`guestId`がnullなら`recipientName`必須で全員に表示 |
| PATCH | /albums/:albumId/messages/:messageId | 更新 |
| DELETE | /albums/:albumId/messages/:messageId | 削除 |
| PUT | /albums/:albumId/messages/order | 並び替え |

コラージュは思い出のページの1種（`kind: "collage"`）で、`memories`の一覧に写真1枚のページ（`kind: "photo"`）と同じ並び順で含まれる。`photoOrder`は並べる順に繰り返し指定し、値は保存済みの写真のIDか、新しい写真を表す`new`とする。`new`には`photos`のファイルを先頭から順に割り当てる。

## 8. 花束API・写真配信

| Method | Endpoint | 権限 | 説明 |
|---|---|---|---|
| POST | /albums/:albumId/bouquet | 参加者 | 花束に写真を追加（multipart: `photo`。1プロジェクト300枚・1人10枚まで。花束に咲くのは60枚までで、61枚目以降は待ち行列に入る。花束の写真をタップすると上に投げられて行列の末尾に回り、行列の先頭の写真がその場所に咲く（行列は閲覧者のブラウザごと）） |
| PUT | /albums/:albumId/bouquet/:photoId | 投稿者 | 花束の写真を差し替える（multipart: `photo`）。花束の中の位置は変わらない |
| DELETE | /albums/:albumId/bouquet/:photoId | 投稿者・ホスト | 花束から写真を外す |
| GET | /files/{key}?exp=&sig= | 署名付きURL | 写真の配信 |

- 写真はJPEG・PNG・WebP、10MBまで。形式はContent-Typeではなく内容から判定する。フロントエンドはアップロード前に長辺2048pxのJPEGに縮小する。
- 写真はR2（S3互換）またはローカルディスクに保存し、バケットは非公開のままAPIサーバー経由で配信する。
- レスポンスの`photoUrl`は1〜2時間有効な署名付きURL。同一オリジンのため、花束画像の合成（canvas）とダウンロードが可能。
- 花束の形はフロントエンドで写真の順番から合成する（黄金角でドーム状に配置）。参加者は合成した画像をPNGで保存できる。

## 9. 認証・認可方針

### 9.1 認証

保護対象APIではAccess Tokenを検証する。

認証に失敗した場合は401を返す。

### 9.2 認可

アルバムおよびアルバム配下のリソースにアクセスする場合、AlbumViewerによる所属確認を行う。

ロールはプロジェクトごとに`album_viewers.role`で管理する。

- Host（プロジェクトの作成者と、ホスト用の招待コードで参加した人。複数可）：プロジェクトの編集・削除、招待コードの発行、ビュワー・ゲストの管理
- Viewer（ビュワー用の招待コードで参加）：すべてのページの閲覧と花束への写真の追加
- Guest（ゲスト用の招待コードで参加。メッセージを贈る相手）：自分宛てと宛先なしのメッセージ、思い出・花束の閲覧と花束への写真の追加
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
| REFRESH_RACED | 409 | 直前に別のリクエストでトークン更新済み（再試行する） |
| LIMIT_EXCEEDED | 409 | 件数の上限超過 |
| HOST_CANNOT_LEAVE | 409 | ホストは退出できない |
| UNSUPPORTED_PHOTO | 400 / 413 | 写真の形式・サイズが不正 |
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

- Editor権限の付与・剥奪API
- アルバムの高度な管理API
- 操作履歴の取得API
- Appleログイン

## 15. 実装状況

1. API共通仕様とエラー形式（済）
2. Google OAuth認証（済）
3. 初回登録API（済。招待コードは任意に変更）
4. Access Token・Refresh Token管理（済）
5. プロジェクト作成・一覧・詳細・削除API（済）
6. 招待コードの発行・参加API（済）
7. 思い出・メッセージの編集API（済）
8. 花束写真API・写真配信（済）
9. デプロイ構成（Docker・自動マイグレーション）（済）
10. セキュリティレビュー・本番運用（監視・バックアップ）
