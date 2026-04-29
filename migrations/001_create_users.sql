-- 创建 users 表
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS users (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username   VARCHAR(32)  NOT NULL UNIQUE,
    password   VARCHAR(64)  NOT NULL,
    nickname   VARCHAR(64)  NOT NULL DEFAULT '',
    avatar_url TEXT         NOT NULL DEFAULT '',
    role       VARCHAR(16)  NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_username ON users(username);
