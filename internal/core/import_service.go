package core

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mbell-nzl/whet/internal/db"
)

const importSortableLayout = "2006-01-02T15:04:05.000000000Z07:00"

// ImportConflictMode controls how the importer handles rows that already exist.
type ImportConflictMode string

const (
	// ImportConflictSkip keeps existing rows and records the import row as skipped.
	ImportConflictSkip ImportConflictMode = "skip"
	// ImportConflictOverwrite updates existing rows with the imported payload.
	ImportConflictOverwrite ImportConflictMode = "overwrite"
)

// ImportParams configures conflict handling and dry-run behavior for an import.
type ImportParams struct {
	ConflictMode ImportConflictMode
	DryRun       bool
}

// EntityImportCount tracks the insert, skip, and update totals for one entity.
type EntityImportCount struct {
	Inserted int `json:"inserted"`
	Skipped  int `json:"skipped"`
	Updated  int `json:"updated"`
}

// ImportSummary reports the overall outcome of one JSON import attempt.
type ImportSummary struct {
	Version      int                          `json:"version"`
	DryRun       bool                         `json:"dry_run"`
	ConflictMode string                       `json:"conflict"`
	Counts       map[string]EntityImportCount `json:"counts"`
	Warnings     []string                     `json:"warnings"`
}

// ImportService loads a backup payload into the local database.
type ImportService struct{ repo db.ImportRepository }

type importState struct {
	persons    map[string]string
	notes      map[string]struct{}
	inits      map[string]struct{}
	mtpls      map[string]struct{}
	meetings   map[string]struct{}
	dims       map[string]struct{}
	otpls      map[string]struct{}
	plans      map[string]struct{}
	notePeople map[string][]string
}

// NewImportService creates an ImportService backed by an import repository.
func NewImportService(repo db.ImportRepository) *ImportService { return &ImportService{repo: repo} }

// Import parses, validates, and applies a full backup payload to the database.
func (s *ImportService) Import(ctx context.Context, raw []byte, params ImportParams) (*ImportSummary, error) {
	mode, err := normalizeImportMode(params.ConflictMode)
	if err != nil {
		return nil, err
	}
	data, err := parseImportData(raw)
	if err != nil {
		return nil, err
	}
	if err := validateImportData(data); err != nil {
		return nil, err
	}
	summary := &ImportSummary{
		Version:      data.Version,
		DryRun:       params.DryRun,
		ConflictMode: string(mode),
		Counts:       map[string]EntityImportCount{},
	}
	state := &importState{
		persons:    map[string]string{},
		notes:      map[string]struct{}{},
		inits:      map[string]struct{}{},
		mtpls:      map[string]struct{}{},
		meetings:   map[string]struct{}{},
		dims:       map[string]struct{}{},
		otpls:      map[string]struct{}{},
		plans:      map[string]struct{}{},
		notePeople: indexNotePeople(data.NotePersons),
	}
	if params.DryRun {
		return summary, s.run(ctx, s.repo, data, mode, summary, state, true)
	}
	if err := s.repo.WithTx(ctx, func(txRepo db.ImportRepository) error {
		return s.run(ctx, txRepo, data, mode, summary, state, false)
	}); err != nil {
		return nil, err
	}
	return summary, nil
}

func (s *ImportService) run(
	ctx context.Context,
	repo db.ImportRepository,
	data *FullExportData,
	mode ImportConflictMode,
	summary *ImportSummary,
	st *importState,
	dryRun bool,
) error {
	if err := s.importPeople(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	if err := s.importCoreRows(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	if err := s.importWorkRows(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	if err := s.importMeetingRows(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	if err := s.importGrowthRows(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	return s.importOnboardingRows(ctx, repo, data, mode, summary, st, dryRun)
}

func parseImportData(raw []byte) (*FullExportData, error) {
	data := &FullExportData{}
	if err := json.Unmarshal(raw, data); err != nil {
		return nil, fmt.Errorf("parse import json: %w", err)
	}
	return data, nil
}

func normalizeImportMode(mode ImportConflictMode) (ImportConflictMode, error) {
	if strings.TrimSpace(string(mode)) == "" {
		return ImportConflictSkip, nil
	}
	if mode != ImportConflictSkip && mode != ImportConflictOverwrite {
		return "", fmt.Errorf("invalid --conflict %q: use skip or overwrite", mode)
	}
	return mode, nil
}
