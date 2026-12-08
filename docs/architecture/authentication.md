# Authentication Design

## 1. Overview

本ドキュメントでは、Memoriaにおける認証・ユーザー登録の設計を定義する。

### 1.1 Purpose

以下の機能を安全に実現する。

- Googleアカウントによるログイン
- 初回ログイン時のViewer登録
- 既存ユーザーの通常ログイン
- アルバム参加コードによる参加処理
- 認証状態の管理
- セッション管理

### 1.2 Scope

本設計では認証とユーザー登録を対象とする。

アルバムごとのアクセス権限については `authorization.md` で詳細を定義する。

### 1.3 Technology

| Category | Technology |
|---|---|
| Authentication Provider | Google |
| Authentication Protocol | OAuth 2.0 / OpenID Connect |
| Backend | Go / Gin |
| Database | PostgreSQL |
| Frontend | React / TypeScript |
| Session | Access Token + Refresh Token |
| Token Storage | HttpOnly Cookie |
| Communication | HTTPS |

---

## 2. Authentication Architecture

### 2.1 Separation of Responsibilities

Memoriaでは以下の3つを分離する。

**Authentication**

ユーザーの本人性を確認する。

**Registration**

Memoria内部のユーザーであるViewerを登録する。

**Authorization**

ユーザーが対象アルバムにアクセスできるかを判定する。

Google認証に成功したことだけでは、アルバムへのアクセス権限は付与されない。

### 2.2 Data Models

| Model | Responsibility |
|---|---|
| Viewer | Memoria内部のユーザー情報 |
| AuthIdentity | 外部認証プロバイダーとの紐付け |
| AlbumViewer | ViewerとAlbumの所属関係 |
| AlbumInvitation | アルバム参加コードの管理 |

### 2.3 Relationship

- Viewerは複数のAuthIdentityを保持できる。
- 1つのViewerには同じProviderのAuthIdentityを複数登録できない。
- 同じ外部認証アカウントを複数のViewerに紐付けることはできない。
- Viewerは複数のAlbumに参加できる。
- AlbumViewerはViewerとAlbumの所属関係を管理する。
- AuthIdentityは外部認証情報を管理し、Viewerの内部IDとは独立させる。
- AlbumInvitationは参加コードと対象Albumを紐付ける。

### 2.4 Database Constraints

以下の一意制約を設ける。

| Model | Constraint |
|---|---|
| AuthIdentity | provider + provider_user_id |
| AuthIdentity | viewer_id + provider |
| AlbumViewer | album_id + viewer_id |

データベースの一意制約によって、アプリケーション側の検証だけでは防げない同時登録時の重複を防止する。

---

## 3. Google Authentication

### 3.1 Authentication Flow

Google OAuthはAuthorization Code Flowを使用する。

OpenID ConnectによるIDトークンを利用し、Backend側で本人性を検証する。

### 3.2 Authentication Process

1. ユーザーがGoogleログインを選択する。
2. FrontendからBackendの認証開始エンドポイントへアクセスする。
3. Backendがstate、nonce、PKCE関連情報を生成する。
4. Backendが認証処理に必要な情報を安全に保存する。
5. Googleの認証画面へリダイレクトする。
6. Google側で認証する。
7. GoogleからBackendのCallback URLへリダイレクトする。
8. Backendがstateを検証する。
9. Backendが認可コードを使用してトークンを取得する。
10. IDトークンの署名と各種クレームを検証する。
11. AuthIdentityを検索する。
12. 初回登録または通常ログインへ分岐する。

### 3.3 ID Token Validation

Backendでは以下を検証する。

- 署名
- Issuer
- Audience
- 有効期限（exp）
- 発行時刻（iat）
- nonce

Googleの公開鍵を利用して署名を検証する。

公開鍵はGoogleのJWKSから取得し、適切にキャッシュする。

Googleから取得したsubをprovider_user_idとして使用する。

メールアドレスを外部ユーザーの識別子として使用しない。

### 3.4 OAuth Security Requirements

- stateは認証開始時に生成し、Callback時に照合する。
- stateは一度だけ使用できるようにする。
- nonceは認証開始時に生成し、ID Tokenのnonceと照合する。
- PKCEを利用し、code_verifierはBackend側で安全に管理する。
- 認可コードは一度だけ使用する。
- ID Tokenの署名、Issuer、Audience、exp、iat、nonceを検証する。
- ID Tokenの検証にはGoogleの公開鍵を使用する。
- 公開鍵のローテーションに対応する。
- OAuth処理に関する秘密情報をログに出力しない。

---

## 4. First-time Registration

### 4.1 Overview

初めてGoogleログインしたユーザーは、Memoria内部にViewerが存在しないため、新規登録処理を行う。

初回登録にはアルバム参加コードを必要とする。

### 4.2 Registration Flow

