-- 002_constraints.sql
-- CHECK constraints (via BEFORE INSERT/UPDATE triggers), self/manager uniqueness
-- triggers, meeting_records DELETE trigger, and FTS5 virtual table with sync triggers.

-- ---------------------------------------------------------------------------
-- CHECK constraints: persons.relationship
-- ---------------------------------------------------------------------------
CREATE TRIGGER chk_persons_relationship_insert
BEFORE INSERT ON persons
WHEN NEW.relationship NOT IN ('report', 'manager', 'skip_level', 'peer', 'self')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for persons.relationship');
END;

CREATE TRIGGER chk_persons_relationship_update
BEFORE UPDATE ON persons
WHEN NEW.relationship NOT IN ('report', 'manager', 'skip_level', 'peer', 'self')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for persons.relationship');
END;

-- ---------------------------------------------------------------------------
-- CHECK constraints: persons.status
-- ---------------------------------------------------------------------------
CREATE TRIGGER chk_persons_status_insert
BEFORE INSERT ON persons
WHEN NEW.status NOT IN ('active', 'inactive')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for persons.status');
END;

CREATE TRIGGER chk_persons_status_update
BEFORE UPDATE ON persons
WHEN NEW.status NOT IN ('active', 'inactive')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for persons.status');
END;

-- ---------------------------------------------------------------------------
-- CHECK constraints: notes.category
-- ---------------------------------------------------------------------------
CREATE TRIGGER chk_notes_category_insert
BEFORE INSERT ON notes
WHEN NEW.category IS NOT NULL
  AND NEW.category NOT IN ('observation', 'win', 'concern', 'feedback', 'follow_up')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for notes.category');
END;

CREATE TRIGGER chk_notes_category_update
BEFORE UPDATE ON notes
WHEN NEW.category IS NOT NULL
  AND NEW.category NOT IN ('observation', 'win', 'concern', 'feedback', 'follow_up')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for notes.category');
END;

-- ---------------------------------------------------------------------------
-- CHECK constraints: notes.visibility
-- ---------------------------------------------------------------------------
CREATE TRIGGER chk_notes_visibility_insert
BEFORE INSERT ON notes
WHEN NEW.visibility NOT IN ('private', 'shareable')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for notes.visibility');
END;

CREATE TRIGGER chk_notes_visibility_update
BEFORE UPDATE ON notes
WHEN NEW.visibility NOT IN ('private', 'shareable')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for notes.visibility');
END;

-- ---------------------------------------------------------------------------
-- CHECK constraints: goals.status
-- ---------------------------------------------------------------------------
CREATE TRIGGER chk_goals_status_insert
BEFORE INSERT ON goals
WHEN NEW.status NOT IN ('open', 'in_progress', 'completed', 'abandoned')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for goals.status');
END;

CREATE TRIGGER chk_goals_status_update
BEFORE UPDATE ON goals
WHEN NEW.status NOT IN ('open', 'in_progress', 'completed', 'abandoned')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for goals.status');
END;

-- ---------------------------------------------------------------------------
-- CHECK constraints: action_items.status
-- ---------------------------------------------------------------------------
CREATE TRIGGER chk_action_items_status_insert
BEFORE INSERT ON action_items
WHEN NEW.status NOT IN ('open', 'completed')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for action_items.status');
END;

CREATE TRIGGER chk_action_items_status_update
BEFORE UPDATE ON action_items
WHEN NEW.status NOT IN ('open', 'completed')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for action_items.status');
END;

-- ---------------------------------------------------------------------------
-- CHECK constraints: action_items.owner_kind
-- ---------------------------------------------------------------------------
CREATE TRIGGER chk_action_items_owner_kind_insert
BEFORE INSERT ON action_items
WHEN NEW.owner_kind NOT IN ('manager', 'report', 'self', 'other')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for action_items.owner_kind');
END;

CREATE TRIGGER chk_action_items_owner_kind_update
BEFORE UPDATE ON action_items
WHEN NEW.owner_kind NOT IN ('manager', 'report', 'self', 'other')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for action_items.owner_kind');
END;

-- ---------------------------------------------------------------------------
-- CHECK constraints: action_items.source_type
-- ---------------------------------------------------------------------------
CREATE TRIGGER chk_action_items_source_type_insert
BEFORE INSERT ON action_items
WHEN NEW.source_type IS NOT NULL
  AND NEW.source_type NOT IN ('meeting', 'grow', 'standalone')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for action_items.source_type');
END;

CREATE TRIGGER chk_action_items_source_type_update
BEFORE UPDATE ON action_items
WHEN NEW.source_type IS NOT NULL
  AND NEW.source_type NOT IN ('meeting', 'grow', 'standalone')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for action_items.source_type');
END;

-- ---------------------------------------------------------------------------
-- CHECK constraints: initiatives.status
-- ---------------------------------------------------------------------------
CREATE TRIGGER chk_initiatives_status_insert
BEFORE INSERT ON initiatives
WHEN NEW.status NOT IN ('active', 'completed', 'paused', 'abandoned')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for initiatives.status');
END;

