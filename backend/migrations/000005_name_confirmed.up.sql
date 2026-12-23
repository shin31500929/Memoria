-- =========================================
-- 000005_name_confirmed.up.sql
-- 参加後、はじめて閲覧するときにプロジェクト内の名前を設定してもらう。
-- =========================================

-- 本人が名前を設定したか。招待コードで参加した直後はfalse（display_nameは仮の名前）。
-- 参加済みの人とプロジェクトの作成者には確認しないため、既定値はtrue。
ALTER TABLE album_viewers
    ADD COLUMN name_confirmed BOOLEAN NOT NULL DEFAULT TRUE;
