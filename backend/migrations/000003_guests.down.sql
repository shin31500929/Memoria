ALTER TABLE messages DROP CONSTRAINT IF EXISTS messages_guest_id_fkey;
ALTER TABLE messages DROP COLUMN IF EXISTS guest_id;

ALTER TABLE album_invitations DROP CONSTRAINT IF EXISTS album_invitations_guest_id_fkey;
ALTER TABLE album_invitations DROP COLUMN IF EXISTS guest_id;

DELETE FROM album_viewers WHERE role = 'guest';
ALTER TABLE album_viewers DROP CONSTRAINT IF EXISTS album_viewers_role_check;
ALTER TABLE album_viewers
    ADD CONSTRAINT album_viewers_role_check
        CHECK (role IN ('host', 'viewer'));

DROP TABLE IF EXISTS album_guests;
