ALTER TABLE links ADD COLUMN position INTEGER;
ALTER TABLE folders ADD COLUMN position INTEGER;

-- Backfill positions preserving the current rendering (created_at DESC per
-- scope): folders as one global sequence, links inside each container
-- (folder_id scope, NULL = loose links).
UPDATE folders
SET position = CAST((
    SELECT rn
    FROM (
        SELECT id AS rated_id,
               ROW_NUMBER() OVER (
                   PARTITION BY user_id
                   ORDER BY created_at DESC, id DESC
               ) - 1 AS rn
        FROM folders
    ) rated
    WHERE rated.rated_id = folders.id
) AS INTEGER);

UPDATE links
SET position = CAST((
    SELECT rn
    FROM (
        SELECT id AS rated_id,
               ROW_NUMBER() OVER (
                   PARTITION BY user_id, folder_id
                   ORDER BY created_at DESC, id DESC
               ) - 1 AS rn
        FROM links
    ) rated
    WHERE rated.rated_id = links.id
) AS INTEGER);
