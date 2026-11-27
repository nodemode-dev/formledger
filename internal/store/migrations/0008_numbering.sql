CREATE TABLE number_series (
	id TEXT PRIMARY KEY,
	prefix TEXT NOT NULL CHECK (prefix GLOB '[A-Z]*'),
	fiscal_year_id TEXT NOT NULL REFERENCES fiscal_years (id),
	label TEXT NOT NULL,
	last_value INTEGER NOT NULL DEFAULT 0 CHECK (last_value >= 0),
	updated_at INTEGER NOT NULL,
	UNIQUE (prefix, fiscal_year_id),
	UNIQUE (prefix, label)
) STRICT;

CREATE TRIGGER number_series_step BEFORE UPDATE ON number_series
WHEN NEW.last_value <> OLD.last_value + 1 OR NEW.prefix <> OLD.prefix OR NEW.fiscal_year_id <> OLD.fiscal_year_id OR NEW.label <> OLD.label OR NEW.id <> OLD.id
BEGIN
	SELECT RAISE(ABORT, 'number_series only moves forward by one: numbers are never skipped or reused');
END;

CREATE TRIGGER number_series_no_delete BEFORE DELETE ON number_series
BEGIN
	SELECT RAISE(ABORT, 'number_series rows cannot be deleted: numbers are never reused');
END;
