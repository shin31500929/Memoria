# Entity Relationship Diagram

## 1. Overview

Memoriaのデータベースにおけるテーブル間の関連を示す。

MVPでは11テーブルを使用する。

## 2. ER Diagram

```mermaid
erDiagram
    VIEWERS ||--o{ AUTH_IDENTITIES : has
    VIEWERS ||--o{ REFRESH_TOKENS : has
    VIEWERS ||--o{ ALBUM_VIEWERS : joins

    ALBUMS ||--o{ ALBUM_VIEWERS : contains
    ALBUMS ||--o{ ALBUM_INVITATIONS : has
    ALBUMS ||--o{ MEMORIES : contains
    ALBUMS ||--o{ MESSAGES : contains

    VIEWERS {
        uuid id PK
        varchar username UK
        varchar system_role
        timestamptz created_at
        timestamptz updated_at
    }

    AUTH_IDENTITIES {
        uuid id PK
        uuid viewer_id FK
        varchar provider
        varchar provider_user_id
        timestamptz created_at
        timestamptz updated_at
    }

    ALBUMS {
        uuid id PK
        varchar code UK
        varchar title
        text description
        timestamptz created_at
        timestamptz updated_at
    }

    ALBUM_VIEWERS {
        uuid id PK
        uuid album_id FK
        uuid viewer_id FK
        timestamptz joined_at
    }

    ALBUM_INVITATIONS {
        uuid id PK
        uuid album_id FK
        varchar code_hash UK
        timestamptz expires_at
        timestamptz revoked_at
        timestamptz created_at
    }

    MEMORIES {
        uuid id PK
        uuid album_id FK
        integer sort_order
        varchar title
        date date
        text description
        text photo_key
        text photo_caption
        timestamptz created_at
        timestamptz updated_at
    }

    MESSAGES {
        uuid id PK
        uuid album_id FK
        integer sort_order
        varchar sender_name
        varchar recipient_name
        text content
        varchar signature
        timestamptz created_at
        timestamptz updated_at
    }

    REFRESH_TOKENS {
        uuid id PK
        uuid viewer_id FK
        varchar token_hash UK
        uuid family_id
        timestamptz expires_at
        timestamptz revoked_at
        timestamptz created_at
    }

    REGISTRATION_SESSIONS {
        uuid id PK
        varchar token_hash UK
        varchar provider
        varchar provider_user_id
        timestamptz expires_at
        timestamptz used_at
        timestamptz created_at
    }

    OAUTH_TRANSACTIONS {
        uuid id PK
        varchar provider
        varchar state_hash UK
        varchar nonce_hash
        text code_verifier_encrypted
        timestamptz expires_at
        timestamptz consumed_at
        timestamptz created_at
    }

    R2_DELETION_JOBS {
        uuid id PK
        text object_key UK
        varchar status
        integer attempt_count
        timestamptz next_attempt_at
        timestamptz locked_at
        text last_error
        timestamptz created_at
        timestamptz updated_at
        timestamptz completed_at
    }
```

## 3. Relationship Details

| Parent | Child | Relationship | ON DELETE | Description |
|---|---|---|---|---|
| viewers | auth_identities | 1:N | CASCADE | 1ユーザーに複数の認証情報を紐付け可能 |
| viewers | refresh_tokens | 1:N | CASCADE | 1ユーザーが複数のRefresh Tokenを保持可能 |
| viewers | album_viewers | 1:N | CASCADE | 1ユーザーが複数のアルバムに参加可能 |
| albums | album_viewers | 1:N | CASCADE | 1アルバムに複数のユーザーが参加可能 |
| albums | album_invitations | 1:N | CASCADE | 1アルバムに複数の招待コードを発行可能 |
| albums | memories | 1:N | CASCADE | 1アルバムに複数のMemoryを登録可能 |
| memories | memory_photos | 1:N | CASCADE | コラージュのページに複数の写真を登録可能 |
| albums | messages | 1:N | CASCADE | 1アルバムに複数のMessageを登録可能 |

## 4. Tables Without Direct Foreign Keys

### 4.1 registration_sessions

初回登録処理中のユーザーを識別するための一時セッション。

Google認証で検証したproviderとprovider_user_idを保持する。

登録完了時にViewerとAuthIdentityを作成する。

### 4.2 oauth_transactions

OAuth認証処理の一時情報を管理する。

以下の情報を保持する。

- provider
- state_hash
- nonce_hash
- code_verifier_encrypted
- expires_at
- consumed_at

認証処理の完了後は再利用できない状態にする。

### 4.3 r2_deletion_jobs

Cloudflare R2のオブジェクト削除処理を管理する。

MemoryやAlbumが削除された後も削除処理を継続する必要があるため、MemoryやAlbumへの外部キーは設けない。

削除ジョブは次の状態を持つ。

- pending
- processing
- completed
- failed

Workerが非同期で削除を実行し、失敗時には再試行する。

## 5. Important Constraints

### 5.1 Unique Constraints

- viewers: UNIQUE INDEX (lower(username))
- auth_identities: UNIQUE(provider, provider_user_id)
- auth_identities: UNIQUE(viewer_id, provider)
- albums: UNIQUE(code)
- album_viewers: UNIQUE(album_id, viewer_id)
- album_invitations: UNIQUE(code_hash)
- memories: UNIQUE(album_id, sort_order)
- messages: UNIQUE(album_id, sort_order)
- refresh_tokens: UNIQUE(token_hash)
- registration_sessions: UNIQUE(token_hash)
- oauth_transactions: UNIQUE(state_hash)
- r2_deletion_jobs: UNIQUE(object_key)

### 5.2 Check Constraints

- viewers.system_role: host / viewer
- memories.sort_order: 0以上
- messages.sort_order: 0以上
- r2_deletion_jobs.status: pending / processing / completed / failed
- r2_deletion_jobs.attempt_count: 0以上

### 5.3 Indexes

- album_viewers(viewer_id, album_id)
- refresh_tokens(family_id)
- r2_deletion_jobs(status, next_attempt_at)

## 6. Deletion Policy

### 6.1 Album Deletion

Album削除時は以下をCASCADE削除する。

- album_viewers
- album_invitations
- memories
- messages

ただし、Memoryの写真本体はR2に保存されているため、DBのCASCADEだけでは削除されない。

Album削除処理では、Memoryのphoto_keyを取得してr2_deletion_jobsに登録した後、Albumを削除する。

これらは同一DBトランザクション内で実施する。

### 6.2 Viewer Deletion

Viewer削除時は以下をCASCADE削除する。

- auth_identities
- refresh_tokens
- album_viewers

AlbumやAlbum内のコンテンツは削除しない。

### 6.3 Memory Deletion

Memory削除時は、R2削除ジョブを登録してからMemoryを削除する。

R2削除はWorkerが非同期で実施する。

## 7. Notes

- Hostの権限はviewers.system_roleで管理する。
- Editor権限はMVP後にalbum_viewersまたは独立した権限テーブルで拡張する。
- Memoryの写真本体はR2に保存し、DBにはphoto_keyを保存する。
- Album codeとAlbum Invitation codeは別の概念として管理する。
- Messageのsender_nameとrecipient_nameは現時点では表示用文字列として扱う。
- OAuth一時情報は有効期限と使用済み状態を管理する。
- R2削除ジョブは元のMemoryやAlbumが削除された後も保持する。
- R2オブジェクトキーは再利用しない。
- DBのCASCADE削除とR2の物理削除は別の仕組みで管理する。