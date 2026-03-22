ALTER TABLE medications
    ADD COLUMN package_size NUMERIC NOT NULL DEFAULT 1 CHECK (package_size > 0);
