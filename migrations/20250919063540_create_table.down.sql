DROP TRIGGER IF EXISTS update_seat_groups_updated_at ON seat_groups;

DROP TRIGGER IF EXISTS update_seats_updated_at ON seats;

DROP TRIGGER IF EXISTS update_event_sessions_updated_at ON event_sessions;

DROP TRIGGER IF EXISTS update_events_updated_at ON events;

DROP TRIGGER IF EXISTS update_locations_updated_at ON locations;

DROP FUNCTION IF EXISTS update_updated_at_column ();

DROP TABLE IF EXISTS seat_group_seats;

DROP TABLE IF EXISTS seat_groups;

DROP TABLE IF EXISTS seats;

DROP TABLE IF EXISTS event_sessions;

DROP TABLE IF EXISTS events;

DROP TABLE IF EXISTS locations;

DROP EXTENSION IF EXISTS "pgcrypto";

DROP EXTENSION IF EXISTS "uuid-ossp";