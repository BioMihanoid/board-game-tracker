-- +goose Up
CREATE TABLE games (
    id text PRIMARY KEY DEFAULT gen_random_uuid()::text CHECK (btrim(id) <> ''),
    name text NOT NULL CHECK (btrim(name) <> ''),
    original_name text NOT NULL DEFAULT '',
    publisher text NOT NULL DEFAULT '',
    genres text[] NOT NULL DEFAULT '{}',
    type text NOT NULL DEFAULT 'Основная игра'
        CHECK (type IN ('Основная игра', 'Дополнение', 'Промо')),
    -- Only main games expose a key that expansions and promos may reference.
    main_game_id text GENERATED ALWAYS AS (
        CASE WHEN type = 'Основная игра' THEN id END
    ) STORED UNIQUE,
    base_game_id text REFERENCES games(main_game_id) ON DELETE RESTRICT,
    release_year integer NOT NULL DEFAULT 0,
    min_players integer NOT NULL DEFAULT 0 CHECK (min_players >= 0),
    max_players integer NOT NULL DEFAULT 0 CHECK (max_players >= 0),
    best_players integer[] NOT NULL DEFAULT '{}',
    min_playtime_minutes integer NOT NULL DEFAULT 0 CHECK (min_playtime_minutes >= 0),
    max_playtime_minutes integer NOT NULL DEFAULT 0 CHECK (max_playtime_minutes >= 0),
    cost numeric NOT NULL DEFAULT 0 CHECK (cost >= 0 AND cost < 'Infinity'::numeric),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT games_base_required CHECK ((type = 'Основная игра') = (base_game_id IS NULL)),
    CONSTRAINT games_player_range CHECK (max_players = 0 OR min_players <= max_players),
    CONSTRAINT games_duration_range CHECK (
        max_playtime_minutes = 0 OR min_playtime_minutes <= max_playtime_minutes
    )
);

CREATE INDEX games_type_name_idx ON games (type, lower(name), id);
CREATE INDEX games_base_idx ON games (base_game_id) WHERE base_game_id IS NOT NULL;
CREATE INDEX games_genres_idx ON games USING gin (genres);

-- +goose Down
DROP TABLE games;
