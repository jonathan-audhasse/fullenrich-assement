-- Gamma finds the gamertag of a person.
ALTER TABLE enrichment ADD COLUMN gamertag text NOT NULL DEFAULT '';

INSERT INTO provider_credit (provider, credits) VALUES ('gamma', 10);
