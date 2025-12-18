CREATE TYPE user_role AS ENUM ('ADMIN', 'USER');

CREATE TYPE transaction_status AS ENUM (
  'PENDING',
  'SUCCESS',
  'REFUNDED',
  'CANCELLED'
);

CREATE TYPE seat_status AS ENUM (
  'AVAILABLE',
  'BOOKED'
);

CREATE TYPE schedule_status AS ENUM ('ACTIVE', 'CANCELLED');

CREATE TYPE ticketz_status AS ENUM ('PENDING', 'CONFIRMED', 'USED', 'REFUNDED');

-- USERS
CREATE TABLE users (
  id UUID PRIMARY KEY,
  email TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role user_role NOT NULL DEFAULT 'USER',
  created_at TIMESTAMP NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users(email);

-- MOVIES
CREATE TABLE movies (
  id UUID PRIMARY KEY,
  title TEXT NOT NULL,
  duration_minutes INT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- CINEMAS
CREATE TABLE cinemas (
  id UUID PRIMARY KEY,
  name TEXT NOT NULL,
  city TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_cinemas_city ON cinemas(city);

-- STUDIOS
CREATE TABLE studios (
  id UUID PRIMARY KEY,
  cinema_id UUID NOT NULL REFERENCES cinemas(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_studios_cinema_id ON studios(cinema_id);

-- SEATS
CREATE TABLE seats (
  id UUID PRIMARY KEY,
  studio_id UUID NOT NULL REFERENCES studios(id) ON DELETE CASCADE,
  seat_code TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT NOW(),
  UNIQUE (studio_id, seat_code)
);

CREATE INDEX idx_seats_studio_id ON seats(studio_id);

-- SCHEDULES
CREATE TABLE schedules (
  id UUID PRIMARY KEY,
  movie_id UUID NOT NULL REFERENCES movies(id),
  studio_id UUID NOT NULL REFERENCES studios(id),
  start_time TIMESTAMP NOT NULL,
  price NUMERIC(12,2) NOT NULL,
  status schedule_status NOT NULL DEFAULT 'ACTIVE',
  created_at TIMESTAMP NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
  UNIQUE (studio_id, start_time)
);

CREATE INDEX idx_schedules_movie_id ON schedules(movie_id);
CREATE INDEX idx_schedules_start_time ON schedules(start_time);

CREATE TABLE schedule_seats (
  id UUID PRIMARY KEY,
  schedule_id UUID NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
  seat_id UUID NOT NULL REFERENCES seats(id),
  status seat_status NOT NULL DEFAULT 'AVAILABLE',
  created_at TIMESTAMP NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
  UNIQUE (schedule_id, seat_id)
);

CREATE INDEX idx_schedule_seats_schedule_id ON schedule_seats(schedule_id);
CREATE INDEX idx_schedule_seats_status ON schedule_seats(status);

-- TRANSACTIONS
CREATE TABLE transactions (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(id),
  schedule_id UUID NOT NULL REFERENCES schedules(id),
  status transaction_status NOT NULL,
  total_price NUMERIC(12,2) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_transactions_user_id ON transactions(user_id);
CREATE INDEX idx_transactions_schedule_id ON transactions(schedule_id);

-- TICKETS
CREATE TABLE tickets (
  id UUID PRIMARY KEY,
  transaction_id UUID NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
  seat_id UUID NOT NULL REFERENCES schedule_seats(id),
  status ticketz_status NOT NULL DEFAULT 'PENDING',
  schedule_id UUID NOT NULL REFERENCES schedules(id),
  created_at TIMESTAMP NOT NULL DEFAULT NOW(),
  UNIQUE (schedule_id, seat_id)
);

CREATE INDEX idx_tickets_schedule_id ON tickets(schedule_id);
CREATE INDEX idx_tickets_transaction_id ON tickets(transaction_id);
