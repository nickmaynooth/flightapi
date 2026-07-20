-- Schema + seed data for flightapi.
-- Applied automatically on startup (see db.go). Idempotent, so it is safe to
-- run on every boot, locally and on Cloud Run.

CREATE TABLE IF NOT EXISTS airports (
    code    TEXT PRIMARY KEY,
    name    TEXT NOT NULL,
    city    TEXT NOT NULL,
    country TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS flights (
    id         BIGSERIAL PRIMARY KEY,
    from_code  TEXT NOT NULL REFERENCES airports(code),
    to_code    TEXT NOT NULL REFERENCES airports(code),
    airline    TEXT NOT NULL,
    departure  TIMESTAMPTZ NOT NULL,
    arrival    TIMESTAMPTZ NOT NULL,
    price      NUMERIC(10,2) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_flights_from ON flights(from_code);
CREATE INDEX IF NOT EXISTS idx_flights_to   ON flights(to_code);

-- ---- Seed airports (20 major hubs) ----
INSERT INTO airports (code, name, city, country) VALUES
    ('DUB', 'Dublin Airport',                'Dublin',        'Ireland'),
    ('LHR', 'Heathrow Airport',              'London',        'United Kingdom'),
    ('CDG', 'Charles de Gaulle Airport',     'Paris',         'France'),
    ('AMS', 'Amsterdam Schiphol',            'Amsterdam',     'Netherlands'),
    ('FRA', 'Frankfurt Airport',             'Frankfurt',     'Germany'),
    ('MAD', 'Adolfo Suarez Madrid-Barajas',  'Madrid',        'Spain'),
    ('FCO', 'Leonardo da Vinci-Fiumicino',   'Rome',          'Italy'),
    ('ZRH', 'Zurich Airport',                'Zurich',        'Switzerland'),
    ('CPH', 'Copenhagen Airport',            'Copenhagen',    'Denmark'),
    ('LIS', 'Humberto Delgado Airport',      'Lisbon',        'Portugal'),
    ('JFK', 'John F. Kennedy International',  'New York',      'United States'),
    ('EWR', 'Newark Liberty International',   'Newark',        'United States'),
    ('BOS', 'Logan International Airport',    'Boston',        'United States'),
    ('ORD', 'O''Hare International Airport',  'Chicago',       'United States'),
    ('LAX', 'Los Angeles International',      'Los Angeles',   'United States'),
    ('SFO', 'San Francisco International',    'San Francisco', 'United States'),
    ('YYZ', 'Toronto Pearson International',  'Toronto',       'Canada'),
    ('DXB', 'Dubai International Airport',    'Dubai',         'United Arab Emirates'),
    ('SIN', 'Singapore Changi Airport',      'Singapore',     'Singapore'),
    ('SYD', 'Sydney Kingsford Smith',        'Sydney',        'Australia')
ON CONFLICT (code) DO NOTHING;

-- ---- Seed flights (~40 routes, real airlines, sample times/prices) ----
-- Guarded with NOT EXISTS so repeated boots do not duplicate rows.
INSERT INTO flights (from_code, to_code, airline, departure, arrival, price)
SELECT * FROM (VALUES
    -- from Dublin
    ('DUB','LHR','Aer Lingus',      TIMESTAMPTZ '2026-08-01 07:00:00+00', TIMESTAMPTZ '2026-08-01 08:25:00+00',  69.00),
    ('DUB','LHR','British Airways', TIMESTAMPTZ '2026-08-01 12:30:00+00', TIMESTAMPTZ '2026-08-01 13:55:00+00',  84.00),
    ('DUB','CDG','Aer Lingus',      TIMESTAMPTZ '2026-08-01 09:30:00+00', TIMESTAMPTZ '2026-08-01 12:45:00+00', 130.00),
    ('DUB','AMS','KLM',             TIMESTAMPTZ '2026-08-01 06:45:00+00', TIMESTAMPTZ '2026-08-01 09:10:00+00', 110.00),
    ('DUB','FRA','Lufthansa',       TIMESTAMPTZ '2026-08-01 10:15:00+00', TIMESTAMPTZ '2026-08-01 13:35:00+00', 145.00),
    ('DUB','JFK','Aer Lingus',      TIMESTAMPTZ '2026-08-01 11:00:00+00', TIMESTAMPTZ '2026-08-01 19:30:00+00', 420.00),
    ('DUB','JFK','Delta',           TIMESTAMPTZ '2026-08-01 14:00:00+00', TIMESTAMPTZ '2026-08-01 22:15:00+00', 465.00),
    ('DUB','BOS','Aer Lingus',      TIMESTAMPTZ '2026-08-01 10:30:00+00', TIMESTAMPTZ '2026-08-01 18:05:00+00', 390.00),
    -- from London
    ('LHR','DUB','British Airways', TIMESTAMPTZ '2026-08-02 06:00:00+00', TIMESTAMPTZ '2026-08-02 07:25:00+00',  72.00),
    ('LHR','JFK','British Airways', TIMESTAMPTZ '2026-08-02 09:00:00+00', TIMESTAMPTZ '2026-08-02 17:45:00+00', 510.00),
    ('LHR','LAX','British Airways', TIMESTAMPTZ '2026-08-02 11:30:00+00', TIMESTAMPTZ '2026-08-02 23:10:00+00', 640.00),
    ('LHR','DXB','Emirates',        TIMESTAMPTZ '2026-08-02 22:00:00+00', TIMESTAMPTZ '2026-08-03 08:30:00+00', 520.00),
    ('LHR','FRA','Lufthansa',       TIMESTAMPTZ '2026-08-02 07:15:00+00', TIMESTAMPTZ '2026-08-02 09:55:00+00', 130.00),
    -- from Paris / Amsterdam / Frankfurt
    ('CDG','DUB','Air France',      TIMESTAMPTZ '2026-08-02 16:00:00+00', TIMESTAMPTZ '2026-08-02 17:20:00+00', 118.00),
    ('CDG','JFK','Air France',      TIMESTAMPTZ '2026-08-02 10:00:00+00', TIMESTAMPTZ '2026-08-02 18:30:00+00', 480.00),
    ('AMS','DUB','KLM',             TIMESTAMPTZ '2026-08-02 10:00:00+00', TIMESTAMPTZ '2026-08-02 11:20:00+00',  95.00),
    ('AMS','SIN','KLM',             TIMESTAMPTZ '2026-08-02 21:30:00+00', TIMESTAMPTZ '2026-08-03 15:45:00+00', 690.00),
    ('FRA','JFK','Lufthansa',       TIMESTAMPTZ '2026-08-02 13:00:00+00', TIMESTAMPTZ '2026-08-02 21:40:00+00', 505.00),
    ('FRA','SIN','Lufthansa',       TIMESTAMPTZ '2026-08-02 22:15:00+00', TIMESTAMPTZ '2026-08-03 16:20:00+00', 715.00),
    -- from Madrid / Rome / Zurich / Copenhagen / Lisbon
    ('MAD','JFK','Iberia',          TIMESTAMPTZ '2026-08-03 12:00:00+00', TIMESTAMPTZ '2026-08-03 20:25:00+00', 470.00),
    ('MAD','LHR','Iberia',          TIMESTAMPTZ '2026-08-03 07:30:00+00', TIMESTAMPTZ '2026-08-03 09:00:00+00', 120.00),
    ('FCO','DUB','Ryanair',         TIMESTAMPTZ '2026-08-03 08:00:00+00', TIMESTAMPTZ '2026-08-03 10:35:00+00',  79.00),
    ('FCO','JFK','ITA Airways',     TIMESTAMPTZ '2026-08-03 10:30:00+00', TIMESTAMPTZ '2026-08-03 19:40:00+00', 495.00),
    ('ZRH','LHR','Swiss',           TIMESTAMPTZ '2026-08-03 06:40:00+00', TIMESTAMPTZ '2026-08-03 09:20:00+00', 140.00),
    ('CPH','LHR','SAS',             TIMESTAMPTZ '2026-08-03 07:10:00+00', TIMESTAMPTZ '2026-08-03 08:45:00+00', 125.00),
    ('LIS','DUB','TAP Air Portugal',TIMESTAMPTZ '2026-08-03 09:20:00+00', TIMESTAMPTZ '2026-08-03 12:40:00+00', 135.00),
    -- from New York / Newark / Boston
    ('JFK','DUB','Aer Lingus',      TIMESTAMPTZ '2026-08-02 22:00:00+00', TIMESTAMPTZ '2026-08-03 09:00:00+00', 430.00),
    ('JFK','LHR','American Airlines',TIMESTAMPTZ '2026-08-02 19:30:00+00', TIMESTAMPTZ '2026-08-03 07:35:00+00', 525.00),
    ('JFK','LAX','JetBlue',         TIMESTAMPTZ '2026-08-02 08:00:00+00', TIMESTAMPTZ '2026-08-02 11:20:00+00', 210.00),
    ('JFK','SFO','United',          TIMESTAMPTZ '2026-08-02 09:15:00+00', TIMESTAMPTZ '2026-08-02 12:50:00+00', 235.00),
    ('EWR','SFO','United',          TIMESTAMPTZ '2026-08-02 07:45:00+00', TIMESTAMPTZ '2026-08-02 11:10:00+00', 228.00),
    ('BOS','DUB','Aer Lingus',      TIMESTAMPTZ '2026-08-02 20:30:00+00', TIMESTAMPTZ '2026-08-03 07:45:00+00', 395.00),
    ('BOS','LHR','British Airways', TIMESTAMPTZ '2026-08-02 21:00:00+00', TIMESTAMPTZ '2026-08-03 08:30:00+00', 505.00),
    -- from LA / SF / Toronto
    ('LAX','JFK','Delta',           TIMESTAMPTZ '2026-08-03 06:00:00+00', TIMESTAMPTZ '2026-08-03 14:20:00+00', 205.00),
    ('LAX','SYD','Qantas',          TIMESTAMPTZ '2026-08-03 22:30:00+00', TIMESTAMPTZ '2026-08-05 07:05:00+00', 890.00),
    ('SFO','SIN','Singapore Airlines',TIMESTAMPTZ '2026-08-03 23:00:00+00', TIMESTAMPTZ '2026-08-05 06:30:00+00', 940.00),
    ('YYZ','LHR','Air Canada',      TIMESTAMPTZ '2026-08-03 21:15:00+00', TIMESTAMPTZ '2026-08-04 09:05:00+00', 470.00),
    ('ORD','LHR','American Airlines',TIMESTAMPTZ '2026-08-03 18:00:00+00', TIMESTAMPTZ '2026-08-04 07:50:00+00', 500.00),
    -- from Dubai / Singapore / Sydney
    ('DXB','LHR','Emirates',        TIMESTAMPTZ '2026-08-04 03:00:00+00', TIMESTAMPTZ '2026-08-04 07:35:00+00', 515.00),
    ('SIN','SYD','Singapore Airlines',TIMESTAMPTZ '2026-08-04 20:00:00+00', TIMESTAMPTZ '2026-08-05 07:10:00+00', 430.00),
    ('SYD','SIN','Qantas',          TIMESTAMPTZ '2026-08-04 09:00:00+00', TIMESTAMPTZ '2026-08-04 15:15:00+00', 445.00)
) AS seed(from_code, to_code, airline, departure, arrival, price)
WHERE NOT EXISTS (SELECT 1 FROM flights);
