-- =========================
-- Scooters
-- =========================
CREATE TABLE IF NOT EXISTS scooters (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    current_charge INTEGER NOT NULL CHECK (current_charge BETWEEN 0 AND 100),
    latitude DECIMAL(10,8) NOT NULL,
    longitude DECIMAL(10,8) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'available'
        CHECK (status IN ('available', 'rented', 'broken', 'unknown')),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- =========================
-- Users
-- =========================
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nickname TEXT NOT NULL,
    login TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    balance DECIMAL(10,2) DEFAULT 0.00,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- =========================
-- Trips
-- =========================
CREATE TABLE IF NOT EXISTS trips (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    scooter_id UUID NOT NULL REFERENCES scooters(id),
    status VARCHAR(20) NOT NULL
        CHECK (status IN ('reserved', 'active', 'finished', 'canceled')),
    reserved_at TIMESTAMP NOT NULL,
    started_at TIMESTAMP NULL,
    ended_at TIMESTAMP NULL,
    expires_at TIMESTAMP NOT NULL,
    start_latitude DOUBLE PRECISION NOT NULL,
    start_longitude DOUBLE PRECISION NOT NULL,
    end_latitude DOUBLE PRECISION NULL,
    end_longitude DOUBLE PRECISION NULL,
    total_distance DOUBLE PRECISION DEFAULT 0,
    total_cost DOUBLE PRECISION DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- =========================
-- Ratings
-- =========================
CREATE TABLE IF NOT EXISTS ratings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    scooter_id UUID NOT NULL REFERENCES scooters(id),
    user_id UUID NOT NULL REFERENCES users(id),
    clean INTEGER NOT NULL CHECK (clean BETWEEN 1 AND 5),
    control INTEGER NOT NULL CHECK (control BETWEEN 1 AND 5),
    speed INTEGER NOT NULL CHECK (speed BETWEEN 1 AND 5),
    brakes INTEGER NOT NULL CHECK (brakes BETWEEN 1 AND 5),
    trip_id UUID NOT NULL REFERENCES trips(id),
    created_at TIMESTAMP DEFAULT NOW(),
    valid_until TIMESTAMP NOT NULL
);
