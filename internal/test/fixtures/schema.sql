-- Minimal schema sufficient to exercise the discover-publish workflow.
-- Mirrors the columns the publish queries actually read; the real
-- pennsieve-api schema has many more columns and indexes that are not
-- relevant here.

CREATE SCHEMA IF NOT EXISTS "1";
SET search_path TO "1";

CREATE TABLE IF NOT EXISTS dataset_assets (
    id           UUID PRIMARY KEY,
    name         VARCHAR(255) NOT NULL,
    s3_bucket    VARCHAR(255) NOT NULL,
    s3_key       VARCHAR(255) NOT NULL,
    dataset_id   INTEGER NOT NULL,
    created_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS datasets (
    id            SERIAL PRIMARY KEY,
    name          VARCHAR(255) NOT NULL,
    state         VARCHAR(40) NOT NULL DEFAULT 'READY',
    description   VARCHAR(255),
    license       VARCHAR(255),
    tags          VARCHAR(255) ARRAY NOT NULL DEFAULT '{}',
    contributors  VARCHAR(255) ARRAY NOT NULL DEFAULT '{}',
    node_id       VARCHAR(255),
    banner_id     UUID REFERENCES dataset_assets(id),
    readme_id     UUID REFERENCES dataset_assets(id),
    changelog_id  UUID REFERENCES dataset_assets(id),
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS packages (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    type        VARCHAR(40) NOT NULL,
    state       VARCHAR(40) NOT NULL,
    dataset_id  INTEGER NOT NULL REFERENCES datasets(id) ON DELETE CASCADE,
    parent_id   INTEGER REFERENCES packages(id) ON DELETE CASCADE,
    node_id     VARCHAR(255),
    attributes  JSONB,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS files (
    id              SERIAL PRIMARY KEY,
    package_id      INTEGER NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
    name            VARCHAR(255),
    file_type       VARCHAR(255),
    s3_bucket       VARCHAR(255),
    s3_key          VARCHAR(255),
    object_type     VARCHAR(255) NOT NULL,
    processing_state VARCHAR(255),
    size            BIGINT,
    uuid            UUID NOT NULL DEFAULT gen_random_uuid(),
    uploaded_state  VARCHAR(40),
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS dataset_ignore_files (
    id          SERIAL PRIMARY KEY,
    dataset_id  INTEGER NOT NULL,
    file_name   TEXT NOT NULL
);
