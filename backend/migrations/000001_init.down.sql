-- =========================================
-- 000001_init.down.sql
-- Rollback initial database schema
-- =========================================

DROP TABLE IF EXISTS r2_deletion_jobs;
DROP TABLE IF EXISTS oauth_transactions;
DROP TABLE IF EXISTS registration_sessions;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS memories;
DROP TABLE IF EXISTS album_invitations;
DROP TABLE IF EXISTS album_viewers;
DROP TABLE IF EXISTS albums;
DROP TABLE IF EXISTS auth_identities;
DROP TABLE IF EXISTS viewers;
