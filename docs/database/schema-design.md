# Database Schema Design

## 1. Overview

Memoriaのデータベース設計を定義する。

### 1.1 Database

- RDBMS: PostgreSQL
- Primary Key: UUID
- Timestamp: TIMESTAMPTZ
- Database access: Go / pgx
- Photo storage: Cloudflare R2

### 1.2 Design Principles

- データの整合性をデータベース制約によって保証する。
- 外部キーによってテーブル間の関連を管理する。
- 認証情報とユーザー情報を分離する。
- アルバムへの所属関係とコンテンツを分離する。
- 招待コードや認証トークンを平文で保存しない。
- 将来的なEditor権限の追加を考慮する。
- 写真データはR2に保存し、DBにはオブジェクトキーを保存する。
- R2など外部サービスとの整合性はOutboxパターンで管理する。

### 1.3 Common Conventions

- UUIDは`gen_random_uuid()`で生成する。
- `created_at`は`CURRENT_TIMESTAMP`をデフォルト値とする。
- `updated_at`はアプリケーション側で更新する。
- 外部キーの削除動作は各テーブルの定義に従う。
- 文字列の長さや数値の範囲など、可能な制約はDBで保証する。

## 2. Tables

MVPでは以下の12テーブルを使用する（`000002_host_viewer_projects`で花束写真とプロジェクト単位のロールを追加）。

| Table | Description |
|---|---|
| viewers | ユーザー情報 |
| auth_identities | 外部認証アカウントとの紐付け |
| albums | アルバム情報 |
| album_viewers | ユーザーとプロジェクト（アルバム）の所属関係・ロール |
| album_invitations | アルバム招待コード |
| memories | 思い出情報 |
| messages | メッセージ情報 |
| refresh_tokens | Refresh Token管理 |
| registration_sessions | 初回登録用セッション |
| oauth_transactions | OAuth一時情報 |
| r2_deletion_jobs | R2オブジェクト削除ジョブ |
| bouquet_photos | 花束ページの写真 |

## 3. Table Definitions

### 3.1 viewers

ユーザーの基本情報を管理する。ホスト/ビュワーはプロジェクトごとのロールとして`album_viewers.role`で管理する（`system_role`は000002で廃止）。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | ユーザーID |
| username | VARCHAR(30) | NOT NULL | ユーザー名 |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新日時 |

制約:

- usernameは全ユーザー間で一意とする。
- usernameは大文字・小文字を区別せず一意とする。
- usernameは空文字・空白のみを許可しない。
- usernameの最大文字数は30文字とする。
- usernameの前後に空白を含めない。
- ロールはサーバー側（album_viewers.role）でのみ管理する。

実装上の制約:

- usernameの大文字・小文字を区別しない一意性は`UNIQUE INDEX ON lower(username)`で保証する。
- usernameの形式はBackendでも検証する。

### 3.2 auth_identities

外部認証プロバイダーのアカウントとViewerを紐付ける。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | 認証情報ID |
| viewer_id | UUID | FK, NOT NULL | Viewer ID |
| provider | VARCHAR(20) | NOT NULL | 認証プロバイダー |
| provider_user_id | VARCHAR(255) | NOT NULL | プロバイダー側のユーザーID |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新日時 |

制約:

- UNIQUE(provider, provider_user_id)
- UNIQUE(viewer_id, provider)
- providerはMVPでは`google`のみを許可する。
- 将来的なAppleなどのProvider追加を考慮する。
- viewer_idは`viewers.id`を参照する。
- Viewer削除時はCASCADE削除する。

### 3.3 albums

プロジェクト（画面上の呼び名。DB上はalbums）の基本情報を管理する。誰でも作成でき、作成者がホストになる。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | アルバムID |
| title | VARCHAR(255) | NOT NULL | アルバム名 |
| description | TEXT | NOT NULL | アルバム説明 |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新日時 |

方針:

- `code`（運営による手動発行用の識別コード）は000002で廃止した。
- Album削除時は関連する所属・招待・Memory・MessageをCASCADE削除する。

### 3.4 album_viewers

ViewerとAlbumの所属関係を管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | 所属ID |
| album_id | UUID | FK, NOT NULL | アルバムID |
| viewer_id | UUID | FK, NOT NULL | ユーザーID |
| role | VARCHAR(20) | NOT NULL, DEFAULT 'viewer' | host / viewer / guest |
| joined_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 参加日時 |

制約:

