-- Remove cursor/frontend default instructions from existing D1 databases.
-- Legacy history rows of type 'cursor'/'frontend' are left intact; the history
-- CHECK constraint stays a superset so old rows remain readable.
DELETE FROM instructions WHERE key LIKE 'cursor-%' OR key LIKE 'frontend-%';
