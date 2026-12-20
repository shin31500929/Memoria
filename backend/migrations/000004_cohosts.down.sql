ALTER TABLE album_viewers DROP COLUMN IF EXISTS display_name;
ALTER TABLE album_invitations DROP COLUMN IF EXISTS name;
ALTER TABLE album_invitations DROP CONSTRAINT IF EXISTS album_invitations_used_by_fkey;
ALTER TABLE album_invitations DROP COLUMN IF EXISTS used_at;
ALTER TABLE album_invitations DROP COLUMN IF EXISTS used_by;
ALTER TABLE album_invitations DROP CONSTRAINT IF EXISTS album_invitations_role_check;
ALTER TABLE album_invitations DROP COLUMN IF EXISTS role;

-- 最初に参加したホスト以外はビュワーに戻す。
UPDATE album_viewers av SET role = 'viewer'
WHERE av.role = 'host'
  AND av.id <> (SELECT h.id FROM album_viewers h
                WHERE h.album_id = av.album_id AND h.role = 'host'
                ORDER BY h.joined_at, h.id LIMIT 1);

CREATE UNIQUE INDEX album_viewers_album_host_uidx
    ON album_viewers (album_id)
    WHERE role = 'host';
