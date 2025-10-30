-- +goose Up
-- +goose StatementBegin

-- Create clickhouse databases table
CREATE TABLE clickhouse_databases (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    database_id UUID,
    restore_id  UUID,
    version     TEXT NOT NULL,
    host        TEXT NOT NULL,
    port        INT NOT NULL,
    username    TEXT NOT NULL,
    password    TEXT NOT NULL,
    database    TEXT,
    is_secure   BOOLEAN NOT NULL DEFAULT FALSE
);

ALTER TABLE clickhouse_databases
    ADD CONSTRAINT uk_clickhouse_databases_database_id
    UNIQUE (database_id);

CREATE INDEX idx_clickhouse_databases_database_id ON clickhouse_databases (database_id);
CREATE INDEX idx_clickhouse_databases_restore_id ON clickhouse_databases (restore_id);

ALTER TABLE clickhouse_databases
    ADD CONSTRAINT fk_clickhouse_databases_restore_id
    FOREIGN KEY (restore_id)
    REFERENCES restores (id)
    ON DELETE CASCADE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS clickhouse_databases;

-- +goose StatementEnd
