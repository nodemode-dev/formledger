CREATE TABLE fiscal_years (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL UNIQUE,
	start_date TEXT NOT NULL CHECK (start_date GLOB '[0-9][0-9][0-9][0-9]-[0-1][0-9]-[0-3][0-9]'),
	end_date TEXT NOT NULL CHECK (end_date GLOB '[0-9][0-9][0-9][0-9]-[0-1][0-9]-[0-3][0-9]'),
	created_at INTEGER NOT NULL,
	CHECK (end_date > start_date)
) STRICT;

CREATE TABLE periods (
	id TEXT PRIMARY KEY,
	fiscal_year_id TEXT NOT NULL REFERENCES fiscal_years (id),
	name TEXT NOT NULL,
	start_date TEXT NOT NULL CHECK (start_date GLOB '[0-9][0-9][0-9][0-9]-[0-1][0-9]-[0-3][0-9]'),
	end_date TEXT NOT NULL CHECK (end_date GLOB '[0-9][0-9][0-9][0-9]-[0-1][0-9]-[0-3][0-9]'),
	status TEXT NOT NULL CHECK (status IN ('open', 'locked')),
	locked_by TEXT,
	locked_at INTEGER,
	CHECK (end_date >= start_date),
	CHECK ((status = 'open' AND locked_by IS NULL AND locked_at IS NULL) OR (status = 'locked' AND locked_by IS NOT NULL AND locked_at IS NOT NULL))
) STRICT;

CREATE INDEX periods_year ON periods (fiscal_year_id, start_date);
CREATE INDEX periods_dates ON periods (start_date, end_date);

CREATE TRIGGER fiscal_years_no_overlap
BEFORE INSERT ON fiscal_years
WHEN EXISTS (SELECT 1 FROM fiscal_years WHERE start_date <= NEW.end_date AND end_date >= NEW.start_date)
BEGIN
	SELECT RAISE(ABORT, 'fiscal year overlaps another year');
END;

CREATE TRIGGER fiscal_years_no_date_change
BEFORE UPDATE OF start_date, end_date ON fiscal_years
BEGIN
	SELECT RAISE(ABORT, 'fiscal year dates do not change');
END;

CREATE TRIGGER periods_inside_year
BEFORE INSERT ON periods
WHEN NOT EXISTS (SELECT 1 FROM fiscal_years WHERE id = NEW.fiscal_year_id AND start_date <= NEW.start_date AND end_date >= NEW.end_date)
BEGIN
	SELECT RAISE(ABORT, 'period lies outside its fiscal year');
END;

CREATE TRIGGER periods_no_overlap
BEFORE INSERT ON periods
WHEN EXISTS (SELECT 1 FROM periods WHERE fiscal_year_id = NEW.fiscal_year_id AND start_date <= NEW.end_date AND end_date >= NEW.start_date)
BEGIN
	SELECT RAISE(ABORT, 'period overlaps another period of its year');
END;

CREATE TRIGGER periods_no_date_change
BEFORE UPDATE OF fiscal_year_id, start_date, end_date ON periods
BEGIN
	SELECT RAISE(ABORT, 'period dates do not change');
END;