- UNIQUE(album_id, viewer_id)
- roleは`host`・`viewer`・`guest`のみ許可する（guestは000003で追加）。
- ホストは複数置ける（000004で1プロジェクト1人の部分一意インデックスを削除。上限10人はBackendで検証）。表示するホスト名は最初に参加したホスト。
- プロジェクト作成時に作成者を`host`、招待コードで参加したユーザーを`viewer`として登録する。
- album_idは`albums.id`を参照する。
- viewer_idは`viewers.id`を参照する。
- AlbumまたはViewer削除時はCASCADE削除する。

### 3.5 album_invitations

アルバムへの参加に使用する招待コードを管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | 招待ID |
| album_id | UUID | FK, NOT NULL | 対象アルバムID |
| code_hash | VARCHAR(255) | UNIQUE, NOT NULL | 招待コードのハッシュ |
| expires_at | TIMESTAMPTZ | NOT NULL | 有効期限 |
| revoked_at | TIMESTAMPTZ | NULL | 無効化日時 |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |

制約・方針:

- 招待コードは平文で保存しない。
- 有効期限を過ぎた招待コードは利用できない。
- revoked_atが設定された招待コードは利用できない。
- 登録完了時にも招待コードを再検証する。
- Album削除時はCASCADE削除する。
- 招待コードの検証・参加処理はトランザクション内で行う。

### 3.6 memories

アルバムに紐付く思い出情報を管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | Memory ID |
| album_id | UUID | FK, NOT NULL | 所属アルバムID |
| sort_order | INTEGER | NOT NULL | 表示順 |
| title | VARCHAR(255) | NOT NULL | タイトル |
| date | DATE | NOT NULL | 思い出の日付 |
| description | TEXT | NOT NULL | 説明 |
| kind | VARCHAR(20) | NOT NULL, DEFAULT 'photo' | ページの種類（photo / collage） |
| layout | VARCHAR(20) | NULL可 | コラージュの並べ方（grid / feature / scatter）。photoではNULL |
| photo_key | TEXT | photoでは必須、collageではNULL | R2オブジェクトキー |
| photo_caption | TEXT | NOT NULL | 写真の説明 |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新日時 |

制約・方針:

- sort_orderは0以上とする。
- UNIQUE(album_id, sort_order)とする。
- 一意制約はDEFERRABLE INITIALLY IMMEDIATEとする。
- 並び替え時はトランザクション内で制約を遅延させ、最終状態で一意性を保証する。
- 写真本体はCloudflare R2に保存する。
- PostgreSQLにはR2のオブジェクトキーを保存する。
- 写真の公開URLを永続的な識別子として扱わない。
- オブジェクトキーはアップロードごとに新規生成し、再利用しない。
- Memory削除時はR2削除ジョブを同一DBトランザクション内で登録する。

#### memory_photos

コラージュ（kind = collage）の写真を管理する。1ページ2〜9枚（枚数はアプリケーションで検証する）。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | 写真ID |
| memory_id | UUID | FK (CASCADE), NOT NULL | コラージュのMemory ID |
| sort_order | INTEGER | NOT NULL | 並べる順。UNIQUE(memory_id, sort_order)（DEFERRABLE） |
| photo_key | TEXT | UNIQUE, NOT NULL | R2オブジェクトキー |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |
- Album削除時も関連MemoryのR2削除ジョブを登録する。

### 3.7 messages

アルバムに紐付くメッセージを管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | Message ID |
| album_id | UUID | FK, NOT NULL | 所属アルバムID |
| sort_order | INTEGER | NOT NULL | 表示順 |
| sender_name | VARCHAR(255) | NOT NULL | 送り主の表示名 |
| recipient_name | VARCHAR(255) | NOT NULL | 宛先の表示名 |
| content | TEXT | NOT NULL | メッセージ本文 |
| signature | VARCHAR(255) | NOT NULL | 署名 |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新日時 |

制約・方針:

- sort_orderは0以上とする。
- UNIQUE(album_id, sort_order)とする。
- 一意制約はDEFERRABLE INITIALLY IMMEDIATEとする。
- 並び替え時はトランザクション内で制約を遅延させる。
- sender_nameとrecipient_nameは現時点では表示用の文字列として扱う。
- Viewerとの外部キー関係は設けない。
- Album削除時はCASCADE削除する。

### 3.8 refresh_tokens

Refresh Tokenを管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | Token ID |
| viewer_id | UUID | FK, NOT NULL | ユーザーID |
| token_hash | VARCHAR(255) | UNIQUE, NOT NULL | Tokenのハッシュ |
| family_id | UUID | NOT NULL | TokenファミリーID |
| expires_at | TIMESTAMPTZ | NOT NULL | 有効期限 |
| revoked_at | TIMESTAMPTZ | NULL | 失効日時 |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |

