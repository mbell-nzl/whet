package cli

import (
	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
)

func testPersonRecordView(person *db.Person) *core.PersonRecordView {
	if person == nil {
		return nil
	}
	return &core.PersonRecordView{
		ID:                 person.ID,
		Name:               person.Name,
		Role:               person.Role,
		Level:              person.Level,
		Relationship:       person.Relationship,
		StartDate:          person.StartDate,
		Status:             person.Status,
		NextMeetingAt:      person.NextMeetingAt,
		MeetingCadenceDays: person.MeetingCadenceDays,
		CreatedAt:          person.CreatedAt,
		UpdatedAt:          person.UpdatedAt,
	}
}

func testActionRecordView(action *db.ActionItem) *core.ActionRecordView {
	if action == nil {
		return nil
	}
	return &core.ActionRecordView{
		ID:              action.ID,
		PersonID:        action.PersonID,
		PersonName:      action.PersonName,
		Description:     action.Description,
		OwnerKind:       action.OwnerKind,
		OwnerPersonID:   action.OwnerPersonID,
		OwnerPersonName: action.OwnerPersonName,
		Status:          action.Status,
		DueDate:         action.DueDate,
		SourceType:      action.SourceType,
		SourceID:        action.SourceID,
		CreatedAt:       action.CreatedAt,
		UpdatedAt:       action.UpdatedAt,
		CompletedAt:     action.CompletedAt,
	}
}

func testGoalRecordView(goal *db.Goal) *core.GoalRecordView {
	if goal == nil {
		return nil
	}
	return &core.GoalRecordView{
		ID:          goal.ID,
		PersonID:    goal.PersonID,
		PersonName:  goal.PersonName,
		Title:       goal.Title,
		Description: goal.Description,
		Status:      goal.Status,
		DueDate:     goal.DueDate,
		CreatedAt:   goal.CreatedAt,
		UpdatedAt:   goal.UpdatedAt,
		CompletedAt: goal.CompletedAt,
	}
}

func testNoteRecordView(note *db.Note) *core.NoteRecordView {
	if note == nil {
		return nil
	}
	return &core.NoteRecordView{
		ID:         note.ID,
		PersonID:   note.PersonID,
		PersonName: note.PersonName,
		Content:    note.Content,
		Category:   note.Category,
		Visibility: note.Visibility,
		Labels:     append([]string(nil), note.Labels...),
		References: append([]string(nil), note.References...),
		CreatedAt:  note.CreatedAt,
		UpdatedAt:  note.UpdatedAt,
	}
}

func testNoteRecordViews(notes []*db.Note) []*core.NoteRecordView {
	views := make([]*core.NoteRecordView, 0, len(notes))
	for _, note := range notes {
		views = append(views, testNoteRecordView(note))
	}
	return views
}

func testMeetingHistoryEntry(meeting *db.MeetingRecord) *core.MeetingHistoryEntry {
	if meeting == nil {
		return nil
	}
	snapshot := make([]core.MeetingTemplateSnapshotSectionView, 0, len(meeting.TemplateSnapshot))
	for _, section := range meeting.TemplateSnapshot {
		snapshot = append(snapshot, core.MeetingTemplateSnapshotSectionView{
			Name:        section.Name,
			Description: section.Description,
			SortOrder:   section.SortOrder,
		})
	}
	return &core.MeetingHistoryEntry{
		ID:               meeting.ID,
		PersonID:         meeting.PersonID,
		PersonName:       meeting.PersonName,
		TemplateName:     meeting.TemplateName,
		Summary:          meeting.Summary,
		MeetingDate:      meeting.MeetingDate,
		CreatedAt:        meeting.CreatedAt,
		UpdatedAt:        meeting.UpdatedAt,
		HasSummary:       meeting.Summary != "",
		TemplateSnapshot: snapshot,
	}
}

func testGrowthAssessmentView(assessment *db.GrowthAssessment) *core.GrowthAssessmentView {
	if assessment == nil {
		return nil
	}
	return &core.GrowthAssessmentView{
		ID:          assessment.ID,
		PersonID:    assessment.PersonID,
		DimensionID: assessment.DimensionID,
		Rating:      assessment.Rating,
		Note:        assessment.Note,
		AssessedAt:  assessment.AssessedAt,
	}
}

func testGrowthProfileView(profile *db.GrowthProfile) *core.GrowthProfileView {
	if profile == nil {
		return nil
	}
	latest := make([]*core.GrowthAssessmentView, 0, len(profile.Latest))
	for _, assessment := range profile.Latest {
		latest = append(latest, testGrowthAssessmentView(assessment))
	}
	history := make([]core.GrowthDimensionHistoryView, 0, len(profile.History))
	for _, dimension := range profile.History {
		assessments := make([]*core.GrowthAssessmentView, 0, len(dimension.Assessments))
		for _, assessment := range dimension.Assessments {
			assessments = append(assessments, testGrowthAssessmentView(assessment))
		}
		history = append(history, core.GrowthDimensionHistoryView{
			DimensionID: dimension.DimensionID,
			Assessments: assessments,
		})
	}
	return &core.GrowthProfileView{
		PersonID: profile.PersonID,
		Latest:   latest,
		History:  history,
	}
}

func testInitiativeRecordView(initiative *db.Initiative) *core.InitiativeRecordView {
	if initiative == nil {
		return nil
	}
	return &core.InitiativeRecordView{
		ID:          initiative.ID,
		Title:       initiative.Title,
		Description: initiative.Description,
		Status:      initiative.Status,
		StartDate:   initiative.StartDate,
		EndDate:     initiative.EndDate,
		CreatedAt:   initiative.CreatedAt,
		UpdatedAt:   initiative.UpdatedAt,
	}
}

func testOnboardingMilestoneView(milestone *db.OnboardingMilestone) *core.OnboardingMilestoneView {
	if milestone == nil {
		return nil
	}
	return &core.OnboardingMilestoneView{
		ID:            milestone.ID,
		PlanID:        milestone.PlanID,
		Title:         milestone.Title,
		Description:   milestone.Description,
		Category:      milestone.Category,
		ExpectedDate:  milestone.ExpectedDate,
		Status:        milestone.Status,
		SortOrder:     milestone.SortOrder,
		CompletedAt:   milestone.CompletedAt,
		LinkedNoteIDs: append([]string(nil), milestone.LinkedNoteIDs...),
	}
}

func testOnboardingPlanRecordView(plan *db.OnboardingPlan) *core.OnboardingPlanRecordView {
	if plan == nil {
		return nil
	}
	milestones := make([]*core.OnboardingMilestoneView, 0, len(plan.Milestones))
	for _, milestone := range plan.Milestones {
		milestones = append(milestones, testOnboardingMilestoneView(milestone))
	}
	return &core.OnboardingPlanRecordView{
		ID:           plan.ID,
		PersonID:     plan.PersonID,
		PersonName:   plan.PersonName,
		TemplateID:   plan.TemplateID,
		TemplateName: plan.TemplateName,
		Status:       plan.Status,
		CreatedAt:    plan.CreatedAt,
		Milestones:   milestones,
	}
}
