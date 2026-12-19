-- =========================================
-- 000003_guests.up.sql
-- ゲスト（メッセージを贈る相手）。ホストが名前を先に登録し、ゲストごとの招待コードを発行する。
-- ゲストとして参加した人には、自分宛てと宛先なし（みんなへ）のメッセージだけを表示する。
-- =========================================

-- 1. ゲストの名簿。viewer_id はゲスト用の招待コードで参加したユーザー（参加前はNULL）。
CREATE TABLE album_guests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    album_id UUID NOT NULL,
    name VARCHAR(50) NOT NULL,
    viewer_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT album_guests_album_id_fkey
        FOREIGN KEY (album_id)
        REFERENCES albums (id)
        ON DELETE CASCADE,

    CONSTRAINT album_guests_viewer_id_fkey
        FOREIGN KEY (viewer_id)
        REFERENCES viewers (id)
        ON DELETE SET NULL,

    -- 1人のユーザーは1つのプロジェクトで1人のゲストにしかなれない。
    CONSTRAINT album_guests_album_viewer_key
        UNIQUE (album_id, viewer_id)
);

CREATE INDEX album_guests_album_created_idx
    ON album_guests (album_id, created_at);

-- 2. 参加者のロールに guest を追加する。
ALTER TABLE album_viewers DROP CONSTRAINT album_viewers_role_check;
ALTER TABLE album_viewers
    ADD CONSTRAINT album_viewers_role_check
        CHECK (role IN ('host', 'viewer', 'guest'));

-- 3. ゲスト用の招待コード（guest_id がNULLのものはメンバー用）。
ALTER TABLE album_invitations
    ADD COLUMN guest_id UUID;

ALTER TABLE album_invitations
    ADD CONSTRAINT album_invitations_guest_id_fkey
        FOREIGN KEY (guest_id)
        REFERENCES album_guests (id)
        ON DELETE CASCADE;

CREATE INDEX album_invitations_guest_id_idx
    ON album_invitations (guest_id);

-- 4. メッセージの宛先のゲスト（NULLは宛先なし＝全員に表示）。
-- 宛先になっているゲストは削除できない（アプリ側でも確認する）。
ALTER TABLE messages
    ADD COLUMN guest_id UUID;

ALTER TABLE messages
    ADD CONSTRAINT messages_guest_id_fkey
        FOREIGN KEY (guest_id)
        REFERENCES album_guests (id)
        ON DELETE RESTRICT;

CREATE INDEX messages_guest_id_idx
    ON messages (guest_id);