方針:

- Refresh Tokenはハッシュ化して保存する。
- Token更新時は旧Tokenを失効させる。
- Token再利用を検知した場合は関連するTokenファミリーを失効させる。
- Viewer削除時はCASCADE削除する。

### 3.9 registration_sessions

初回登録処理専用の一時セッションを管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | セッションID |
| token_hash | VARCHAR(255) | UNIQUE, NOT NULL | セッションTokenのハッシュ |
| provider | VARCHAR(20) | NOT NULL | 認証プロバイダー |
| provider_user_id | VARCHAR(255) | NOT NULL | プロバイダー側のユーザーID |
| expires_at | TIMESTAMPTZ | NOT NULL | 有効期限 |
| used_at | TIMESTAMPTZ | NULL | 使用日時 |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |

方針:

- 初期有効期限は10分とする。
- 登録処理以外のAPIには利用できない。
- 使用済みセッションは再利用できない。
- Tokenはハッシュ化して保存する。
- providerはMVPでは`google`のみを許可する。

### 3.10 oauth_transactions

OAuth認証処理に必要な一時情報を管理する。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | トランザクションID |
| provider | VARCHAR(20) | NOT NULL | 認証プロバイダー |
| state_hash | VARCHAR(255) | UNIQUE, NOT NULL | stateのハッシュ |
| nonce_hash | VARCHAR(255) | NOT NULL | nonceのハッシュ |
| code_verifier_encrypted | TEXT | NOT NULL | 暗号化したPKCE verifier |
| expires_at | TIMESTAMPTZ | NOT NULL | 有効期限 |
| consumed_at | TIMESTAMPTZ | NULL | 使用日時 |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |

方針:

- providerはMVPでは`google`のみを許可する。
- stateはハッシュ化して保存する。
- nonceはハッシュ化して保存する。
- PKCE code_verifierはトークン交換時に必要なため、暗号化して保存する。
- 一度使用したOAuth transactionは再利用できない。
- OAuth callback時にはstate、nonce、有効期限、未使用状態を検証する。
- code_verifierの暗号化鍵はDBに保存せず、環境変数等で安全に管理する。

### 3.11 r2_deletion_jobs

Cloudflare R2上のオブジェクト削除処理を管理するOutboxテーブル。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | ジョブID |
| object_key | TEXT | UNIQUE, NOT NULL | R2オブジェクトキー |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'pending' | ジョブ状態 |
| attempt_count | INTEGER | NOT NULL, DEFAULT 0 | 試行回数 |
| next_attempt_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 次回実行日時 |
| locked_at | TIMESTAMPTZ | NULL | 処理開始日時 |
| last_error | TEXT | NULL | 最終エラー |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 更新日時 |
| completed_at | TIMESTAMPTZ | NULL | 完了日時 |

制約:

- statusは`pending`、`processing`、`completed`、`failed`のみ許可する。
- attempt_countは0以上とする。
- object_keyは一意とする。
- object_keyはアップロードごとに新規生成し、再利用しない。
- MemoryやAlbumへの外部キーは設定しない。

処理方針:

1. Memory削除時、同一DBトランザクション内で削除ジョブを登録する。
2. Album削除時、関連Memoryのphoto_keyを取得し、削除ジョブを登録してからAlbumを削除する。
3. Workerがpending状態かつnext_attempt_atを過ぎたジョブを取得する。
4. WorkerはR2オブジェクトを削除する。
5. 削除成功時はcompletedに更新する。
6. 削除失敗時はattempt_countを増加させ、指数バックオフで再試行する。
7. 最大10回失敗した場合はfailedに更新する。
8. processing状態のまま一定時間経過したジョブは、Worker再起動などによる処理中断と判断し、再試行対象に戻す。
9. R2削除は冪等性を前提とし、対象オブジェクトが既に存在しない場合も削除成功として扱う。
10. failedジョブは管理者が確認し、必要に応じて再実行できるようにする。

再試行方針:

- 指数バックオフを使用する。
- 待機時間には上限を設定する。
- 実際の待機時間にはランダムな揺らぎ（jitter）を加える。
- 最大試行回数は10回とする。

### 3.12 bouquet_photos

