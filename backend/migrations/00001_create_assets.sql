-- +goose Up
CREATE TABLE assets (
    id                 uuid             PRIMARY KEY,
    name               varchar(255)     NOT NULL,
    description        text,
    owner              varchar(255),
    asset_type         varchar(50)      NOT NULL,
    criticality        integer          NOT NULL DEFAULT 3 CHECK (criticality BETWEEN 1 AND 5),
    risk_score         double precision CHECK (risk_score BETWEEN 0 AND 10),
    is_internet_facing boolean          NOT NULL DEFAULT false,
    tags               text[]           NOT NULL DEFAULT '{}',
    open_ports         integer[]        NOT NULL DEFAULT '{}',
    metadata           jsonb            NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(metadata) = 'object'),
    vulnerabilities    jsonb            NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(vulnerabilities) = 'array'),
    last_seen_at       timestamptz,
    created_at         timestamptz      NOT NULL DEFAULT now(),
    updated_at         timestamptz      NOT NULL DEFAULT now()
);

CREATE INDEX idx_assets_created_at ON assets (created_at DESC, id);

-- +goose Down
DROP TABLE assets;
