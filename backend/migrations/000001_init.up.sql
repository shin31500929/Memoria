-- =========================================
-- 000001_init.up.sql
-- Memoria initial database schema
-- =========================================

-- 1. Viewers
CREATE TABLE viewers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(30) NOT NULL,
    system_role VARCHAR(20) NOT NULL DEFAULT 'viewer',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT viewers_system_role_check
        CHECK (system_role IN ('host', 'viewer')),

    CONSTRAINT viewers_username_format_check
        CHECK (
            username !~ '^[[:space:]]*$'
            AND username !~ '(^[[:space:]]|[[:space:]]$)'
        )
);

CREATE UNIQUE INDEX viewers_username_lower_uidx
    ON viewers (LOWER(username));


-- 2. Auth identities
CREATE TABLE auth_identities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    viewer_id UUID NOT NULL,
    provider VARCHAR(20) NOT NULL,
    provider_user_id VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT auth_identities_viewer_id_fkey
        FOREIGN KEY (viewer_id)
        REFERENCES viewers (id)
        ON DELETE CASCADE,

    CONSTRAINT auth_identities_provider_check
        CHECK (provider = 'google'),

    CONSTRAINT auth_identities_provider_user_id_key
        UNIQUE (provider, provider_user_id),

    CONSTRAINT auth_identities_viewer_provider_key
        UNIQUE (viewer_id, provider)
);


-- 3. Albums
CREATE TABLE albums (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(50) NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT albums_code_key UNIQUE (code)
);


-- 4. Album viewers
CREATE TABLE album_viewers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    album_id UUID NOT NULL,
    viewer_id UUID NOT NULL,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT album_viewers_album_id_fkey
        FOREIGN KEY (album_id)
        REFERENCES albums (id)
        ON DELETE CASCADE,

    CONSTRAINT album_viewers_viewer_id_fkey
        FOREIGN KEY (viewer_id)
        REFERENCES viewers (id)
        ON DELETE CASCADE,

    CONSTRAINT album_viewers_album_viewer_key
        UNIQUE (album_id, viewer_id)
);

CREATE INDEX album_viewers_viewer_album_idx
    ON album_viewers (viewer_id, album_id);


-- 5. Album invitations
CREATE TABLE album_invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    album_id UUID NOT NULL,
    code_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT album_invitations_album_id_fkey
        FOREIGN KEY (album_id)
        REFERENCES albums (id)
        ON DELETE CASCADE,

    CONSTRAINT album_invitations_code_hash_key
        UNIQUE (code_hash)
);

CREATE INDEX album_invitations_album_id_idx
    ON album_invitations (album_id);


-- 6. Memories
CREATE TABLE memories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    album_id UUID NOT NULL,
    sort_order INTEGER NOT NULL,
    title VARCHAR(255) NOT NULL,
    date DATE NOT NULL,
    description TEXT NOT NULL,
    photo_key TEXT NOT NULL,
    photo_caption TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT memories_album_id_fkey
        FOREIGN KEY (album_id)
        REFERENCES albums (id)
        ON DELETE CASCADE,

    CONSTRAINT memories_sort_order_check
        CHECK (sort_order >= 0),

    CONSTRAINT memories_album_sort_order_key
        UNIQUE (album_id, sort_order)
        DEFERRABLE INITIALLY IMMEDIATE
);


-- 7. Messages
CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    album_id UUID NOT NULL,
    sort_order INTEGER NOT NULL,
    sender_name VARCHAR(255) NOT NULL,
    recipient_name VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    signature VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT messages_album_id_fkey
        FOREIGN KEY (album_id)
        REFERENCES albums (id)
        ON DELETE CASCADE,

    CONSTRAINT messages_sort_order_check
        CHECK (sort_order >= 0),

    CONSTRAINT messages_album_sort_order_key
        UNIQUE (album_id, sort_order)
        DEFERRABLE INITIALLY IMMEDIATE
);


-- 8. Refresh tokens
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    viewer_id UUID NOT NULL,
    token_hash VARCHAR(255) NOT NULL,
    family_id UUID NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT refresh_tokens_viewer_id_fkey
        FOREIGN KEY (viewer_id)
        REFERENCES viewers (id)
        ON DELETE CASCADE,

    CONSTRAINT refresh_tokens_token_hash_key
        UNIQUE (token_hash)
);

CREATE INDEX refresh_tokens_family_id_idx
    ON refresh_tokens (family_id);

CREATE INDEX refresh_tokens_viewer_id_idx
    ON refresh_tokens (viewer_id);


-- 9. Registration sessions
CREATE TABLE registration_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash VARCHAR(255) NOT NULL,
    provider VARCHAR(20) NOT NULL,
    provider_user_id VARCHAR(255) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT registration_sessions_token_hash_key
        UNIQUE (token_hash),

    CONSTRAINT registration_sessions_provider_check
        CHECK (provider = 'google')
);


-- 10. OAuth transactions
CREATE TABLE oauth_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider VARCHAR(20) NOT NULL,
    state_hash VARCHAR(255) NOT NULL,
    nonce_hash VARCHAR(255) NOT NULL,
    code_verifier_encrypted TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT oauth_transactions_state_hash_key
        UNIQUE (state_hash),

    CONSTRAINT oauth_transactions_provider_check
        CHECK (provider = 'google')
);


-- 11. R2 deletion jobs
CREATE TABLE r2_deletion_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    object_key TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    attempt_count INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    locked_at TIMESTAMPTZ,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMPTZ,

    CONSTRAINT r2_deletion_jobs_object_key_key
        UNIQUE (object_key),

    CONSTRAINT r2_deletion_jobs_status_check
        CHECK (status IN ('pending', 'processing', 'completed', 'failed')),

    CONSTRAINT r2_deletion_jobs_attempt_count_check
        CHECK (attempt_count >= 0)
);

CREATE INDEX r2_deletion_jobs_status_next_attempt_idx
    ON r2_deletion_jobs (status, next_attempt_at);
