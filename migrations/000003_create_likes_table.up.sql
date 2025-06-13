BEGIN;

CREATE TABLE likes (
                       id SERIAL PRIMARY KEY,
                       user_id INTEGER NOT NULL,
                       post_id INTEGER NOT NULL,
                       created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                       updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
                       deleted_at TIMESTAMP WITH TIME ZONE,

                       CONSTRAINT fk_likes_user_id
                           FOREIGN KEY (user_id)
                               REFERENCES users(id)
                               ON DELETE CASCADE,

                       CONSTRAINT fk_likes_post_id
                           FOREIGN KEY (post_id)
                               REFERENCES posts(id)
                               ON DELETE CASCADE,

                       CONSTRAINT unique_user_post_like
                           UNIQUE (user_id, post_id)
);

CREATE INDEX idx_likes_user_id ON likes(user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_likes_post_id ON likes(post_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_likes_deleted_at ON likes(deleted_at);

CREATE TRIGGER update_likes_updated_at
    BEFORE UPDATE ON likes
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMIT;