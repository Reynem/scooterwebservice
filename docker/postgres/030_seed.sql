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
