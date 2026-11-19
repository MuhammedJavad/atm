DROP TABLE user_sessions;
ALTER TABLE goals DROP CONSTRAINT goals_owner_fk;
ALTER TABLE tasks DROP CONSTRAINT tasks_owner_fk;
DROP TABLE users;
