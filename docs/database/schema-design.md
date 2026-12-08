# Database Schema Design

## 1. Overview

Memoriaのデータベース設計を定義する。

### 1.1 Database

- RDBMS: PostgreSQL
- Primary Key: UUID
- Timestamp: TIMESTAMPTZ
- Database access: Go / pgx

### 1.2 Design Principles

- データの整合性をデータベース制約によって保証する。
- 外部キーによってテーブル間の関連を管理する。
- 認証情報とユーザー情報を分離する。
- アルバムへの所属関係とコンテンツを分離する。
- 招待コードや認証トークンを平文で保存しない。
- 将来的なEditor権限の追加を考慮する。
- 写真データはオブジェクトストレージに保存し、DBにはオブジェクトキーを保存する。

## 2. Tables

MVPでは以下の10テーブルを基本構成とする。

| Table | Description |
|---|---|
| viewers | ユーザー情報・システムロール |
| auth_identities | 外部認証アカウントとの紐付け |
| albums | アルバム情報 |
| album_viewers | ユーザーとアルバムの所属関係 |
| album_invitations | アルバム招待コード |
| memories | 思い出情報 |
| messages | メッセージ情報 |
| refresh_tokens | Refresh Token管理 |
| registration_sessions | 初回登録用セッション |
| oauth_transactions | OAuth一時情報 |

## 3. Table Definitions

### 3.1 viewers

ユーザーの基本情報とアプリケーション全体のシステムロールを管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK | ユーザーID |
| username | VARCHAR(30) | NOT NULL | ユーザー名 |
| system_role | VARCHAR(20) | NOT NULL | host / viewer |
| created_at | TIMESTAMPTZ | NOT NULL | 作成日時 |
| updated_at | TIMESTAMPTZ | NOT NULL | 更新日時 |

制約:
- usernameは全ユーザー間で一意とする。
- usernameは大文字・小文字を区別せず一意とする。
- usernameの最大文字数は30文字とする。
- 新規登録時にusernameを設定する。
- system_roleはhostまたはviewerのみ許可する。
- 新規登録時のデフォルトロールはviewerとする。
- Host権限はサーバー側でのみ管理する。

### 3.2 auth_identities

外部認証プロバイダーのアカウントとViewerを紐付ける。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK | 認証情報ID |
| viewer_id | UUID | FK, NOT NULL | Viewer ID |
| provider | VARCHAR(20) | NOT NULL | 認証プロバイダー |
| provider_user_id | VARCHAR(255) | NOT NULL | プロバイダー側のユーザーID |
| created_at | TIMESTAMPTZ | NOT NULL | 作成日時 |
| updated_at | TIMESTAMPTZ | NOT NULL | 更新日時 |

制約:
- UNIQUE(provider, provider_user_id)
- UNIQUE(viewer_id, provider)
- providerはMVPではgoogleのみを利用する。将来的なapple対応を考慮する。

### 3.3 albums

アルバムの基本情報を管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK | アルバムID |
| code | VARCHAR(50) | UNIQUE, NOT NULL | アルバム識別コード |
| title | VARCHAR(255) | NOT NULL | アルバム名 |
| description | TEXT | NOT NULL | アルバム説明 |
| created_at | TIMESTAMPTZ | NOT NULL | 作成日時 |
| updated_at | TIMESTAMPTZ | NOT NULL | 更新日時 |

`code`はアルバム識別用のコードであり、参加用招待コードとは別に管理する。

### 3.4 album_viewers

ViewerとAlbumの所属関係を管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK | 所属ID |
| album_id | UUID | FK, NOT NULL | アルバムID |
| viewer_id | UUID | FK, NOT NULL | ユーザーID |
| joined_at | TIMESTAMPTZ | NOT NULL | 参加日時 |

制約:
- UNIQUE(album_id, viewer_id)

### 3.5 album_invitations

