ALTER TABLE api_tokens ADD COLUMN agent INTEGER NOT NULL DEFAULT 0 CHECK (agent IN (0, 1));

UPDATE api_tokens SET agent = 1 WHERE name LIKE '% tab, FormLedger dock';