1. Google認証を完了する。
2. BackendがID Tokenを検証する。
3. AuthIdentityを検索する。
4. 該当するAuthIdentityが存在しないことを確認する。
5. 登録用の一時セッションを発行する。
6. ユーザーがアルバム参加コードを入力する。
7. Backendが参加コードの形式と有効性を確認する。
8. 登録完了APIを呼び出す。
9. Backendが登録用セッションを再検証する。
10. Backendが参加コードを再検証する。
11. Viewerを作成する。
12. AuthIdentityを作成する。
13. AlbumViewerを作成する。
14. 登録用セッションを使用済みにする。
15. データベーストランザクションをCommitする。
16. 通常のログインセッションを発行する。
17. アルバム画面へ遷移する。

### 4.3 Registration Session

登録途中のユーザーには通常のログインセッションを発行しない。

登録用セッションは以下の条件とする。

- 有効期限は短期間とする（設計初期値：10分）。
- 登録処理専用とする。
- 通常のアルバム閲覧APIには使用できない。
- 使用済みセッションは再利用できない。
- セッション情報はBackend側で安全に管理する。
- 登録用セッションは、検証済みのproviderとprovider_user_idに紐付ける。
- Frontendから送信されたprovider_user_idやメールアドレスを認証根拠として扱わない。
- 登録完了時にAuthIdentityの重複を再確認する。

登録用セッションと通常セッションは明確に区別する。

登録用セッションのトークンをDBに保存する場合は、ハッシュ化して保存する。

### 4.4 Database Transaction

以下の処理は1つのトランザクションで実行する。

1. 登録用セッションの有効性確認
2. 参加コードの有効性確認
3. Viewer INSERT
4. AuthIdentity INSERT
5. AlbumViewer INSERT
6. 登録用セッションの使用済み更新

いずれかの処理に失敗した場合はROLLBACKする。

部分的なユーザー登録を防止する。

参加コードの検証と登録完了処理の間に状態が変化することを防ぐため、必要に応じて対象レコードをロックする。

### 4.5 Registration Conflict

登録完了時に以下の状態を検出した場合は、登録処理を中断する。

- AuthIdentityが既に登録されている。
- 登録用セッションが期限切れになっている。
- 登録用セッションが既に使用されている。
- 参加コードが無効になっている。
- 対象Albumが存在しない。

登録処理を再試行する場合は、状態を再確認する。

---

## 5. Normal Login

### 5.1 Overview

既にMemoriaに登録されているユーザーは、通常ログイン処理を実行する。

### 5.2 Login Flow

1. Google認証を実行する。
2. BackendがID Tokenを検証する。
3. AuthIdentityを検索する。
4. 関連するViewerを取得する。
5. 通常ログインセッションを発行する。
6. 所属アルバム一覧を取得する。
7. ユーザーが閲覧するアルバムを選択する。

既存のViewerが存在する場合、新しいViewerは作成しない。

### 5.3 Existing User Joining Another Album

既存ユーザーが新しいアルバムに参加する場合は、新規登録とは別の処理とする。

1. 通常ログインする。
2. 参加コードを入力する。
3. Backendがログインユーザーを特定する。
4. Backendが参加コードを検証する。
5. 既存Viewerと対象Albumの存在を確認する。
6. AlbumViewerを作成する。
7. トランザクションをCommitする。

既存ViewerとAuthIdentityは再作成しない。

既に参加しているアルバムの場合は、重複登録を防止する。

参加コードの検証とAlbumViewerの作成は、同一トランザクション内で実行する。

---

## 6. Session Management

### 6.1 Session Architecture

MemoriaではAccess TokenとRefresh Tokenを使用する。

**Access Token**

- APIアクセス時の認証に使用する。
- 有効期限は短時間とする。
- Backendで署名と有効期限を検証する。

**Refresh Token**

- Access Tokenの更新に使用する。
- HttpOnly Cookieで管理する。
- DBにはハッシュ化して保存する。
- ローテーションを実施する。
- ログアウト時には失効させる。

### 6.2 Cookie Policy

Refresh Tokenを保存するCookieには以下の属性を設定する。

- HttpOnly
- Secure
- SameSite
- 適切なPath
- 適切な有効期限

CookieのDomainとSameSiteはFrontendとBackendの配置・ドメイン構成を考慮して決定する。

### 6.3 Token Storage

FrontendではRefresh TokenをJavaScriptから直接参照できないようにする。

Access Tokenの保存方法は、XSSによる漏洩リスクを考慮して決定する。

Cookieを利用する認証処理では、CSRF対策を実施する。

### 6.4 Refresh Token Rotation

Refresh Tokenを使用してAccess Tokenを更新する際には、以下を実施する。

1. Refresh Tokenの検証
2. 有効期限の確認
3. 失効状態の確認
4. 新しいRefresh Tokenの発行
5. 古いRefresh Tokenの失効
6. 新しいRefresh TokenのハッシュをDBに保存
7. 新しいAccess Tokenの発行