アルバムへの参加に使用する招待コードを管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK | 招待ID |
| album_id | UUID | FK, NOT NULL | 対象アルバムID |
| code_hash | VARCHAR(255) | UNIQUE, NOT NULL | 招待コードのハッシュ |
| expires_at | TIMESTAMPTZ | NOT NULL | 有効期限 |
| revoked_at | TIMESTAMPTZ | NULL | 無効化日時 |
| created_at | TIMESTAMPTZ | NOT NULL | 作成日時 |

制約・方針:
- 招待コードは平文で保存しない。
- 有効期限を過ぎた招待コードは利用できない。
- revoked_atが設定された招待コードは利用できない。
- 登録完了時にも招待コードを再検証する。

### 3.6 memories

アルバムに紐付く思い出情報を管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK | Memory ID |
| album_id | UUID | FK, NOT NULL | 所属アルバムID |
| sort_order | INTEGER | NOT NULL | 表示順 |
| title | VARCHAR(255) | NOT NULL | タイトル |
| date | DATE | NOT NULL | 思い出の日付 |
| description | TEXT | NOT NULL | 説明 |
| photo_key | TEXT | NOT NULL | R2オブジェクトキー |
| photo_caption | TEXT | NOT NULL | 写真の説明 |
| created_at | TIMESTAMPTZ | NOT NULL | 作成日時 |
| updated_at | TIMESTAMPTZ | NOT NULL | 更新日時 |

方針:
- 写真本体はCloudflare R2に保存する。
- PostgreSQLにはR2のオブジェクトキーを保存する。
- 表示順はsort_orderで管理する。
- 写真の公開URLを永続的な識別子として扱わない。

### 3.7 messages

アルバムに紐付くメッセージを管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK | Message ID |
| album_id | UUID | FK, NOT NULL | 所属アルバムID |
| sort_order | INTEGER | NOT NULL | 表示順 |
| sender_name | VARCHAR(255) | NOT NULL | 送り主の表示名 |
| recipient_name | VARCHAR(255) | NOT NULL | 宛先の表示名 |
| content | TEXT | NOT NULL | メッセージ本文 |
| signature | VARCHAR(255) | NOT NULL | 署名 |
| created_at | TIMESTAMPTZ | NOT NULL | 作成日時 |
| updated_at | TIMESTAMPTZ | NOT NULL | 更新日時 |

方針:
- 表示順はsort_orderで管理する。
- sender_nameとrecipient_nameは現時点では表示用の文字列として扱う。
- Viewerとの外部キー関係は、要件が確定するまで設けない。

### 3.8 refresh_tokens

Refresh Tokenを管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK | Token ID |
| viewer_id | UUID | FK, NOT NULL | ユーザーID |
| token_hash | VARCHAR(255) | UNIQUE, NOT NULL | Tokenのハッシュ |
| family_id | UUID | NOT NULL | TokenファミリーID |
| expires_at | TIMESTAMPTZ | NOT NULL | 有効期限 |
| revoked_at | TIMESTAMPTZ | NULL | 失効日時 |
| created_at | TIMESTAMPTZ | NOT NULL | 作成日時 |

方針:
- Refresh Tokenはハッシュ化して保存する。
- Token更新時は旧Tokenを失効させる。
- Token再利用を検知した場合は関連するTokenファミリーを失効させる。

### 3.9 registration_sessions

初回登録処理専用の一時セッションを管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK | セッションID |
| token_hash | VARCHAR(255) | UNIQUE, NOT NULL | セッションTokenのハッシュ |
| provider | VARCHAR(20) | NOT NULL | 認証プロバイダー |
| provider_user_id | VARCHAR(255) | NOT NULL | プロバイダー側のユーザーID |
| expires_at | TIMESTAMPTZ | NOT NULL | 有効期限 |
| used_at | TIMESTAMPTZ | NULL | 使用日時 |
| created_at | TIMESTAMPTZ | NOT NULL | 作成日時 |

方針:
- 初期有効期限は10分とする。
- 登録処理以外のAPIには利用できない。
- 使用済みセッションは再利用できない。
- Tokenはハッシュ化して保存する。

### 3.10 oauth_transactions