最終ページの花束を構成する写真。ホスト・ビュワーともに追加できる。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | 写真ID |
| album_id | UUID | FK, NOT NULL | アルバムID |
| viewer_id | UUID | FK, NOT NULL | 投稿したユーザー |
| photo_key | TEXT | UNIQUE, NOT NULL | R2オブジェクトキー |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 投稿日時 |

方針:

- 花束の形（配置）はクライアントで写真の順番から決定し、DBには保存しない。
- 上限：1プロジェクト300枚、1人10枚（Backendで検証）。
- 削除できるのは投稿者本人とホスト。削除時・Album削除時はR2削除ジョブを登録する。

その他の追加カラム（000002）:

- `album_invitations.created_by`：招待コードを発行したホスト（ON DELETE SET NULL）。
- `refresh_tokens.rotated_at`：ローテーション日時。直後（30秒以内）の旧トークン再送は複数タブの同時更新とみなし、再利用検知の対象外とする。

### 3.13 album_guests（000003）

ホストが先に登録するゲスト（メッセージを贈る相手）。ゲストごとに専用の招待コードを発行し、そのコードで参加したユーザーを紐付ける。

| Column | Type | Constraint | Description |
|---|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() | ゲストID |
| album_id | UUID | FK, NOT NULL | アルバムID（CASCADE） |
| name | VARCHAR(50) | NOT NULL | ゲストの名前（メッセージの宛名） |
| viewer_id | UUID | FK, NULL | ゲストとして参加したユーザー（参加前はNULL、ON DELETE SET NULL） |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 登録日時 |

- UNIQUE(album_id, viewer_id)：1人のユーザーは1つのプロジェクトで1人のゲストにしかなれない。
- 上限：1プロジェクト100人（Backendで検証）。

その他の追加カラム（000003）:

- `album_invitations.guest_id`：ゲスト用の招待コード（NULLはビュワー用。ON DELETE CASCADE）。ゲストに参加できるのは1人で、別の人が紐付いているゲストのコードは使えない。
- `messages.guest_id`：宛先のゲスト（NULLは宛先なしで全員に表示。ON DELETE RESTRICT）。`recipient_name`には宛名のスナップショットを保存し、表示はゲストの名前を優先する。ゲスト（role = 'guest'）には自分宛てと宛先なしのメッセージだけを返す。

その他の追加カラム（000004）:

- `album_invitations.role`：参加したときのロール（`viewer` / `host`、既定`viewer`）。
- `album_invitations.used_by`・`used_at`：ホスト用のコードを使ったユーザーと日時（ホスト用は1回だけ使える）。
- `album_invitations.name`：ホスト用のコードで招待する人の名前。
- `album_viewers.display_name`：プロジェクトごとの表示名（NULLならアカウントの`viewers.username`を表示）。はじめて閲覧するときに入力し、初期値はゲスト・ホスト用コードの名前（ビュワーはアカウント名）。花束の投稿者名・参加者一覧・ホスト名はこの表示名を使う。
- `album_viewers.name_confirmed`：本人が表示名を設定したか（000005）。招待コードで参加した直後はfalseで、はじめて閲覧するときに設定する。

## 4. Index Design

| Table | Index | Purpose |
|---|---|---|
| viewers | UNIQUE INDEX (lower(username)) | 大文字・小文字を区別しない一意性 |
| auth_identities | UNIQUE(provider, provider_user_id) | 外部認証アカウントの一意性 |
| auth_identities | UNIQUE(viewer_id, provider) | 同一Providerの重複紐付け防止 |
| albums | UNIQUE(code) | アルバム識別コード |
| album_viewers | UNIQUE(album_id, viewer_id) | 重複参加防止 |
| album_viewers | (viewer_id, album_id) | ユーザー所属アルバム検索 |
| album_invitations | UNIQUE(code_hash) | 招待コード検索 |
| memories | UNIQUE(album_id, sort_order) | アルバム内表示順の一意性 |
| messages | UNIQUE(album_id, sort_order) | アルバム内表示順の一意性 |
| refresh_tokens | UNIQUE(token_hash) | Token検索 |
| refresh_tokens | (family_id) | Tokenファミリー検索 |
| registration_sessions | UNIQUE(token_hash) | 登録セッション検索 |
| oauth_transactions | UNIQUE(state_hash) | OAuth transaction検索 |
| r2_deletion_jobs | UNIQUE(object_key) | 重複削除ジョブ防止 |
| r2_deletion_jobs | (status, next_attempt_at) | Workerの実行対象検索 |

実際のクエリとEXPLAINを確認し、必要に応じて調整する。

## 5. Referential Integrity

