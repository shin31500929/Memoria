DROP TABLE IF EXISTS bouquet_photos;

ALTER TABLE refresh_tokens DROP COLUMN IF EXISTS rotated_at;

ALTER TABLE album_invitations DROP CONSTRAINT IF EXISTS album_invitations_created_by_fkey;
ALTER TABLE album_invitations DROP COLUMN IF EXISTS created_by;

ALTER TABLE albums ADD COLUMN code VARCHAR(50);
UPDATE albums SET code = id::text WHERE code IS NULL;
ALTER TABLE albums ALTER COLUMN code SET NOT NULL;
ALTER TABLE albums ADD CONSTRAINT albums_code_key UNIQUE (code);

ALTER TABLE viewers ADD COLUMN system_role VARCHAR(20) NOT NULL DEFAULT 'viewer';
ALTER TABLE viewers ADD CONSTRAINT viewers_system_role_check CHECK (system_role IN ('host', 'viewer'));

DROP INDEX IF EXISTS album_viewers_album_host_uidx;
ALTER TABLE album_viewers DROP CONSTRAINT IF EXISTS album_viewers_role_check;
ALTER TABLE album_viewers DROP COLUMN IF EXISTS role;
