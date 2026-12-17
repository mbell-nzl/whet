package core

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
)

func birthdayViewFromDB(birthday *db.Birthday) *BirthdayView {
	if birthday == nil {
		return nil
	}
	view := &BirthdayView{
		Month: birthday.Month,
		Day:   birthday.Day,
	}
	if birthday.Year != nil {
		year := *birthday.Year
		view.Year = &year
	}
	return view
}

func personRecordViewFromDB(person *db.Person) *PersonRecordView {
	if person == nil {
		return nil
	}
	view := &PersonRecordView{
		ID:                 person.ID,
		Name:               person.Name,
		Role:               person.Role,
		Level:              person.Level,
		Relationship:       person.Relationship,
		StartDate:          person.StartDate,
		Status:             person.Status,
		CreatedAt:          person.CreatedAt,
		UpdatedAt:          person.UpdatedAt,
		NextMeetingAt:      person.NextMeetingAt,
		MeetingCadenceDays: person.MeetingCadenceDays,
	}
	return view
}

func personHistoryEntryFromDB(entry *db.PersonHistory) *PersonHistoryEntry {
	if entry == nil {
		return nil
	}
	return &PersonHistoryEntry{
		ID:        entry.ID,
		PersonID:  entry.PersonID,
		Field:     entry.Field,
		OldValue:  entry.OldValue,
		NewValue:  entry.NewValue,
		ChangedAt: entry.ChangedAt,
	}
}

