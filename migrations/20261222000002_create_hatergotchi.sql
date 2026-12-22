-- +goose Up
CREATE TABLE hatergotchi (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    status TEXT NOT NULL,
    date_reg TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    date_death TIMESTAMPTZ,
    next_need_at TIMESTAMPTZ NOT NULL,
    need_deadline_at TIMESTAMPTZ,
    need_warning_count INTEGER NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX one_active_pet_per_user
    ON hatergotchi(user_id)
    WHERE status <> 'DEAD';
CREATE INDEX hatergotchi_need_due_idx
    ON hatergotchi(next_need_at)
    WHERE status = 'ALIVE';
CREATE INDEX hatergotchi_deadline_due_idx
    ON hatergotchi(need_deadline_at)
    WHERE need_deadline_at IS NOT NULL;

-- +goose Down
DROP TABLE hatergotchi;
