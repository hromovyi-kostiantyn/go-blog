BEGIN;

DROP TRIGGER IF EXISTS update_likes_updated_at ON likes;

DROP TABLE IF EXISTS likes;

COMMIT;