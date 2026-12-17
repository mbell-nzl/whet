package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const meetingDateLayout = "2006-01-02"

// MeetingTemplateSnapshotSection is one frozen template section on a meeting record.
type MeetingTemplateSnapshotSection struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
}

// MeetingRecord represents a meeting row with decoded template snapshot data.
type MeetingRecord struct {
	ID               string
	PersonID         string
	PersonName       string
	TemplateName     string
	TemplateSnapshot []MeetingTemplateSnapshotSection
	Summary          string
	MeetingDate      string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// MeetingRecordSection represents one editable section within a meeting record.
type MeetingRecordSection struct {
	ID          string
	MeetingID   string
	SectionName string
	Content     string
	SortOrder   int
}

// MeetingRepository defines data access for meeting records.
type MeetingRepository interface {
	InsertMeeting(ctx context.Context, meeting *MeetingRecord, sections []*MeetingRecordSection) error
	ListMeetingsByPerson(ctx context.Context, personID string) ([]*MeetingRecord, error)
	GetMeeting(ctx context.Context, meetingID string) (*MeetingRecord, error)
	ResolveMeetingID(ctx context.Context, prefix string) (string, error)
	ListMeetingSections(ctx context.Context, meetingID string) ([]*MeetingRecordSection, error)
	UpdateMeetingSection(ctx context.Context, section *MeetingRecordSection) error
	UpdateMeetingSummary(ctx context.Context, meetingID string, summary string, updatedAt time.Time) error
	ListCarryOverActions(ctx context.Context, personID string, meetingID string, meetingDate string) ([]*ActionItem, error)
	LinkNoteToMeeting(ctx context.Context, noteID string, meetingID string) error
	ListLinkedNotes(ctx context.Context, meetingID string) ([]*Note, error)
}

type meetingRepository struct {
	conn *sql.DB
}

// NewMeetingRepository returns a SQLite-backed MeetingRepository.
func NewMeetingRepository(conn *sql.DB) MeetingRepository {
	return &meetingRepository{conn: conn}
}

func (r *meetingRepository) InsertMeeting(
	ctx context.Context,
	meeting *MeetingRecord,
	sections []*MeetingRecordSection,
) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin insert meeting tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	snapshotJSON, err := json.Marshal(meeting.TemplateSnapshot)
	if err != nil {
		return fmt.Errorf("marshal template snapshot: %w", err)
	}
	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO meeting_records
		    (id, person_id, template_name, template_snapshot, summary, meeting_date, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		meeting.ID,
		meeting.PersonID,
		meeting.TemplateName,
		string(snapshotJSON),
		nullableStr(meeting.Summary),
		meeting.MeetingDate,
		meeting.CreatedAt.UTC().Format(sortableTimestampLayout),
		meeting.UpdatedAt.UTC().Format(sortableTimestampLayout),
	); err != nil {
		return fmt.Errorf("insert meeting: %w", err)
	}

	for _, section := range sections {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO meeting_record_sections
			    (id, meeting_id, section_name, content, sort_order)
			 VALUES (?, ?, ?, ?, ?)`,
			section.ID,
			meeting.ID,
			section.SectionName,
			nullableStr(section.Content),
			section.SortOrder,
		); err != nil {
			return fmt.Errorf("insert meeting section: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit insert meeting tx: %w", err)
	}
	return nil
}

func (r *meetingRepository) ListMeetingsByPerson(ctx context.Context, personID string) ([]*MeetingRecord, error) {
	const query = `
		SELECT mr.id, mr.person_id, p.name, mr.template_name, mr.template_snapshot,
		       COALESCE(mr.summary, ''), mr.meeting_date, mr.created_at, mr.updated_at
		FROM meeting_records mr
		INNER JOIN persons p ON p.id = mr.person_id
		WHERE mr.person_id = ?
		ORDER BY mr.meeting_date DESC, mr.created_at DESC, mr.id DESC`

	rows, err := r.conn.QueryContext(ctx, query, personID)
	if err != nil {
		return nil, fmt.Errorf("list meetings: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var meetings []*MeetingRecord
	for rows.Next() {
		meeting, err := scanMeetingRecord(rows)
		if err != nil {
			return nil, err
		}
		meetings = append(meetings, meeting)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list meetings rows: %w", err)
	}
	return meetings, nil
}

func (r *meetingRepository) GetMeeting(ctx context.Context, meetingID string) (*MeetingRecord, error) {
	const query = `
		SELECT mr.id, mr.person_id, p.name, mr.template_name, mr.template_snapshot,
		       COALESCE(mr.summary, ''), mr.meeting_date, mr.created_at, mr.updated_at
		FROM meeting_records mr
		INNER JOIN persons p ON p.id = mr.person_id
		WHERE mr.id = ?
		LIMIT 1`

	row := r.conn.QueryRowContext(ctx, query, meetingID)
	meeting, err := scanMeetingRecord(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return meeting, nil
}

func (r *meetingRepository) ResolveMeetingID(ctx context.Context, prefix string) (string, error) {
	trimmed := strings.TrimSpace(prefix)
	if trimmed == "" {
		return "", fmt.Errorf("meeting id is required")
	}

	rows, err := r.conn.QueryContext(
		ctx,
		`SELECT id FROM meeting_records WHERE id LIKE ? ORDER BY id LIMIT 6`,
		trimmed+"%",
	)
	if err != nil {
		return "", fmt.Errorf("resolve meeting id: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var matches []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return "", fmt.Errorf("resolve meeting id: %w", err)
		}
		matches = append(matches, id)
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("resolve meeting id rows: %w", err)
	}

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("meeting %q was not found", trimmed)
	case 1:
		return matches[0], nil
	default:
		return "", fmt.Errorf("meeting id prefix %q is ambiguous: %s", trimmed, strings.Join(matches, ", "))
	}
}

func (r *meetingRepository) ListMeetingSections(
	ctx context.Context,
	meetingID string,
) ([]*MeetingRecordSection, error) {
	rows, err := r.conn.QueryContext(
		ctx,
		`SELECT id, meeting_id, section_name, COALESCE(content, ''), sort_order
		 FROM meeting_record_sections
		 WHERE meeting_id = ?
		 ORDER BY sort_order ASC, id ASC`,
		meetingID,
	)
	if err != nil {
		return nil, fmt.Errorf("list meeting sections: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var sections []*MeetingRecordSection
	for rows.Next() {
		section, err := scanMeetingRecordSection(rows)
		if err != nil {
			return nil, err
		}
		sections = append(sections, section)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list meeting sections rows: %w", err)
	}
	return sections, nil
}

func (r *meetingRepository) UpdateMeetingSection(ctx context.Context, section *MeetingRecordSection) error {
	result, err := r.conn.ExecContext(
		ctx,
		`UPDATE meeting_record_sections
		 SET content = ?
		 WHERE id = ? AND meeting_id = ?`,
		nullableStr(section.Content),
		section.ID,
		section.MeetingID,
	)
	if err != nil {
		return fmt.Errorf("update meeting section: %w", err)
	}
	return assertRowsAffected(result, "update meeting section", section.ID)
}

func (r *meetingRepository) UpdateMeetingSummary(
	ctx context.Context,
	meetingID string,
	summary string,
	updatedAt time.Time,
) error {
	result, err := r.conn.ExecContext(
		ctx,
		`UPDATE meeting_records
		 SET summary = ?, updated_at = ?
		 WHERE id = ?`,
		nullableStr(summary),
		updatedAt.UTC().Format(sortableTimestampLayout),
		meetingID,
	)
	if err != nil {
		return fmt.Errorf("update meeting summary: %w", err)
	}
	return assertRowsAffected(result, "update meeting summary", meetingID)
}

func (r *meetingRepository) ListCarryOverActions(
	ctx context.Context,
	personID string,
	meetingID string,
	meetingDate string,
) ([]*ActionItem, error) {
	threshold, err := time.Parse(meetingDateLayout, meetingDate)
	if err != nil {
		return nil, fmt.Errorf("list carry-over actions: invalid meeting date %q", meetingDate)
	}

	rows, err := r.conn.QueryContext(
		ctx,
		`SELECT ai.id, ai.person_id, p.name, ai.description, ai.owner_kind,
		        COALESCE(ai.owner_person_id, ''), COALESCE(owner.name, ''),
		        ai.status, COALESCE(ai.due_date, ''), COALESCE(ai.source_type, ''),
		        COALESCE(ai.source_id, ''), ai.completed_at, ai.created_at, ai.updated_at
		 FROM action_items ai
		 INNER JOIN persons p ON p.id = ai.person_id
		 LEFT JOIN persons owner ON owner.id = ai.owner_person_id
		 WHERE ai.person_id = ?
		   AND ai.status = 'open'
		   AND (
		     ai.source_id = (
		       SELECT prev.id
		       FROM meeting_records prev
		       WHERE prev.person_id = ?
		         AND (
		           prev.meeting_date < ?
		           OR (prev.meeting_date = ? AND prev.id != ?)
		         )
		       ORDER BY prev.meeting_date DESC, prev.created_at DESC, prev.id DESC
		       LIMIT 1
		     )
		     OR (ai.source_id IS NULL AND ai.created_at < ?)
		   )
		 ORDER BY ai.created_at ASC, ai.id ASC`,
		personID,
		personID,
		meetingDate,
		meetingDate,
		meetingID,
		threshold.UTC().Format(sortableTimestampLayout),
	)
	if err != nil {
		return nil, fmt.Errorf("list carry-over actions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var actions []*ActionItem
	for rows.Next() {
		action, err := scanAction(rows)
		if err != nil {
			return nil, fmt.Errorf("list carry-over actions: %w", err)
		}
		actions = append(actions, action)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list carry-over action rows: %w", err)
	}
	return actions, nil
}

func (r *meetingRepository) LinkNoteToMeeting(ctx context.Context, noteID string, meetingID string) error {
	if _, err := r.conn.ExecContext(
		ctx,
		`INSERT OR IGNORE INTO note_meetings (note_id, meeting_id) VALUES (?, ?)`,
		noteID,
		meetingID,
	); err != nil {
		return fmt.Errorf("link note to meeting: %w", err)
	}
	return nil
}

func (r *meetingRepository) ListLinkedNotes(ctx context.Context, meetingID string) ([]*Note, error) {
	rows, err := r.conn.QueryContext(
		ctx,
		`SELECT n.id, n.content, COALESCE(n.category, ''), n.visibility, n.created_at, n.updated_at
		 FROM notes n
		 INNER JOIN note_meetings nm ON nm.note_id = n.id
		 WHERE nm.meeting_id = ?
		 ORDER BY n.created_at DESC, n.id DESC`,
		meetingID,
	)
	if err != nil {
		return nil, fmt.Errorf("list linked notes: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var notes []*Note
	for rows.Next() {
		note, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list linked notes rows: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close linked notes rows: %w", err)
	}
	for _, note := range notes {
		if err := loadMeetingNoteMetadata(ctx, r.conn, note); err != nil {
			return nil, err
		}
	}
	return notes, nil
}

func scanMeetingRecord(scanner interface {
	Scan(dest ...any) error
}) (*MeetingRecord, error) {
	meeting := &MeetingRecord{}
	var snapshotJSON string
	var createdAt string
	var updatedAt string

	if err := scanner.Scan(
		&meeting.ID,
		&meeting.PersonID,
		&meeting.PersonName,
		&meeting.TemplateName,
		&snapshotJSON,
		&meeting.Summary,
		&meeting.MeetingDate,
		&createdAt,
		&updatedAt,
	); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(snapshotJSON), &meeting.TemplateSnapshot); err != nil {
		return nil, fmt.Errorf("parse meeting template snapshot: %w", err)
	}

	var err error
	meeting.CreatedAt, err = time.Parse(sortableTimestampLayout, createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse meeting_records.created_at: %w", err)
	}
	meeting.UpdatedAt, err = time.Parse(sortableTimestampLayout, updatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse meeting_records.updated_at: %w", err)
	}
	return meeting, nil
}

func scanMeetingRecordSection(scanner interface {
	Scan(dest ...any) error
}) (*MeetingRecordSection, error) {
	section := &MeetingRecordSection{}
	if err := scanner.Scan(
		&section.ID,
		&section.MeetingID,
		&section.SectionName,
		&section.Content,
		&section.SortOrder,
	); err != nil {
		return nil, fmt.Errorf("scan meeting section: %w", err)
	}
	return section, nil
}

func loadMeetingNoteMetadata(ctx context.Context, conn *sql.DB, note *Note) error {
	labels, err := listNoteLabels(ctx, conn, note.ID)
	if err != nil {
		return err
	}
	references, err := listNoteReferences(ctx, conn, note.ID)
	if err != nil {
		return err
	}
	note.Labels = labels
	note.References = references
	return nil
}

func assertRowsAffected(result sql.Result, op string, id string) error {
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s rows affected: %w", op, err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("%s: no rows updated for id %s", op, id)
	}
	return nil
}
