-- 001_initial.sql
-- Initial schema: all v1 tables, foreign keys, and indexes.
-- CHECK constraints, uniqueness triggers, and FTS5 are added in 002_constraints.sql.

-- ---------------------------------------------------------------------------
-- persons
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS persons (
    id                   TEXT    PRIMARY KEY,
    name                 TEXT    NOT NULL,
    role                 TEXT,
    level                TEXT,
    relationship         TEXT    NOT NULL DEFAULT 'report',
    start_date           TEXT,
    status               TEXT    NOT NULL DEFAULT 'active',
    next_meeting_at      TEXT,
    meeting_cadence_days INTEGER,
    created_at           TEXT    NOT NULL,
    updated_at           TEXT    NOT NULL
);

-- ---------------------------------------------------------------------------
-- person_history
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS person_history (
    id         TEXT PRIMARY KEY,
    person_id  TEXT NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    field      TEXT NOT NULL,
    old_value  TEXT,
    new_value  TEXT NOT NULL,
    changed_at TEXT NOT NULL
);

-- ---------------------------------------------------------------------------
-- personal_context
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS personal_context (
    id         TEXT PRIMARY KEY,
    person_id  TEXT NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    key        TEXT NOT NULL,
    value      TEXT NOT NULL,
    created_at TEXT NOT NULL
);

-- ---------------------------------------------------------------------------
-- personal_context_typed
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS personal_context_typed (
    person_id      TEXT PRIMARY KEY REFERENCES persons(id) ON DELETE CASCADE,
    birthday_month INTEGER,
    birthday_day   INTEGER,
    birthday_year  INTEGER
);

