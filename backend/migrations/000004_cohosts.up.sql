-- =========================================
-- 000004_cohosts.up.sql
-- ホスト用の招待コードで、1つのプロジェクトにホストを複数置けるようにする。
-- =========================================

-- 1. ホストは1プロジェクト1人という制約をなくす。
DROP INDEX IF EXISTS album_viewers_album_host_uidx;

-- 2. 招待コードで参加したときのロール（viewer: ビュワー用 / host: ホスト用）。
-- ホスト用のコードは1回だけ使える（used_by・used_at）。
ALTER TABLE album_invitations
    ADD COLUMN role VARCHAR(20) NOT NULL DEFAULT 'viewer';

ALTER TABLE album_invitations
    ADD CONSTRAINT album_invitations_role_check
        CHECK (role IN ('viewer', 'host'));

ALTER TABLE album_invitations
    ADD COLUMN used_by UUID,
    ADD COLUMN used_at TIMESTAMPTZ;

ALTER TABLE album_invitations
    ADD CONSTRAINT album_invitations_used_by_fkey
        FOREIGN KEY (used_by)
        REFERENCES viewers (id)
        ON DELETE SET NULL;