CREATE TRIGGER chk_initiatives_status_update
BEFORE UPDATE ON initiatives
WHEN NEW.status NOT IN ('active', 'completed', 'paused', 'abandoned')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for initiatives.status');
END;

-- ---------------------------------------------------------------------------
-- CHECK constraints: onboarding_plans.status
-- ---------------------------------------------------------------------------
CREATE TRIGGER chk_onboarding_plans_status_insert
BEFORE INSERT ON onboarding_plans
WHEN NEW.status NOT IN ('active', 'completed')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for onboarding_plans.status');
END;

CREATE TRIGGER chk_onboarding_plans_status_update
BEFORE UPDATE ON onboarding_plans
WHEN NEW.status NOT IN ('active', 'completed')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for onboarding_plans.status');
END;

-- ---------------------------------------------------------------------------
-- CHECK constraints: onboarding_milestones.status
-- ---------------------------------------------------------------------------
CREATE TRIGGER chk_onboarding_milestones_status_insert
BEFORE INSERT ON onboarding_milestones
WHEN NEW.status NOT IN ('pending', 'completed')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for onboarding_milestones.status');
END;

CREATE TRIGGER chk_onboarding_milestones_status_update
BEFORE UPDATE ON onboarding_milestones
WHEN NEW.status NOT IN ('pending', 'completed')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for onboarding_milestones.status');
END;

-- ---------------------------------------------------------------------------
-- CHECK constraints: agenda_items.status
-- ---------------------------------------------------------------------------
CREATE TRIGGER chk_agenda_items_status_insert
BEFORE INSERT ON agenda_items
WHEN NEW.status NOT IN ('open', 'raised', 'deferred')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for agenda_items.status');
END;

CREATE TRIGGER chk_agenda_items_status_update
BEFORE UPDATE ON agenda_items
WHEN NEW.status NOT IN ('open', 'raised', 'deferred')
BEGIN
    SELECT RAISE(ABORT, 'Invalid value for agenda_items.status');
END;

-- ---------------------------------------------------------------------------
-- Uniqueness triggers: persons.relationship = 'self'
-- ---------------------------------------------------------------------------
CREATE TRIGGER enforce_single_self_insert
BEFORE INSERT ON persons
WHEN NEW.relationship = 'self'
BEGIN
    SELECT RAISE(ABORT, 'Only one person may have relationship type self')
    WHERE (SELECT COUNT(*) FROM persons WHERE relationship = 'self') > 0;
END;

CREATE TRIGGER enforce_single_self_update
BEFORE UPDATE ON persons
WHEN NEW.relationship = 'self'
BEGIN
    SELECT RAISE(ABORT, 'Only one person may have relationship type self')
    WHERE (SELECT COUNT(*) FROM persons WHERE relationship = 'self' AND id != NEW.id) > 0;
END;

-- ---------------------------------------------------------------------------
-- Uniqueness triggers: persons.relationship = 'manager'
-- ---------------------------------------------------------------------------
CREATE TRIGGER enforce_single_manager_insert
BEFORE INSERT ON persons
WHEN NEW.relationship = 'manager'
BEGIN
    SELECT RAISE(ABORT, 'Only one person may have relationship type manager')
    WHERE (SELECT COUNT(*) FROM persons WHERE relationship = 'manager') > 0;
END;

CREATE TRIGGER enforce_single_manager_update
BEFORE UPDATE ON persons
WHEN NEW.relationship = 'manager'
BEGIN
    SELECT RAISE(ABORT, 'Only one person may have relationship type manager')
    WHERE (SELECT COUNT(*) FROM persons WHERE relationship = 'manager' AND id != NEW.id) > 0;
END;

-- ---------------------------------------------------------------------------
-- DELETE trigger: meeting_records -> action_items.source_id = NULL
-- ---------------------------------------------------------------------------
CREATE TRIGGER meeting_records_delete_nullify_action_source
BEFORE DELETE ON meeting_records
BEGIN
    UPDATE action_items SET source_id = NULL WHERE source_id = OLD.id;
END;

-- ---------------------------------------------------------------------------
-- FTS5 virtual table for notes
-- ---------------------------------------------------------------------------
CREATE VIRTUAL TABLE notes_fts USING fts5(content, note_id UNINDEXED);

-- ---------------------------------------------------------------------------
-- FTS5 sync triggers on notes
-- ---------------------------------------------------------------------------
CREATE TRIGGER notes_fts_insert
AFTER INSERT ON notes
BEGIN
    INSERT INTO notes_fts (content, note_id) VALUES (NEW.content, NEW.id);
END;

CREATE TRIGGER notes_fts_update
AFTER UPDATE OF content ON notes
BEGIN
    DELETE FROM notes_fts WHERE note_id = OLD.id;
    INSERT INTO notes_fts (content, note_id) VALUES (NEW.content, NEW.id);
END;

CREATE TRIGGER notes_fts_delete
AFTER DELETE ON notes
BEGIN
    DELETE FROM notes_fts WHERE note_id = OLD.id;
END;