-- ---------------------------------------------------------------------------
-- notes
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS notes (
    id         TEXT PRIMARY KEY,
    content    TEXT NOT NULL,
    category   TEXT DEFAULT NULL,
    visibility TEXT NOT NULL DEFAULT 'private',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

-- ---------------------------------------------------------------------------
-- note_persons
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS note_persons (
    note_id   TEXT NOT NULL REFERENCES notes(id)   ON DELETE CASCADE,
    person_id TEXT NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    PRIMARY KEY (note_id, person_id)
);

-- ---------------------------------------------------------------------------
-- note_labels
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS note_labels (
    note_id TEXT NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    label   TEXT NOT NULL,
    PRIMARY KEY (note_id, label)
);

-- ---------------------------------------------------------------------------
-- note_references
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS note_references (
    id      TEXT PRIMARY KEY,
    note_id TEXT NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    url     TEXT NOT NULL,
    title   TEXT
);

-- ---------------------------------------------------------------------------
-- initiatives  (defined before note_initiatives which FK-references it)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS initiatives (
    id          TEXT PRIMARY KEY,
    title       TEXT NOT NULL,
    description TEXT,
    status      TEXT NOT NULL DEFAULT 'active',
    start_date  TEXT,
    end_date    TEXT,
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
);

-- ---------------------------------------------------------------------------
-- note_initiatives
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS note_initiatives (
    note_id        TEXT NOT NULL REFERENCES notes(id)       ON DELETE CASCADE,
    initiative_id  TEXT NOT NULL REFERENCES initiatives(id) ON DELETE CASCADE,
    PRIMARY KEY (note_id, initiative_id)
);

-- ---------------------------------------------------------------------------
-- meeting_records  (defined before note_meetings which FK-references it)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS meeting_records (
    id                TEXT PRIMARY KEY,
    person_id         TEXT NOT NULL REFERENCES persons(id) ON DELETE RESTRICT,
    template_name     TEXT NOT NULL,
    template_snapshot TEXT NOT NULL,
    summary           TEXT,
    meeting_date      TEXT NOT NULL,
    created_at        TEXT NOT NULL,
    updated_at        TEXT NOT NULL
);

-- ---------------------------------------------------------------------------
-- note_meetings
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS note_meetings (
    note_id    TEXT NOT NULL REFERENCES notes(id)           ON DELETE CASCADE,
    meeting_id TEXT NOT NULL REFERENCES meeting_records(id) ON DELETE CASCADE,
    PRIMARY KEY (note_id, meeting_id)
);

-- ---------------------------------------------------------------------------
-- goals  (defined before note_goals which FK-references it)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS goals (
    id           TEXT PRIMARY KEY,
    person_id    TEXT NOT NULL REFERENCES persons(id) ON DELETE RESTRICT,
    title        TEXT NOT NULL,
    description  TEXT,
    status       TEXT NOT NULL DEFAULT 'open',
    due_date     TEXT,
    completed_at TEXT,
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL
);

-- ---------------------------------------------------------------------------
-- note_goals
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS note_goals (
    note_id TEXT NOT NULL REFERENCES notes(id)  ON DELETE CASCADE,
    goal_id TEXT NOT NULL REFERENCES goals(id)  ON DELETE CASCADE,
    PRIMARY KEY (note_id, goal_id)
);

-- ---------------------------------------------------------------------------
-- onboarding_templates  (defined before onboarding_plans and note_milestones)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS onboarding_templates (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    description TEXT,
    created_at  TEXT NOT NULL
);

-- ---------------------------------------------------------------------------
-- onboarding_template_milestones
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS onboarding_template_milestones (
    id              TEXT    PRIMARY KEY,
    template_id     TEXT    NOT NULL REFERENCES onboarding_templates(id) ON DELETE CASCADE,
    title           TEXT    NOT NULL,
    description     TEXT,
    category        TEXT,
    days_from_start INTEGER NOT NULL,
    sort_order      INTEGER NOT NULL
);

-- ---------------------------------------------------------------------------
-- onboarding_plans
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS onboarding_plans (
    id          TEXT PRIMARY KEY,
    person_id   TEXT NOT NULL REFERENCES persons(id)             ON DELETE RESTRICT,
    template_id TEXT          REFERENCES onboarding_templates(id) ON DELETE RESTRICT,
    status      TEXT NOT NULL DEFAULT 'active',
    created_at  TEXT NOT NULL
);

-- ---------------------------------------------------------------------------
-- onboarding_milestones  (defined before note_milestones which FK-references it)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS onboarding_milestones (
    id            TEXT    PRIMARY KEY,
    plan_id       TEXT    NOT NULL REFERENCES onboarding_plans(id) ON DELETE CASCADE,
    title         TEXT    NOT NULL,
    description   TEXT,
    category      TEXT,
    expected_date TEXT    NOT NULL,
    status        TEXT    NOT NULL DEFAULT 'pending',
    completed_at  TEXT,
    sort_order    INTEGER NOT NULL
);

-- ---------------------------------------------------------------------------
-- note_milestones
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS note_milestones (
    note_id      TEXT NOT NULL REFERENCES notes(id)               ON DELETE CASCADE,
    milestone_id TEXT NOT NULL REFERENCES onboarding_milestones(id) ON DELETE CASCADE,
    PRIMARY KEY (note_id, milestone_id)
);

-- ---------------------------------------------------------------------------
-- action_items
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS action_items (
    id              TEXT PRIMARY KEY,
    person_id       TEXT NOT NULL REFERENCES persons(id) ON DELETE RESTRICT,
    description     TEXT NOT NULL,
    owner_kind      TEXT NOT NULL DEFAULT 'manager',
    owner_person_id TEXT          REFERENCES persons(id) ON DELETE RESTRICT,
    status          TEXT NOT NULL DEFAULT 'open',
    due_date        TEXT,
    source_type     TEXT,
    source_id       TEXT,
    completed_at    TEXT,
    created_at      TEXT NOT NULL,
    updated_at      TEXT NOT NULL
);

-- ---------------------------------------------------------------------------
-- growth_dimensions
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS growth_dimensions (
    id          TEXT    PRIMARY KEY,
    name        TEXT    NOT NULL UNIQUE,
    group_name  TEXT,
    description TEXT,
    scale_min   INTEGER NOT NULL DEFAULT 1,
    scale_max   INTEGER NOT NULL DEFAULT 5,
    sort_order  INTEGER NOT NULL DEFAULT 0,
    created_at  TEXT    NOT NULL
);

-- ---------------------------------------------------------------------------
-- growth_dimension_labels
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS growth_dimension_labels (
    dimension_id TEXT    NOT NULL REFERENCES growth_dimensions(id) ON DELETE CASCADE,
    level        INTEGER NOT NULL,
    label        TEXT    NOT NULL,
    PRIMARY KEY (dimension_id, level)
);

-- ---------------------------------------------------------------------------
-- growth_assessments
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS growth_assessments (
    id           TEXT    PRIMARY KEY,
    person_id    TEXT    NOT NULL REFERENCES persons(id)           ON DELETE RESTRICT,
    dimension_id TEXT    NOT NULL REFERENCES growth_dimensions(id) ON DELETE RESTRICT,
    rating       INTEGER NOT NULL,
    note         TEXT,
    assessed_at  TEXT    NOT NULL
);

-- ---------------------------------------------------------------------------
-- initiative_persons
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS initiative_persons (
    initiative_id TEXT NOT NULL REFERENCES initiatives(id) ON DELETE CASCADE,
    person_id     TEXT NOT NULL REFERENCES persons(id)     ON DELETE CASCADE,
    PRIMARY KEY (initiative_id, person_id)
);

-- ---------------------------------------------------------------------------
-- meeting_templates
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS meeting_templates (
    id          TEXT    PRIMARY KEY,
    name        TEXT    NOT NULL UNIQUE,
    description TEXT,
    is_builtin  INTEGER NOT NULL DEFAULT 0,
    created_at  TEXT    NOT NULL,
    updated_at  TEXT    NOT NULL
);

-- ---------------------------------------------------------------------------
-- meeting_template_sections
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS meeting_template_sections (
    id          TEXT    PRIMARY KEY,
    template_id TEXT    NOT NULL REFERENCES meeting_templates(id) ON DELETE CASCADE,
    name        TEXT    NOT NULL,
    description TEXT,
    sort_order  INTEGER NOT NULL
);

-- ---------------------------------------------------------------------------
-- person_meeting_template
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS person_meeting_template (
    person_id   TEXT PRIMARY KEY REFERENCES persons(id)          ON DELETE CASCADE,
    template_id TEXT NOT NULL    REFERENCES meeting_templates(id) ON DELETE RESTRICT
);

-- ---------------------------------------------------------------------------
-- meeting_record_sections
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS meeting_record_sections (
    id           TEXT    PRIMARY KEY,
    meeting_id   TEXT    NOT NULL REFERENCES meeting_records(id) ON DELETE CASCADE,
    section_name TEXT    NOT NULL,
    content      TEXT,
    sort_order   INTEGER NOT NULL
);

-- ---------------------------------------------------------------------------
-- config
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS config (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

-- ---------------------------------------------------------------------------
-- agenda_items
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS agenda_items (
    id         TEXT PRIMARY KEY,
    person_id  TEXT NOT NULL REFERENCES persons(id) ON DELETE RESTRICT,
    content    TEXT NOT NULL,
    status     TEXT NOT NULL DEFAULT 'open',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

-- ---------------------------------------------------------------------------
-- Indexes (TRD-DB-011)
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_persons_relationship
    ON persons(relationship);

CREATE INDEX IF NOT EXISTS idx_persons_status
    ON persons(status);

CREATE INDEX IF NOT EXISTS idx_notes_created_at
    ON notes(created_at);

CREATE INDEX IF NOT EXISTS idx_note_persons_person_id
    ON note_persons(person_id);

CREATE INDEX IF NOT EXISTS idx_note_labels_label
    ON note_labels(label);

CREATE INDEX IF NOT EXISTS idx_goals_person_id
    ON goals(person_id);

CREATE INDEX IF NOT EXISTS idx_goals_status
    ON goals(status);

CREATE INDEX IF NOT EXISTS idx_goals_due_date
    ON goals(due_date);

CREATE INDEX IF NOT EXISTS idx_action_items_person_id
    ON action_items(person_id);

CREATE INDEX IF NOT EXISTS idx_action_items_status
    ON action_items(status);

CREATE INDEX IF NOT EXISTS idx_action_items_due_date
    ON action_items(due_date);

CREATE INDEX IF NOT EXISTS idx_agenda_items_person_id
    ON agenda_items(person_id);

CREATE INDEX IF NOT EXISTS idx_agenda_items_status
    ON agenda_items(status);

CREATE INDEX IF NOT EXISTS idx_growth_assessments_person_id
    ON growth_assessments(person_id);

CREATE INDEX IF NOT EXISTS idx_meeting_records_person_id
    ON meeting_records(person_id);

CREATE INDEX IF NOT EXISTS idx_meeting_records_meeting_date
    ON meeting_records(meeting_date);

CREATE INDEX IF NOT EXISTS idx_onboarding_milestones_plan_id
    ON onboarding_milestones(plan_id);

CREATE INDEX IF NOT EXISTS idx_onboarding_milestones_status
    ON onboarding_milestones(status);

CREATE INDEX IF NOT EXISTS idx_initiative_persons_person_id
    ON initiative_persons(person_id);

CREATE INDEX IF NOT EXISTS idx_person_history_person_id_changed_at
    ON person_history(person_id, changed_at DESC);
