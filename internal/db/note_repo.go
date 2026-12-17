package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Note represents a note with its related labels and reference URLs.
type Note struct {
	ID         string
	PersonID   string
	PersonName string
	Content    string
	Category   string
	Visibility string
	Labels     []string
	References []string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// NoteRepository defines data access for person-linked notes.
type NoteRepository interface {
	InsertPersonNote(ctx context.Context, note *Note, personID string) error
	InsertInitiativeNote(ctx context.Context, note *Note, initiativeID string, personIDs []string) error
	ListNotesByPerson(ctx context.Context, personID string) ([]*Note, error)
	GetNote(ctx context.Context, noteID string) (*Note, error)
	ResolveNoteID(ctx context.Context, prefix string) (string, error)
	SearchNotes(ctx context.Context, params NoteSearchParams) ([]*Note, error)
}

// NoteSearchParams contains optional conjunctive filters for note search.
type NoteSearchParams struct {
	Query      string
	PersonID   string
	Label      string
	Category   string
	Visibility string
	From       time.Time
	To         time.Time
}

type noteRepository struct {
	conn *sql.DB
}

// NewNoteRepository returns a SQLite-backed NoteRepository.
func NewNoteRepository(conn *sql.DB) NoteRepository {
	return &noteRepository{conn: conn}
}

// InsertPersonNote inserts a note, its person link, labels, and references in one transaction.
func (r *noteRepository) InsertPersonNote(ctx context.Context, note *Note, personID string) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin insert note tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := insertNoteRow(ctx, tx, note); err != nil {
		return err
	}
	if err := linkNoteToPerson(ctx, tx, note.ID, personID); err != nil {
		return err
	}
	if err := insertNoteLabels(ctx, tx, note.ID, note.Labels); err != nil {
		return err
	}
	if err := insertNoteReferences(ctx, tx, note.ID, note.References); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit insert note tx: %w", err)
	}
	return nil
}

// InsertInitiativeNote inserts a note, links it to an initiative, and links it
// to each supplied person in one transaction.
func (r *noteRepository) InsertInitiativeNote(
	ctx context.Context, note *Note, initiativeID string, personIDs []string,
) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin insert initiative note tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := insertNoteRow(ctx, tx, note); err != nil {
		return err
	}
	if err := linkNoteToInitiative(ctx, tx, note.ID, initiativeID); err != nil {
		return err
	}
	for _, personID := range personIDs {
		if err := linkNoteToPerson(ctx, tx, note.ID, personID); err != nil {
			return err
		}
	}
	if err := insertNoteLabels(ctx, tx, note.ID, note.Labels); err != nil {
		return err
	}
	if err := insertNoteReferences(ctx, tx, note.ID, note.References); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit insert initiative note tx: %w", err)
	}
	return nil
}

// ListNotesByPerson returns newest-first notes for the given person.
func (r *noteRepository) ListNotesByPerson(ctx context.Context, personID string) ([]*Note, error) {
	const query = `
		SELECT n.id, n.content, COALESCE(n.category, ''), n.visibility, n.created_at, n.updated_at
		FROM notes n
		INNER JOIN note_persons np ON np.note_id = n.id
		WHERE np.person_id = ?
		ORDER BY n.created_at DESC, n.id DESC`

	rows, err := r.conn.QueryContext(ctx, query, personID)
	if err != nil {
		return nil, fmt.Errorf("list notes by person: %w", err)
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
		return nil, fmt.Errorf("list notes by person rows: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close list notes rows: %w", err)
	}
	for _, note := range notes {
		if err := r.loadNoteMetadata(ctx, note); err != nil {
			return nil, err
		}
	}
	return notes, nil
}

