# Entity Relationship Diagram

## 1. Overview

Memoriaのデータベースにおけるテーブル間の関連を示す。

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
```

## 3. Relationship Details

| Parent | Child | Relationship | Description |
|---|---|---|---|
| viewers | auth_identities | 1:N | 1ユーザーに複数の認証情報を紐付け可能 |
| viewers | refresh_tokens | 1:N | 1ユーザーが複数のRefresh Tokenを保持可能 |
| viewers | album_viewers | 1:N | 1ユーザーが複数のアルバムに参加可能 |
| albums | album_viewers | 1:N | 1アルバムに複数のユーザーが参加可能 |
| albums | album_invitations | 1:N | 1アルバムに複数の招待コードを発行可能 |
| albums | memories | 1:N | 1アルバムに複数のMemoryを登録可能 |
| albums | messages | 1:N | 1アルバムに複数のMessageを登録可能 |

## 4. Tables Without Direct Foreign Keys

### registration_sessions

初回登録処理中のユーザーを識別するための一時セッション。

Google認証で検証したproviderとprovider_user_idを保持する。登録完了時にViewerとAuthIdentityを作成する。

### oauth_transactions

OAuth認証処理の一時情報を管理する。

state、nonce、PKCE code_verifierを保持し、認証処理の完了後に再利用できない状態にする。

## 5. Important Constraints

- auth_identities: UNIQUE(provider, provider_user_id)
- auth_identities: UNIQUE(viewer_id, provider)
- album_viewers: UNIQUE(album_id, viewer_id)
- albums: UNIQUE(code)
- album_invitations: UNIQUE(code_hash)

## 6. Notes

- Hostの権限はviewers.system_roleで管理する。
- Editor権限はMVP後にalbum_viewersまたは独立した権限テーブルで拡張する。
- Memoryの写真本体はR2に保存し、DBにはphoto_keyを保存する。
- Album codeとAlbum Invitation codeは別の概念として管理する。
- 削除時の外部キー動作はschema-design.mdのDeletion Policyで確定する。