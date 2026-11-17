-- Preserve user_id in the composite ownership keys when unlinking references.
ALTER TABLE goals DROP CONSTRAINT goals_parent_id_user_id_fkey;
ALTER TABLE goals ADD CONSTRAINT goals_parent_id_user_id_fkey
    FOREIGN KEY (parent_id, user_id) REFERENCES goals (id, user_id)
    ON DELETE SET NULL (parent_id);

ALTER TABLE tasks DROP CONSTRAINT tasks_goal_id_user_id_fkey;
ALTER TABLE tasks ADD CONSTRAINT tasks_goal_id_user_id_fkey
    FOREIGN KEY (goal_id, user_id) REFERENCES goals (id, user_id)
    ON DELETE SET NULL (goal_id);
