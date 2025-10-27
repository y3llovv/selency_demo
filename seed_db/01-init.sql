-- Initialize database schema and data
-- This file will be executed by PostgreSQL on first startup

-- First create the tables
\i /docker-entrypoint-initdb.d/tables.sql

-- Then insert the seed data (now with proper conflict handling)
\i /docker-entrypoint-initdb.d/seed-db.sql
