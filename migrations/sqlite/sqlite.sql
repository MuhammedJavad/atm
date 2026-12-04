CREATE TABLE IF NOT EXISTS users (
 id TEXT PRIMARY KEY, email TEXT UNIQUE, password_hash TEXT
);
CREATE TABLE IF NOT EXISTS goals (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 updated_at DATETIME,
 title TEXT NOT NULL, description TEXT, type TEXT NOT NULL,
 parent_id INTEGER, user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 "in" DATE NOT NULL,
 UNIQUE(id, user_id),
 FOREIGN KEY(parent_id, user_id) REFERENCES goals(id, user_id)
);
CREATE TABLE IF NOT EXISTS tasks (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 updated_at DATETIME,
 title TEXT NOT NULL, description TEXT, goal_id INTEGER,
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 completed BOOLEAN NOT NULL DEFAULT FALSE,
 week_start DATE NOT NULL, "on" DATE NOT NULL, start TEXT, "end" TEXT,
 FOREIGN KEY(goal_id, user_id) REFERENCES goals(id, user_id)
);
-- SQLite cannot SET NULL on just the relationship column of a composite FK.
-- Detach dependents before deletion while retaining their non-null owner.
CREATE TRIGGER IF NOT EXISTS goals_detach BEFORE DELETE ON goals BEGIN
 UPDATE goals SET parent_id = NULL WHERE parent_id = OLD.id AND user_id = OLD.user_id;
 UPDATE tasks SET goal_id = NULL WHERE goal_id = OLD.id AND user_id = OLD.user_id;
END;
CREATE TABLE IF NOT EXISTS outbox (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 source TEXT NOT NULL, key TEXT NOT NULL, value INTEGER NOT NULL,
 err TEXT, processed_date DATETIME,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS ix_goals_user_type_created ON goals(user_id, type, created_at);
CREATE INDEX IF NOT EXISTS ix_goals_user_type_in ON goals(user_id, type, "in");
CREATE INDEX IF NOT EXISTS ix_tasks_user_on_start ON tasks(user_id, "on", start);
CREATE INDEX IF NOT EXISTS ix_tasks_user_week ON tasks(user_id, week_start);
CREATE INDEX IF NOT EXISTS idx_outbox_pending ON outbox(source, key, processed_date);

CREATE TRIGGER IF NOT EXISTS goals_audit_insert BEFORE INSERT ON goals
 WHEN NEW.updated_at IS NOT NULL BEGIN
 SELECT RAISE(ABORT, 'updated_at is update only');
END;
CREATE TRIGGER IF NOT EXISTS goals_audit_created BEFORE UPDATE ON goals
 WHEN NEW.created_at IS NOT OLD.created_at BEGIN
 SELECT RAISE(ABORT, 'created_at is insert only');
END;
CREATE TRIGGER IF NOT EXISTS goals_audit_updated AFTER UPDATE ON goals
 WHEN NEW.updated_at IS OLD.updated_at BEGIN
 UPDATE goals SET updated_at = strftime('%Y-%m-%d %H:%M:%f', 'now')
 WHERE id = NEW.id;
END;

CREATE TRIGGER IF NOT EXISTS tasks_audit_insert BEFORE INSERT ON tasks
 WHEN NEW.updated_at IS NOT NULL BEGIN
 SELECT RAISE(ABORT, 'updated_at is update only');
END;
CREATE TRIGGER IF NOT EXISTS tasks_audit_created BEFORE UPDATE ON tasks
 WHEN NEW.created_at IS NOT OLD.created_at BEGIN
 SELECT RAISE(ABORT, 'created_at is insert only');
END;
CREATE TRIGGER IF NOT EXISTS tasks_audit_updated AFTER UPDATE ON tasks
 WHEN NEW.updated_at IS OLD.updated_at BEGIN
 UPDATE tasks SET updated_at = strftime('%Y-%m-%d %H:%M:%f', 'now')
 WHERE id = NEW.id;
END;