OAuth認証処理に必要な一時情報を管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK | トランザクションID |
| state_hash | VARCHAR(255) | UNIQUE, NOT NULL | stateのハッシュ |
| nonce | VARCHAR(255) | NOT NULL | nonce |
| code_verifier_encrypted | TEXT | NOT NULL | 暗号化したPKCE verifier |
| expires_at | TIMESTAMPTZ | NOT NULL | 有効期限 |
| consumed_at | TIMESTAMPTZ | NULL | 使用日時 |
| created_at | TIMESTAMPTZ | NOT NULL | 作成日時 |

方針:
- stateはハッシュ化して保存する。
- PKCE code_verifierはトークン交換時に必要なため、暗号化して保存する。
- 一度使用したOAuth transactionは再利用できない。
- nonceの保存形式・暗号化要否は実装時にセキュリティレビューで確定する。

## 4. Index Design

以下のインデックスを基本候補とする。

| Table | Index | Purpose |
|---|---|---|
| auth_identities | UNIQUE(provider, provider_user_id) | 外部認証アカウントの一意性 |
| auth_identities | UNIQUE(viewer_id, provider) | 同一Providerの重複紐付け防止 |
| album_viewers | UNIQUE(album_id, viewer_id) | 重複参加防止 |
| album_viewers | (viewer_id, album_id) | ユーザー所属アルバム検索 |
| memories | (album_id, sort_order) | アルバム内Memory取得 |
| messages | (album_id, sort_order) | アルバム内Message取得 |
| refresh_tokens | UNIQUE(token_hash) | Token検索 |
| registration_sessions | UNIQUE(token_hash) | 登録セッション検索 |
| oauth_transactions | UNIQUE(state_hash) | OAuth transaction検索 |

実際のクエリとEXPLAINを確認し、必要に応じて調整する。

## 5. Referential Integrity

- auth_identities.viewer_id → viewers.id
- album_viewers.album_id → albums.id
- album_viewers.viewer_id → viewers.id
- album_invitations.album_id → albums.id
- memories.album_id → albums.id
- messages.album_id → albums.id
- refresh_tokens.viewer_id → viewers.id

外部キーのON DELETE動作は、データ削除方針の確定後に決定する。

## 6. Deletion Policy

以下は未確定事項とする。

- Album削除時にMemory・Message・AlbumViewer・AlbumInvitationを連動削除するか。
- Viewer削除時にAuthIdentity・Refresh Token・AlbumViewerを連動削除するか。
- Memory削除時にR2オブジェクトを即時削除するか。
- AlbumやMemoryを物理削除するか、論理削除するか。

R2の削除はDBトランザクションと同時に実行できないため、削除処理の順序と失敗時の再試行方法を別途設計する。

## 7. Authorization

MVPの権限は以下とする。

| Resource | Operation | Host | Viewer |
|---|---|---|---|
| Album | Read | Allow | Joined albums only |
| Album | Create | Allow | Deny |
| Album | Update | Allow | Deny |
| Album | Delete | Allow | Deny |
| Memory | Read | Allow | Joined albums only |
| Memory | Create | Allow | Deny |
| Memory | Update | Allow | Deny |
| Memory | Delete | Allow | Deny |
| Message | Read | Allow | Joined albums only |
| Message | Create | Allow | Deny |
| Message | Update | Allow | Deny |
| Message | Delete | Allow | Deny |
| AlbumViewer | Manage | Allow | Deny |
| AlbumInvitation | Manage | Allow | Deny |

Editor権限はMVP後に実装する。

認可判定は必ずBackendで実施する。クライアントから送信されたroleやviewerIdを認可の根拠として使用しない。

## 8. Open Questions

以下は実装前に確定する。

1. Album削除時の関連データの扱い
2. R2オブジェクトの削除・更新方針
3. 招待コードの利用回数制限
4. Messageの送り主・宛先とViewerの関連付け
5. OAuth一時情報の保存先とnonceの保護方式
6. Hostの初期作成・権限付与方法
7. sort_orderの一意性をアルバム内で保証するか

## 9. Implementation Policy

この設計をレビューした後、PostgreSQL migrationを作成する。

DB制約、Repository、Service、Handler、認証・認可テストの順に実装を進める。