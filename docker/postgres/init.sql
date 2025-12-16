-- =========================
-- Extensions
-- =========================
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- =========================
-- scooters
-- =========================
CREATE TABLE IF NOT EXISTS scooters (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    current_charge INTEGER NOT NULL CHECK (current_charge >= 0 AND current_charge <= 100),
    latitude DECIMAL(10, 8) NOT NULL,
    longitude DECIMAL(10, 8) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'available'
        CHECK (status IN ('available', 'rented', 'broken', 'unknown')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_scooters_status
    ON scooters(status);

-- =========================
-- users
-- =========================
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nickname TEXT NOT NULL,
    login TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    balance DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_login
    ON users(login);

CREATE INDEX IF NOT EXISTS idx_users_created_at
    ON users(created_at);

-- =========================
-- trips
-- =========================
CREATE TABLE IF NOT EXISTS trips (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL,
    scooter_id UUID NOT NULL,

    status VARCHAR(20) NOT NULL
        CHECK (status IN ('reserved', 'active', 'finished', 'canceled')),

    reserved_at TIMESTAMP NOT NULL,
    started_at TIMESTAMP NULL,
    ended_at TIMESTAMP NULL,
    expires_at TIMESTAMP NOT NULL,

    start_latitude  DECIMAL(10, 8) NOT NULL,
    start_longitude DECIMAL(10, 8) NOT NULL,
    end_latitude    DECIMAL(10, 8) NULL,
    end_longitude   DECIMAL(10, 8) NULL,

    total_distance DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_cost     DECIMAL(10, 2) NOT NULL DEFAULT 0.00,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_trips_user
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE RESTRICT,

    CONSTRAINT fk_trips_scooter
        FOREIGN KEY (scooter_id) REFERENCES scooters(id)
        ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_trips_user_id
    ON trips(user_id);

CREATE INDEX IF NOT EXISTS idx_trips_scooter_id
    ON trips(scooter_id);

CREATE INDEX IF NOT EXISTS idx_trips_status
    ON trips(status);

CREATE INDEX IF NOT EXISTS idx_trips_expires_at
    ON trips(expires_at);

-- =========================
-- ratings
-- =========================
CREATE TABLE IF NOT EXISTS ratings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    scooter_id UUID NOT NULL,
    user_id UUID NOT NULL,

    clean   INTEGER NOT NULL CHECK (clean BETWEEN 1 AND 5),
    control INTEGER NOT NULL CHECK (control BETWEEN 1 AND 5),
    speed   INTEGER NOT NULL CHECK (speed BETWEEN 1 AND 5),
    brakes  INTEGER NOT NULL CHECK (brakes BETWEEN 1 AND 5),

    trip_id UUID NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    valid_until TIMESTAMP NOT NULL,

    CONSTRAINT fk_ratings_scooter
        FOREIGN KEY (scooter_id) REFERENCES scooters(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_ratings_user
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_ratings_trip
        FOREIGN KEY (trip_id) REFERENCES trips(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_ratings_scooter_id
    ON ratings(scooter_id);

CREATE INDEX IF NOT EXISTS idx_ratings_trip_id
    ON ratings(trip_id);

CREATE INDEX IF NOT EXISTS idx_ratings_valid_until
    ON ratings(valid_until);


-- =========================
-- Test users
-- =========================
INSERT INTO users (id, nickname, login, password_hash, balance)
VALUES
    ('11111111-1111-1111-1111-111111111111', 'Alex', 'alex', 'hash_alex', 500.00),
    ('22222222-2222-2222-2222-222222222222', 'Maria', 'maria', 'hash_maria', 300.00)
ON CONFLICT DO NOTHING;

-- =========================
-- Test scooters
-- =========================
INSERT INTO scooters (id, name, current_charge, latitude, longitude, status)
VALUES
    (
        'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa',
        'Ninebot Max',
        85,
        55.751244,
        37.618423,
        'available'
    ),
    (
        'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb',
        'Xiaomi Pro 2',
        60,
        55.752000,
        37.620000,
        'available'
    ),
    (
        'cccccccc-cccc-cccc-cccc-cccccccccccc',
        'Yandex Go',
        20,
        55.760000,
        37.610000,
        'broken'
    )
ON CONFLICT DO NOTHING;

-- =========================
-- Test trips
-- =========================
INSERT INTO trips (
    id,
    user_id,
    scooter_id,
    status,
    reserved_at,
    started_at,
    ended_at,
    expires_at,
    start_latitude,
    start_longitude,
    end_latitude,
    end_longitude,
    total_distance,
    total_cost
)
VALUES
    (
        'dddddddd-dddd-dddd-dddd-dddddddddddd',
        '11111111-1111-1111-1111-111111111111',
        'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa',
        'finished',
        NOW() - INTERVAL '40 minutes',
        NOW() - INTERVAL '35 minutes',
        NOW() - INTERVAL '10 minutes',
        NOW() - INTERVAL '30 minutes',
        55.751244,
        37.618423,
        55.755000,
        37.625000,
        2.4,
        180.50
    ),
    (
        'eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee',
        '22222222-2222-2222-2222-222222222222',
        'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb',
        'reserved',
        NOW() - INTERVAL '5 minutes',
        NULL,
        NULL,
        NOW() + INTERVAL '10 minutes',
        55.752000,
        37.620000,
        NULL,
        NULL,
        0,
        0
    )
ON CONFLICT DO NOTHING;

-- =========================
-- Test ratings
-- =========================
INSERT INTO ratings (
    id,
    scooter_id,
    user_id,
    clean,
    control,
    speed,
    brakes,
    trip_id,
    created_at,
    valid_until
)
VALUES
    (
        'ffffffff-ffff-ffff-ffff-ffffffffffff',
        'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa',
        '11111111-1111-1111-1111-111111111111',
        5,
        4,
        5,
        4,
        'dddddddd-dddd-dddd-dddd-dddddddddddd',
        NOW() - INTERVAL '9 minutes',
        NOW() + INTERVAL '30 days'
    )
ON CONFLICT DO NOTHING;
