CREATE TABLE medications (
    id                     BIGSERIAL PRIMARY KEY,
    name                   TEXT        NOT NULL,
    current_supply         NUMERIC     NOT NULL CHECK (current_supply >= 0),
    daily_dose             NUMERIC     NOT NULL CHECK (daily_dose > 0),
    reorder_threshold_days INTEGER     NOT NULL CHECK (reorder_threshold_days > 0),
    notes                  TEXT        NOT NULL DEFAULT '',
    last_updated           TIMESTAMPTZ NOT NULL DEFAULT now(),
    ordered_at             TIMESTAMPTZ
);
