-- +goose Up
-- +goose StatementBegin

CREATE TABLE cities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL
);

CREATE TABLE cinemas (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    city_id UUID REFERENCES cities(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    address VARCHAR(255)
);

CREATE TABLE studios (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cinema_id UUID REFERENCES cinemas(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    capacity INT NOT NULL
);

CREATE TABLE seats (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    studio_id UUID REFERENCES studios(id) ON DELETE CASCADE,
    seat_row VARCHAR(10),
    seat_number INT,
    seat_type VARCHAR(50) DEFAULT 'regular',
    is_active BOOLEAN DEFAULT TRUE
);

CREATE TABLE movies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    duration_minutes INT,
    genre VARCHAR(100),
    rating VARCHAR(50)
);

CREATE TABLE showtimes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    movie_id UUID REFERENCES movies(id) ON DELETE CASCADE,
    studio_id UUID REFERENCES studios(id) ON DELETE CASCADE,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    base_price NUMERIC(10, 2) NOT NULL,
    status VARCHAR(50) DEFAULT 'active'
);

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255),
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(50),
    password_hash VARCHAR(255) NOT NULL
);

CREATE TABLE seat_showtimes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    showtime_id UUID REFERENCES showtimes(id) ON DELETE CASCADE,
    seat_id UUID REFERENCES seats(id) ON DELETE CASCADE,
    status VARCHAR(50) DEFAULT 'available',
    locked_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    locked_at TIMESTAMP,
    version INT DEFAULT 1
);

CREATE TABLE bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    showtime_id UUID REFERENCES showtimes(id) ON DELETE CASCADE,
    booking_code VARCHAR(100) UNIQUE NOT NULL,
    total_price NUMERIC(10, 2) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE booking_seats (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id UUID REFERENCES bookings(id) ON DELETE CASCADE,
    seat_showtime_id UUID REFERENCES seat_showtimes(id) ON DELETE CASCADE,
    price NUMERIC(10, 2) NOT NULL
);

CREATE TABLE payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id UUID REFERENCES bookings(id) ON DELETE CASCADE,
    payment_method VARCHAR(100),
    amount NUMERIC(10, 2) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    transaction_id VARCHAR(255),
    paid_at TIMESTAMP
);

CREATE TABLE refunds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id UUID REFERENCES bookings(id) ON DELETE CASCADE,
    reason TEXT,
    initiated_by VARCHAR(50),
    amount NUMERIC(10, 2) NOT NULL,
    status VARCHAR(50) DEFAULT 'refund_pending',
    processed_at TIMESTAMP
);

CREATE TABLE ticket_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    seat_showtime_id UUID REFERENCES seat_showtimes(id) ON DELETE CASCADE,
    booking_id UUID REFERENCES bookings(id) ON DELETE SET NULL,
    old_status VARCHAR(50),
    new_status VARCHAR(50),
    changed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    changed_by VARCHAR(255)
);

CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    type VARCHAR(100),
    message TEXT,
    sent_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 1. Data User Admin (password: secret123)
INSERT INTO users (name, email, password_hash) 
VALUES ('Super Admin', 'admin@bioskop.com', '$2b$12$u7mBvbIyw3cLTvftTqFpNuSKRXgaRttmmcxUMJSbqPNpWLffvr30K');

-- 2. Data Master (Kota, Bioskop, Studio, dan Film) menggunakan UUID Statis
INSERT INTO cities (id, name) VALUES ('11111111-1111-1111-1111-111111111111', 'Jakarta');
INSERT INTO cinemas (id, city_id, name, address) VALUES ('22222222-2222-2222-2222-222222222222', '11111111-1111-1111-1111-111111111111', 'CGV Grand Indonesia', 'Jl. MH Thamrin');
INSERT INTO studios (id, cinema_id, name, capacity) VALUES ('33333333-3333-3333-3333-333333333333', '22222222-2222-2222-2222-222222222222', 'Studio 1', 100);
INSERT INTO movies (id, title, duration_minutes, genre, rating) VALUES ('44444444-4444-4444-4444-444444444444', 'Spiderman: No Way Home', 148, 'Action', 'PG-13');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS notifications CASCADE;
DROP TABLE IF EXISTS ticket_history CASCADE;
DROP TABLE IF EXISTS refunds CASCADE;
DROP TABLE IF EXISTS payments CASCADE;
DROP TABLE IF EXISTS booking_seats CASCADE;
DROP TABLE IF EXISTS bookings CASCADE;
DROP TABLE IF EXISTS seat_showtimes CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS showtimes CASCADE;
DROP TABLE IF EXISTS movies CASCADE;
DROP TABLE IF EXISTS seats CASCADE;
DROP TABLE IF EXISTS studios CASCADE;
DROP TABLE IF EXISTS cinemas CASCADE;
DROP TABLE IF EXISTS cities CASCADE;
-- +goose StatementEnd