func personalContextProfileFromDB(
	entries []*db.PersonalContextEntry,
	birthday *db.Birthday,
) *PersonalContextProfile {
	grouped := make(map[string][]string)
	for _, entry := range entries {
		grouped[entry.Key] = append(grouped[entry.Key], entry.Value)
	}
	keys := make([]string, 0, len(grouped))
	for key := range grouped {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	profile := &PersonalContextProfile{Birthday: birthdayViewFromDB(birthday)}
	for _, key := range keys {
		profile.Entries = append(profile.Entries, PersonalContextGroup{
			Key:    key,
			Values: grouped[key],
		})
	}
	return profile
}

func goalRecordViewFromDB(goal *db.Goal) *GoalRecordView {
	if goal == nil {
		return nil
	}
	return &GoalRecordView{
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

func goalEntryFromDB(goal *db.Goal, dueState DueState) GoalEntry {
	return GoalEntry{
		Goal:     goalRecordViewFromDB(goal),
		DueState: dueState,
	}
}

func actionRecordViewFromDB(action *db.ActionItem) *ActionRecordView {
	if action == nil {
		return nil
	}
	return &ActionRecordView{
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

func actionEntryFromDB(action *db.ActionItem, urgency ActionUrgency) ActionEntry {
	return ActionEntry{
		Action:  actionRecordViewFromDB(action),
		Urgency: urgency,
	}
}

func noteRecordViewFromDB(note *db.Note) *NoteRecordView {
	if note == nil {
		return nil
	}
	labels := append([]string(nil), note.Labels...)
	references := append([]string(nil), note.References...)
	return &NoteRecordView{
		ID:         note.ID,
		PersonID:   note.PersonID,
		PersonName: note.PersonName,
		Content:    note.Content,
		Category:   note.Category,
		Visibility: note.Visibility,
		Labels:     labels,
		References: references,
		CreatedAt:  note.CreatedAt,
		UpdatedAt:  note.UpdatedAt,
	}
}

func noteRecordViewsFromDB(notes []*db.Note) []*NoteRecordView {
	views := make([]*NoteRecordView, 0, len(notes))
	for _, note := range notes {
		views = append(views, noteRecordViewFromDB(note))
	}
	return views
}

func meetingTemplateSnapshotSectionViewFromDB(
	section db.MeetingTemplateSnapshotSection,
) MeetingTemplateSnapshotSectionView {
	return MeetingTemplateSnapshotSectionView{
		Name:        section.Name,
		Description: section.Description,
		SortOrder:   section.SortOrder,
	}
}

func meetingSectionViewFromDB(section *db.MeetingRecordSection) *MeetingSectionView {
	if section == nil {
		return nil
	}
	return &MeetingSectionView{
		ID:          section.ID,
		MeetingID:   section.MeetingID,
		SectionName: section.SectionName,
		Content:     section.Content,
		SortOrder:   section.SortOrder,
	}
}

func meetingSectionViewsFromDB(sections []*db.MeetingRecordSection) []*MeetingSectionView {
	views := make([]*MeetingSectionView, 0, len(sections))
	for _, section := range sections {
		views = append(views, meetingSectionViewFromDB(section))
	}
	return views
}

func meetingHistoryEntryFromDB(meeting *db.MeetingRecord) *MeetingHistoryEntry {
	if meeting == nil {
		return nil
	}
	snapshot := make([]MeetingTemplateSnapshotSectionView, 0, len(meeting.TemplateSnapshot))
	for _, section := range meeting.TemplateSnapshot {
		snapshot = append(snapshot, meetingTemplateSnapshotSectionViewFromDB(section))
	}
	return &MeetingHistoryEntry{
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

func meetingHistoryEntriesFromDB(meetings []*db.MeetingRecord) []*MeetingHistoryEntry {
	views := make([]*MeetingHistoryEntry, 0, len(meetings))
	for _, meeting := range meetings {
		views = append(views, meetingHistoryEntryFromDB(meeting))
	}
	return views
}

func initiativeRecordViewFromDB(initiative *db.Initiative) *InitiativeRecordView {
	if initiative == nil {
		return nil
	}
	return &InitiativeRecordView{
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

func initiativeRecordViewsFromDB(initiatives []*db.Initiative) []*InitiativeRecordView {
	views := make([]*InitiativeRecordView, 0, len(initiatives))
	for _, initiative := range initiatives {
		views = append(views, initiativeRecordViewFromDB(initiative))
	}
	return views
}

func initiativeGroupFromDB(status string, initiatives []*db.Initiative) InitiativeGroup {
	views := make([]*InitiativeRecordView, 0, len(initiatives))
	for _, initiative := range initiatives {
		views = append(views, initiativeRecordViewFromDB(initiative))
	}
	return InitiativeGroup{Status: status, Initiatives: views}
}

func agendaItemViewFromDB(item *db.AgendaItem) *AgendaItemView {
	if item == nil {
		return nil
	}
	return &AgendaItemView{
		ID:         item.ID,
		PersonID:   item.PersonID,
		PersonName: item.PersonName,
		Content:    item.Content,
		Status:     item.Status,
		CreatedAt:  item.CreatedAt,
		UpdatedAt:  item.UpdatedAt,
	}
}

func agendaItemViewsFromDB(items []*db.AgendaItem) []*AgendaItemView {
	views := make([]*AgendaItemView, 0, len(items))
	for _, item := range items {
		views = append(views, agendaItemViewFromDB(item))
	}
	return views
}

func onboardingMilestoneViewFromDB(milestone *db.OnboardingMilestone) *OnboardingMilestoneView {
	if milestone == nil {
		return nil
	}
	linkedNoteIDs := append([]string(nil), milestone.LinkedNoteIDs...)
	completedAt := milestone.CompletedAt
	return &OnboardingMilestoneView{
		ID:            milestone.ID,
		PlanID:        milestone.PlanID,
		Title:         milestone.Title,
		Description:   milestone.Description,
		Category:      milestone.Category,
		ExpectedDate:  milestone.ExpectedDate,
		Status:        milestone.Status,
		SortOrder:     milestone.SortOrder,
		CompletedAt:   completedAt,
		LinkedNoteIDs: linkedNoteIDs,
	}
}

func onboardingPlanRecordViewFromDB(plan *db.OnboardingPlan) *OnboardingPlanRecordView {
	if plan == nil {
		return nil
	}
	milestones := make([]*OnboardingMilestoneView, 0, len(plan.Milestones))
	for _, milestone := range plan.Milestones {
		milestones = append(milestones, onboardingMilestoneViewFromDB(milestone))
	}
	return &OnboardingPlanRecordView{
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

func classifyOnboardingMilestoneFromExpectedDate(
	expectedDate string,
	now time.Time,
) (onboardingMilestoneBucket, error) {
	parsed, err := time.Parse(goalDateLayout, strings.TrimSpace(expectedDate))
	if err != nil {
		return "", fmt.Errorf("parse onboarding milestone expected date: %w", err)
	}
	today := startOfDay(now)
	expectedDay := startOfDay(parsed)
	switch {
	case expectedDay.Before(today):
		return onboardingMilestoneOverdue, nil
	case expectedDay.After(today.AddDate(0, 0, 7)):
		return onboardingMilestoneUpcoming, nil
	default:
		return onboardingMilestoneCurrent, nil
	}
}

func growthAssessmentViewFromDB(assessment *db.GrowthAssessment) *GrowthAssessmentView {
	if assessment == nil {
		return nil
	}
	return &GrowthAssessmentView{
		ID:          assessment.ID,
		PersonID:    assessment.PersonID,
		DimensionID: assessment.DimensionID,
		Rating:      assessment.Rating,
		Note:        assessment.Note,
		AssessedAt:  assessment.AssessedAt,
	}
}

func growthDimensionHistoryViewFromDB(history db.DimensionHistory) GrowthDimensionHistoryView {
	assessments := make([]*GrowthAssessmentView, 0, len(history.Assessments))
	for _, assessment := range history.Assessments {
		assessments = append(assessments, growthAssessmentViewFromDB(assessment))
	}
	return GrowthDimensionHistoryView{
		DimensionID: history.DimensionID,
		Assessments: assessments,
	}
}

func growthProfileViewFromDB(profile *db.GrowthProfile) *GrowthProfileView {
	if profile == nil {
		return nil
	}
	latest := make([]*GrowthAssessmentView, 0, len(profile.Latest))
	for _, assessment := range profile.Latest {
		latest = append(latest, growthAssessmentViewFromDB(assessment))
	}
	history := make([]GrowthDimensionHistoryView, 0, len(profile.History))
	for _, entry := range profile.History {
		history = append(history, growthDimensionHistoryViewFromDB(entry))
	}
	return &GrowthProfileView{
		PersonID: profile.PersonID,
		Latest:   latest,
		History:  history,
	}
}
