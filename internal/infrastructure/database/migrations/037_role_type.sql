-- The type of role that "Find new jobs" looks for. Empty for all types.
ALTER TABLE tasks ADD COLUMN role_type text NOT NULL DEFAULT '';