### 5.1 Foreign Keys

| Child | Column | Parent | ON DELETE |
|---|---|---|---|
| auth_identities | viewer_id | viewers.id | CASCADE |
| album_viewers | album_id | albums.id | CASCADE |
| album_viewers | viewer_id | viewers.id | CASCADE |
| album_invitations | album_id | albums.id | CASCADE |
| memories | album_id | albums.id | CASCADE |
| memory_photos | memory_id | memories.id | CASCADE |
| messages | album_id | albums.id | CASCADE |
| refresh_tokens | viewer_id | viewers.id | CASCADE |

### 5.2 Tables Without Foreign Keys

以下のテーブルは意図的に外部キーを持たない。

- registration_sessions
- oauth_transactions
- r2_deletion_jobs

registration_sessionsとoauth_transactionsは認証処理中の一時情報であり、r2_deletion_jobsは元のMemoryやAlbumが削除された後も処理を継続する必要があるためである。

## 6. Deletion Policy

### 6.1 Album Deletion

Albumを削除すると、以下をCASCADE削除する。

- album_viewers
- album_invitations
- memories
- messages

ただし、Memoryに紐付くR2オブジェクトはDBのCASCADEだけでは削除できない。

そのため、Album削除処理では次の操作を同一DBトランザクション内で実施する。

1. 対象Albumに紐付くMemoryのphoto_keyを取得する。
2. photo_keyごとにr2_deletion_jobsを登録する。
3. Albumを削除する。
4. トランザクションをコミットする。

DBトランザクションが失敗した場合、削除ジョブも登録されない。

### 6.2 Viewer Deletion

Viewerを削除すると、以下をCASCADE削除する。

- auth_identities
- refresh_tokens
- album_viewers

Viewer削除によってAlbumやAlbum内コンテンツは削除しない。

### 6.3 Memory Deletion

Memory削除時は、次の操作を同一DBトランザクション内で実施する。

1. 対象Memoryのphoto_keyを取得する。
2. r2_deletion_jobsに削除ジョブを登録する。
3. Memoryを削除する。
4. トランザクションをコミットする。

R2削除はWorkerが非同期で実施する。

### 6.4 Physical Deletion

MVPではAlbum、Viewer、Memory、Messageを物理削除する。

R2削除ジョブは処理履歴として保持し、完了済みジョブも原則として削除しない。

## 7. Authorization

ロールはプロジェクトごとに決まる（あるプロジェクトのホストが、別のプロジェクトではビュワーになりうる）。

| Resource | Operation | Host（そのプロジェクトの作成者） | Viewer（招待コードで参加） |
|---|---|---|---|
| Album | Read | Allow | Allow |
| Album | Create | 誰でも作成可（作成者がHost） | 誰でも作成可（作成者がHost） |
| Album | Update | Allow | Deny |
| Album | Delete | Allow | Deny |
| Memory | Read | Allow | Allow |
| Memory | Create | Allow | Deny |
| Memory | Update | Allow | Deny |
| Memory | Delete | Allow | Deny |
| Message | Read | Allow | Allow |
| Message | Create | Allow | Deny |
| Message | Update | Allow | Deny |
| Message | Delete | Allow | Deny |
| AlbumViewer | Manage | Allow | Deny |
| AlbumInvitation | Manage | Allow | Deny |
| BouquetPhoto | Create | Allow | Allow |
| BouquetPhoto | Delete | Allow | 自分の写真のみ |

未参加のユーザーには、プロジェクトの存在を開示しない（404）。

- Editor権限はMVP後に実装する。
- 認可判定は必ずBackendで実施する。
- クライアントから送信されたroleやviewerIdを認可の根拠として使用しない。
- Viewerは所属しているAlbumのコンテンツのみ閲覧できる。

## 8. Open Questions

以下は実装時に確定する事項とする。

1. 招待コードの利用回数制限
2. Messageの送り主・宛先とViewerの関連付け
3. Hostの初期作成・権限付与方法
4. failed状態のR2削除ジョブに対する管理者向け再実行方法
5. R2削除ジョブの保持期間・監視方法

## 9. Implementation Policy

以下の順序で実装する。

1. PostgreSQL migration
2. Database connection / transaction management
3. Repository
4. Service
5. Handler
6. Authentication / Authorization
7. Unit tests / Integration tests
8. R2 deletion worker
9. API integration

DB制約による整合性保証とBackend側の入力検証を併用する。

外部サービスとの処理はDBトランザクションに含めず、Outboxパターンなどを使用する。