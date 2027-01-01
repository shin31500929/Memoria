-- コラージュのページは以前の構成では表せないため、写真の削除ジョブを登録してから削除する。
INSERT INTO r2_deletion_jobs (object_key)
SELECT photo_key FROM memory_photos
ON CONFLICT (object_key) DO NOTHING;

DELETE FROM memories WHERE kind = 'collage';
DROP TABLE IF EXISTS memory_photos;

ALTER TABLE memories DROP CONSTRAINT IF EXISTS memories_kind_check;
ALTER TABLE memories ALTER COLUMN photo_key SET NOT NULL;
ALTER TABLE memories DROP COLUMN IF EXISTS layout;
ALTER TABLE memories DROP COLUMN IF EXISTS kind;
