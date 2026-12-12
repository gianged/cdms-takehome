BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE items (
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    item_id text NOT NULL,
    version bigint NOT NULL,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    quantity int NOT NULL,
    create_at timestamptz NOT NULL DEFAULT now(),
    update_at timestamptz NOT NULL DEFAULT now(),
    --
    CONSTRAINT pk_items PRIMARY KEY (id),
    CONSTRAINT uq_items_item_id UNIQUE (item_id),
    CONSTRAINT chk_items_item_version CHECK (version > 0),
    CONSTRAINT chk_items_item_quality CHECK (quantity >= 0)
);

COMMIT;
