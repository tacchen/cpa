-- Seed data for users table
-- Username: testuser
-- Password: password123
INSERT INTO users (username, password, created_at, updated_at)
VALUES ('testuser', '$2a$10$osYA2d5RjP3vBUETbtY5U.VORGz7QC6q9XzvHNTk79IvE1tnPucd2', NOW(), NOW())
ON CONFLICT (username) DO NOTHING;
