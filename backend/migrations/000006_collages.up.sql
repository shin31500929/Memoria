-- =========================================
-- 000006_collages.up.sql
-- 複数の写真を1ページに並べる「コラージュ」のページを追加する。
-- 思い出のページと同じ並び順で管理するため、memoriesの種類（kind）として持つ。
-- =========================================

-- 1. ページの種類（photo: 写真1枚 / collage: コラージュ）と、コラージュの並べ方。
ALTER TABLE memories
    ADD COLUMN kind VARCHAR(20) NOT NULL DEFAULT 'photo',
    ADD COLUMN layout VARCHAR(20);

-- コラージュの写真はmemory_photosに保存するため、memories.photo_keyは使わない。
ALTER TABLE memories ALTER COLUMN photo_key DROP NOT NULL;

ALTER TABLE memories
    ADD CONSTRAINT memories_kind_check
        CHECK (
            (kind = 'photo' AND photo_key IS NOT NULL AND layout IS NULL)
            OR (kind = 'collage' AND photo_key IS NULL AND layout IS NOT NULL
                AND layout IN ('grid', 'feature', 'scatter'))
        );

-- 2. コラージュの写真。
CREATE TABLE memory_photos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    memory_id UUID NOT NULL,
    sort_order INTEGER NOT NULL,
    photo_key TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT memory_photos_memory_id_fkey
        FOREIGN KEY (memory_id)
        REFERENCES memories (id)
        ON DELETE CASCADE,

    CONSTRAINT memory_photos_sort_order_check
        CHECK (sort_order >= 0),

    CONSTRAINT memory_photos_photo_key_key
        UNIQUE (photo_key),

    CONSTRAINT memory_photos_memory_sort_order_key
        UNIQUE (memory_id, sort_order)
        DEFERRABLE INITIALLY IMMEDIATE
);