古いRefresh Tokenが再利用された場合は、不正利用の可能性を考慮して関連するセッションを失効させる。

### 6.5 Logout

ログアウト時には以下を実行する。

1. Backendでセッションを無効化する。
2. Refresh Tokenを失効させる。
3. Cookieを削除する。

Cookie削除時には、発行時と同じPathやDomainなどの属性を指定する。

---

## 7. API Design

### 7.1 Authentication API

| Method | Endpoint | Description |
|---|---|---|
| GET | /auth/google | Google認証開始 |
| GET | /auth/google/callback | OAuth Callback |
| GET | /auth/me | ログインユーザー取得 |
| POST | /auth/refresh | Access Token更新 |
| POST | /auth/logout | ログアウト |

### 7.2 Registration API

| Method | Endpoint | Description |
|---|---|---|
| POST | /registration/verify-invitation | 参加コード検証 |
| POST | /registration/complete | 初回登録完了 |

### 7.3 Album API

| Method | Endpoint | Description |
|---|---|---|
| GET | /albums | 所属アルバム一覧 |
| GET | /albums/:albumId | アルバム情報取得 |
| POST | /albums/join | 既存ユーザーのアルバム参加 |

### 7.4 API Security

- `/auth/google`と`/auth/google/callback`はOAuth認証処理に使用する。
- `/registration/*`は登録用セッションによる認証を必要とする。
- `/auth/me`と`/auth/logout`は通常のログインセッションを必要とする。
- `/auth/refresh`は有効なRefresh Tokenを必要とする。
- `/albums/*`は通常のログインセッションを必要とする。
- `/albums/join`は通常ログイン済みのユーザーのみ利用できる。

アルバムへのアクセス可否は、別途定義する認可ルールに従う。

アルバムの詳細なAPI仕様は `api-design.md` で定義する。

---

## 8. Security Requirements

### 8.1 OAuth Security

- stateによるCSRF対策
- stateの使い捨て
- nonceによるリプレイ対策
- PKCEの利用
- code_verifierの安全な管理
- 認可コードの使い捨て
- ID Tokenの署名検証
- Issuer検証
- Audience検証
- 有効期限検証
- 発行時刻検証
- Google公開鍵の安全な取得とキャッシュ

### 8.2 Registration Security

- 参加コードのハッシュ化
- 参加コードのレート制限
- 登録用セッションの有効期限管理
- 登録用セッションの使い捨て
- 登録用セッションと認証済み外部アカウントの紐付け
- 登録処理のトランザクション管理
- 重複登録防止
- 参加コードの登録完了時再検証

### 8.3 Session Security

- HttpOnly Cookie
- Secure Cookie
- SameSiteの適切な設定
- CSRF対策
- Refresh Tokenのハッシュ化
- Refresh Tokenローテーション
- Refresh Token再利用検出
- ログアウト時の失効処理
- セッション有効期限管理

### 8.4 Information Protection

- GoogleのID TokenをFrontendで認証根拠として扱わない。
- 秘密情報をGitにコミットしない。
- 内部エラーやSQL情報をAPIレスポンスに含めない。
- 認証情報をログに出力しない。
- トークンやCookieの値をログに出力しない。
- 通信にはHTTPSを使用する。

---

## 9. Error Handling

| Error | Description |
|---|---|
| Invalid OAuth State | state検証失敗 |
| OAuth Authentication Failed | Google認証失敗 |
| Invalid ID Token | ID Token検証失敗 |
| Registration Session Expired | 登録用セッション期限切れ |
| Registration Session Reused | 登録用セッション再利用 |
| Invalid Invitation Code | 参加コード不正 |
| Invitation Expired | 参加コード期限切れ |
| Invitation Revoked | 参加コード失効 |
| Registration Conflict | 重複登録 |
| Session Expired | セッション期限切れ |
| Refresh Token Reused | Refresh Token再利用 |
| Unauthorized | 未認証 |
| Forbidden | アルバムへのアクセス権限なし |
| Internal Server Error | 内部エラー |

エラーレスポンスには内部実装の詳細を含めない。

---

## 10. Implementation Order

実装は以下の順序で進める。

1. 認証フローの確定
2. データモデル・DB制約の確認
3. 参加コード管理方式の設計
4. Google OAuth設定
5. OAuth Callback実装
6. ID Token検証
7. AuthIdentity検索
8. 登録用セッション実装
9. 参加コード検証
10. Viewer・AuthIdentity・AlbumViewer登録
11. 通常セッション実装
12. Refresh Tokenローテーション
13. ログアウト実装
14. 既存ユーザーのアルバム参加処理
15. 認証テスト
16. セキュリティテスト

---

## 11. Future Considerations

将来的な拡張を考慮し、以下は初回公開後の実装対象とする。

- Appleログイン
- 複数の認証プロバイダーの追加
- Editor権限の付与
- アルバム管理機能
- 参加コードの再発行・複数発行
- セッション管理機能の拡張