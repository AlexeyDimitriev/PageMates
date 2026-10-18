-- +goose Up
CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    login text NOT NULL,
    password_hash text NOT NULL,
    display_name text NOT NULL,
    avatar_url text,
    bio text NOT NULL DEFAULT '',
    premium_until timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_login_unique UNIQUE (login),
    CONSTRAINT users_login_normalized CHECK (login = lower(btrim(login))),
    CONSTRAINT users_login_length CHECK (char_length(login) BETWEEN 3 AND 64),
    CONSTRAINT users_login_nonblank CHECK (login ~ '[^[:space:]]'),
    CONSTRAINT users_password_hash_nonempty CHECK (password_hash <> ''),
    CONSTRAINT users_display_name_length CHECK (char_length(display_name) BETWEEN 1 AND 100),
    CONSTRAINT users_display_name_nonblank CHECK (display_name ~ '[^[:space:]]'),
    CONSTRAINT users_bio_length CHECK (char_length(bio) <= 2000),
    CONSTRAINT users_avatar_url_valid CHECK (
        avatar_url IS NULL OR (avatar_url LIKE 'https://%' AND char_length(avatar_url) <= 2048)
    )
);

-- +goose Down
DROP TABLE users;