// GetNote returns a note by id, or nil if it does not exist.
func (r *noteRepository) GetNote(ctx context.Context, noteID string) (*Note, error) {
	const query = `
		SELECT n.id, COALESCE(p.id, ''), COALESCE(p.name, ''), n.content,
		       COALESCE(n.category, ''), n.visibility, n.created_at, n.updated_at
		FROM notes n
		LEFT JOIN note_persons np ON np.note_id = n.id
		LEFT JOIN persons p ON p.id = np.person_id
		WHERE n.id = ?
		ORDER BY p.name
		LIMIT 1`

	row := r.conn.QueryRowContext(ctx, query, noteID)
	note, err := scanSearchNote(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := r.loadNoteMetadata(ctx, note); err != nil {
		return nil, err
	}
	return note, nil
}

// ResolveNoteID resolves a full note id from a unique prefix.
func (r *noteRepository) ResolveNoteID(ctx context.Context, prefix string) (string, error) {
	fullID, err := resolveIDByPrefix(ctx, r.conn, "notes", prefix)
	if err != nil {
		return "", fmt.Errorf("resolve note id: %w", err)
	}
	return fullID, nil
}

// SearchNotes returns reverse-chronological notes filtered by the provided params.
func (r *noteRepository) SearchNotes(ctx context.Context, params NoteSearchParams) ([]*Note, error) {
	query, args := buildNoteSearchQuery(params)
	rows, err := r.conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search notes: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var notes []*Note
	for rows.Next() {
		note, err := scanSearchNote(rows)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("search notes rows: %w", err)
	}
	for _, note := range notes {
		if err := r.loadNoteMetadata(ctx, note); err != nil {
			return nil, err
		}
	}
	return notes, nil
}

func (r *noteRepository) loadNoteMetadata(ctx context.Context, note *Note) error {
	labels, err := listNoteLabels(ctx, r.conn, note.ID)
	if err != nil {
		return err
	}
	references, err := listNoteReferences(ctx, r.conn, note.ID)
	if err != nil {
		return err
	}
	note.Labels = labels
	note.References = references
	return nil
}

func buildNoteSearchQuery(params NoteSearchParams) (string, []any) {
	clauses := []string{}
	args := []any{}
	builder := strings.Builder{}
	builder.WriteString(`
		SELECT n.id, p.id, p.name, n.content, COALESCE(n.category, ''), n.visibility, n.created_at, n.updated_at
		FROM notes n
		INNER JOIN note_persons np ON np.note_id = n.id
		INNER JOIN persons p ON p.id = np.person_id`)
	if params.Query != "" {
		builder.WriteString(`
		INNER JOIN notes_fts fts ON fts.note_id = n.id`)
		clauses = append(clauses, "notes_fts MATCH ?")
		args = append(args, formatFTSQuery(params.Query))
	}
	appendNoteSearchFilters(&clauses, &args, params)
	if len(clauses) > 0 {
		builder.WriteString("\n\t\tWHERE ")
		builder.WriteString(strings.Join(clauses, "\n\t\t  AND "))
	}
	builder.WriteString("\n\t\tORDER BY n.created_at DESC, n.id DESC")
	return builder.String(), args
}

func appendNoteSearchFilters(clauses *[]string, args *[]any, params NoteSearchParams) {
	if params.PersonID != "" {
		*clauses = append(*clauses, "np.person_id = ?")
		*args = append(*args, params.PersonID)
	}
	if !params.From.IsZero() {
		*clauses = append(*clauses, "n.created_at >= ?")
		*args = append(*args, params.From.UTC().Format(sortableTimestampLayout))
	}
	if !params.To.IsZero() {
		*clauses = append(*clauses, "n.created_at <= ?")
		*args = append(*args, params.To.UTC().Format(sortableTimestampLayout))
	}
	if params.Category != "" {
		*clauses = append(*clauses, "COALESCE(n.category, '') = ?")
		*args = append(*args, params.Category)
	}
	if params.Visibility != "" {
		*clauses = append(*clauses, "n.visibility = ?")
		*args = append(*args, params.Visibility)
	}
	if params.Label != "" {
		*clauses = append(*clauses,
			`EXISTS (
				SELECT 1
				FROM note_labels nl
				WHERE nl.note_id = n.id AND nl.label = ?
			)`)
		*args = append(*args, params.Label)
	}
}

func insertNoteRow(ctx context.Context, tx *sql.Tx, note *Note) error {
	const query = `
		INSERT INTO notes (id, content, category, visibility, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`

	_, err := tx.ExecContext(ctx, query,
		note.ID,
		note.Content,
		nullableStr(note.Category),
		note.Visibility,
		note.CreatedAt.UTC().Format(sortableTimestampLayout),
		note.UpdatedAt.UTC().Format(sortableTimestampLayout),
	)
	if err != nil {
		return fmt.Errorf("insert note: %w", err)
	}
	return nil
}

func linkNoteToPerson(ctx context.Context, tx *sql.Tx, noteID, personID string) error {
	const query = `INSERT INTO note_persons (note_id, person_id) VALUES (?, ?)`
	_, err := tx.ExecContext(ctx, query, noteID, personID)
	if err != nil {
		return fmt.Errorf("link note to person: %w", err)
	}
	return nil
}

func linkNoteToInitiative(ctx context.Context, tx *sql.Tx, noteID, initiativeID string) error {
	const query = `INSERT INTO note_initiatives (note_id, initiative_id) VALUES (?, ?)`
	_, err := tx.ExecContext(ctx, query, noteID, initiativeID)
	if err != nil {
		return fmt.Errorf("link note to initiative: %w", err)
	}
	return nil
}

func insertNoteLabels(ctx context.Context, tx *sql.Tx, noteID string, labels []string) error {
	const query = `INSERT INTO note_labels (note_id, label) VALUES (?, ?)`
	for _, label := range labels {
		_, err := tx.ExecContext(ctx, query, noteID, label)
		if err != nil {
			return fmt.Errorf("insert note label: %w", err)
		}
	}
	return nil
}

func insertNoteReferences(ctx context.Context, tx *sql.Tx, noteID string, refs []string) error {
	const query = `INSERT INTO note_references (id, note_id, url, title) VALUES (?, ?, ?, NULL)`
	for _, ref := range refs {
		_, err := tx.ExecContext(ctx, query, uuid.New().String(), noteID, ref)
		if err != nil {
			return fmt.Errorf("insert note reference: %w", err)
		}
	}
	return nil
}

func listNoteLabels(ctx context.Context, queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, noteID string) ([]string, error) {
	const query = `
		SELECT label
		FROM note_labels
		WHERE note_id = ?
		ORDER BY rowid`

	rows, err := queryer.QueryContext(ctx, query, noteID)
	if err != nil {
		return nil, fmt.Errorf("list note labels: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var labels []string
	for rows.Next() {
		var label string
		if err := rows.Scan(&label); err != nil {
			return nil, fmt.Errorf("scan note label: %w", err)
		}
		labels = append(labels, label)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list note labels rows: %w", err)
	}
	return labels, nil
}

func listNoteReferences(ctx context.Context, queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, noteID string) ([]string, error) {
	const query = `
		SELECT url
		FROM note_references
		WHERE note_id = ?
		ORDER BY rowid`

	rows, err := queryer.QueryContext(ctx, query, noteID)
	if err != nil {
		return nil, fmt.Errorf("list note references: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var refs []string
	for rows.Next() {
		var ref string
		if err := rows.Scan(&ref); err != nil {
			return nil, fmt.Errorf("scan note reference: %w", err)
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list note references rows: %w", err)
	}
	return refs, nil
}

func scanSearchNote(scanner interface {
	Scan(dest ...any) error
}) (*Note, error) {
	note := &Note{}
	var createdAt string
	var updatedAt string
	err := scanner.Scan(
		&note.ID,
		&note.PersonID,
		&note.PersonName,
		&note.Content,
		&note.Category,
		&note.Visibility,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := parseNoteTimes(note, createdAt, updatedAt); err != nil {
		return nil, err
	}
	return note, nil
}

func scanNote(scanner interface {
	Scan(dest ...any) error
}) (*Note, error) {
	note := &Note{}
	var createdAt string
	var updatedAt string
	err := scanner.Scan(&note.ID, &note.Content, &note.Category, &note.Visibility, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	if err := parseNoteTimes(note, createdAt, updatedAt); err != nil {
		return nil, err
	}
	return note, nil
}

func parseNoteTimes(note *Note, createdAt string, updatedAt string) error {
	var parseErr error
	note.CreatedAt, parseErr = time.Parse(sortableTimestampLayout, createdAt)
	if parseErr != nil {
		return fmt.Errorf("parse notes.created_at: %w", parseErr)
	}
	note.UpdatedAt, parseErr = time.Parse(sortableTimestampLayout, updatedAt)
	if parseErr != nil {
		return fmt.Errorf("parse notes.updated_at: %w", parseErr)
	}
	return nil
}

func formatFTSQuery(raw string) string {
	terms := strings.Fields(strings.TrimSpace(raw))
	if len(terms) == 0 {
		return ""
	}
	quoted := make([]string, 0, len(terms))
	for _, term := range terms {
		quoted = append(quoted, `"`+strings.ReplaceAll(term, `"`, `""`)+`"`)
	}
	return strings.Join(quoted, " ")
}
