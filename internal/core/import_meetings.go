package core

import (
	"context"
	"fmt"

	"github.com/mbell-nzl/whet/internal/db"
)

func (s *ImportService) importMeetingRows(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	if err := s.importMeetingTemplates(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	if err := s.importMeetingTemplateLinks(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	return s.importMeetingRecords(ctx, repo, data, mode, summary, st, dryRun)
}

func (s *ImportService) importMeetingTemplates(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.MeetingTemplates {
		if row.IsBuiltin {
			summary.warn("meeting_templates", row.ID, "built-in rows are skipped")
			continue
		}
		result, err := repo.ImportMeetingTemplate(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import meeting_templates: %w", err)
		}
		applyImportResult(summary, "meeting_templates", result)
		st.mtpls[row.ID] = struct{}{}
	}
	for _, row := range data.MeetingTemplateSections {
		templateOK, err := st.hasMeetingTemplate(ctx, repo, row.TemplateID)
		if err != nil {
			return fmt.Errorf("import meeting_template_sections: %w", err)
		}
		if !templateOK {
			summary.warn("meeting_template_sections", row.ID, "missing template "+row.TemplateID)
			continue
		}
		result, err := repo.ImportMeetingTemplateSection(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import meeting_template_sections: %w", err)
		}
		applyImportResult(summary, "meeting_template_sections", result)
	}
	return nil
}

func (s *ImportService) importMeetingTemplateLinks(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.PersonMeetingTemplate {
		personID, ok, err := st.resolvePerson(ctx, repo, row.PersonID)
		if err != nil {
			return fmt.Errorf("import person_meeting_template: %w", err)
		}
		templateOK, err := st.hasMeetingTemplate(ctx, repo, row.TemplateID)
		if err != nil {
			return fmt.Errorf("import person_meeting_template: %w", err)
		}
		if !ok || !templateOK {
			summary.warn("person_meeting_template", row.PersonID+"|"+row.TemplateID, "missing parent")
			continue
		}
		result, err := repo.ImportPersonMeetingTemplate(ctx, row, personID, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import person_meeting_template: %w", err)
		}
		applyImportResult(summary, "person_meeting_template", result)
	}
	return nil
}

func (s *ImportService) importMeetingRecords(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.MeetingRecords {
		personID, ok, err := st.resolvePerson(ctx, repo, row.PersonID)
		if err != nil {
			return fmt.Errorf("import meeting_records: %w", err)
		}
		if !ok {
			summary.warn("meeting_records", row.ID, "missing person "+row.PersonID)
			continue
		}
		result, err := repo.ImportMeetingRecord(ctx, &db.MeetingRecordImportRow{
			ID:               row.ID,
			PersonID:         personID,
			TemplateName:     row.TemplateName,
			TemplateSnapshot: string(row.TemplateSnapshot),
			Summary:          row.Summary,
			MeetingDate:      row.MeetingDate,
			CreatedAt:        row.CreatedAt,
			UpdatedAt:        row.UpdatedAt,
		}, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import meeting_records: %w", err)
		}
		applyImportResult(summary, "meeting_records", result)
		st.meetings[row.ID] = struct{}{}
	}
	for _, row := range data.MeetingRecordSections {
		meetingOK, err := st.hasMeeting(ctx, repo, row.MeetingID)
		if err != nil {
			return fmt.Errorf("import meeting_record_sections: %w", err)
		}
		if !meetingOK {
			summary.warn("meeting_record_sections", row.ID, "missing meeting "+row.MeetingID)
			continue
		}
		result, err := repo.ImportMeetingRecordSection(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import meeting_record_sections: %w", err)
		}
		applyImportResult(summary, "meeting_record_sections", result)
	}
	for _, row := range data.NoteMeetings {
		meetingOK, err := st.hasMeeting(ctx, repo, row.MeetingID)
		if err != nil {
			return fmt.Errorf("import note_meetings: %w", err)
		}
		if !st.hasNote(row.NoteID) || !meetingOK {
			summary.bump("note_meetings", "skipped")
			continue
		}
		result, err := repo.ImportNoteMeeting(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import note_meetings: %w", err)
		}
		applyImportResult(summary, "note_meetings", result)
	}
	return nil
}
