-- =========================================
-- 000002_host_viewer_projects.up.sql
-- 誰でもプロジェクト（アルバム）を作成でき、作成者がそのプロジェクトのホストになる。
-- ホスト/ビュワーはアプリ全体ではなくプロジェクトごとのロールとして管理する。
-- =========================================

-- 1. ロールをプロジェクト単位に移す。
ALTER TABLE album_viewers
    ADD COLUMN role VARCHAR(20) NOT NULL DEFAULT 'viewer';

ALTER TABLE album_viewers
    ADD CONSTRAINT album_viewers_role_check
        CHECK (role IN ('host', 'viewer'));

-- 1つのプロジェクトのホストは1人。
CREATE UNIQUE INDEX album_viewers_album_host_uidx
    ON album_viewers (album_id)
    WHERE role = 'host';

ALTER TABLE viewers DROP CONSTRAINT viewers_system_role_check;
ALTER TABLE viewers DROP COLUMN system_role;

-- 2. albums.code は運営による手動発行用だったため廃止する。
ALTER TABLE albums DROP CONSTRAINT albums_code_key;
ALTER TABLE albums DROP COLUMN code;

-- 3. 招待コードの発行者を記録する。
ALTER TABLE album_invitations
    ADD COLUMN created_by UUID;

ALTER TABLE album_invitations
    ADD CONSTRAINT album_invitations_created_by_fkey
        FOREIGN KEY (created_by)
        REFERENCES viewers (id)
        ON DELETE SET NULL;

-- 4. Refresh Tokenのローテーション日時。
-- 複数タブからの同時更新を再利用（不正利用）と区別するために使用する。
ALTER TABLE refresh_tokens
    ADD COLUMN rotated_at TIMESTAMPTZ;

-- 5. 花束ページの写真（ホスト・ビュワーともにアップロードできる）。
CREATE TABLE bouquet_photos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    album_id UUID NOT NULL,
    viewer_id UUID NOT NULL,
    photo_key TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT bouquet_photos_album_id_fkey
        FOREIGN KEY (album_id)
        REFERENCES albums (id)
        ON DELETE CASCADE,

    CONSTRAINT bouquet_photos_viewer_id_fkey
        FOREIGN KEY (viewer_id)
        REFERENCES viewers (id)
        ON DELETE CASCADE,

    CONSTRAINT bouquet_photos_photo_key_key
        UNIQUE (photo_key)
);

CREATE INDEX bouquet_photos_album_created_idx
    ON bouquet_photos (album_id, created_at);
