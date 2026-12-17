package core

import "time"

// BirthdayView is the public birthday snapshot used by read DTOs.
type BirthdayView struct {
	Month int  `json:"month"`
	Day   int  `json:"day"`
	Year  *int `json:"year,omitempty"`
}

// PersonRecordView is the public person snapshot used by read DTOs.
type PersonRecordView struct {
	ID                 string     `json:"id"`
	Name               string     `json:"name"`
	Role               string     `json:"role,omitempty"`
	Level              string     `json:"level,omitempty"`
	Relationship       string     `json:"relationship"`
	StartDate          string     `json:"start_date,omitempty"`
	Status             string     `json:"status"`
	NextMeetingAt      *time.Time `json:"next_meeting_at,omitempty"`
	MeetingCadenceDays *int       `json:"meeting_cadence_days,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// PersonHistoryEntry is one person-history row in a stable JSON shape.
type PersonHistoryEntry struct {
	ID        string    `json:"id"`
	PersonID  string    `json:"person_id"`
	Field     string    `json:"field"`
	OldValue  string    `json:"old_value"`
	NewValue  string    `json:"new_value"`
	ChangedAt time.Time `json:"changed_at"`
}

// PersonalContextGroup groups context values under a shared key.
type PersonalContextGroup struct {
	Key    string   `json:"key"`
	Values []string `json:"values"`
}

// PersonalContextProfile contains the typed and plain personal context values.
type PersonalContextProfile struct {
	Birthday *BirthdayView          `json:"birthday,omitempty"`
	Entries  []PersonalContextGroup `json:"entries"`
}

// IsEmpty reports whether the profile has any recorded data.
func (p *PersonalContextProfile) IsEmpty() bool {
	return p == nil || (p.Birthday == nil && len(p.Entries) == 0)
}

// PersonContextView is the resolved person plus their grouped context.
type PersonContextView struct {
	Person          *PersonRecordView       `json:"person"`
	PersonalContext *PersonalContextProfile `json:"personal_context,omitempty"`
}

// PersonView contains a person and their history rows.
type PersonView struct {
	Person          *PersonRecordView       `json:"person"`
	History         []*PersonHistoryEntry   `json:"history"`
	PersonalContext *PersonalContextProfile `json:"personal_context,omitempty"`
	RecentNotes     []*NoteRecordView       `json:"recent_notes,omitempty"`
}

// PersonProfileView is the web-facing person summary for Task 5.
type PersonProfileView struct {
	Person            *PersonRecordView       `json:"person"`
	PersonalContext   *PersonalContextProfile `json:"personal_context,omitempty"`
	OpenGoalsCount    int                     `json:"open_goals_count"`
	OpenActionsCount  int                     `json:"open_actions_count"`
	RecentNotesCount  int                     `json:"recent_notes_count"`
	DaysSinceLastNote int                     `json:"days_since_last_note,omitempty"`
	LastMeetingDate   string                  `json:"last_meeting_date,omitempty"`
	ActiveInitiatives []*InitiativeRecordView `json:"active_initiatives,omitempty"`
	Onboarding        *OnboardingProgressView `json:"onboarding,omitempty"`
}

// GoalRecordView is a goal snapshot with stable JSON tags.
type GoalRecordView struct {
	ID          string     `json:"id"`
	PersonID    string     `json:"person_id"`
	PersonName  string     `json:"person_name"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	Status      string     `json:"status"`
	DueDate     string     `json:"due_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// GoalView contains one goal plus its due state.
type GoalView struct {
	Goal     *GoalRecordView `json:"goal"`
	DueState DueState        `json:"due_state"`
}

// GoalEntry is a goal annotated with its due state.
type GoalEntry = GoalView

// GoalListView is the list response for a single person.
type GoalListView struct {
	Person *PersonRecordView `json:"person"`
	Goals  []GoalEntry       `json:"goals"`
}

// ActionRecordView is an action snapshot with stable JSON tags.
type ActionRecordView struct {
	ID              string     `json:"id"`
	PersonID        string     `json:"person_id"`
	PersonName      string     `json:"person_name"`
	Description     string     `json:"description"`
	OwnerKind       string     `json:"owner_kind"`
	OwnerPersonID   string     `json:"owner_person_id,omitempty"`
	OwnerPersonName string     `json:"owner_person_name,omitempty"`
	Status          string     `json:"status"`
	DueDate         string     `json:"due_date,omitempty"`
	SourceType      string     `json:"source_type,omitempty"`
	SourceID        string     `json:"source_id,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
}

// ActionView contains one action plus its urgency.
type ActionView struct {
	Action  *ActionRecordView `json:"action"`
	Urgency ActionUrgency     `json:"urgency"`
}

// ActionEntry is an action annotated with its urgency.
type ActionEntry = ActionView

// ActionDashboard groups open actions by urgency.
type ActionDashboard struct {
	Groups []ActionUrgencyGroup `json:"groups"`
	Total  int                  `json:"total_open"`
}

// ActionUrgencyGroup groups actions by urgency.
type ActionUrgencyGroup struct {
	Urgency ActionUrgency `json:"urgency"`
	Actions []ActionEntry `json:"actions"`
}

// ActionByPersonDashboard groups open actions by person.
type ActionByPersonDashboard struct {
	Groups []ActionPersonGroup `json:"groups"`
	Total  int                 `json:"total_open"`
}

// ActionPersonGroup groups open actions for one person.
type ActionPersonGroup struct {
	PersonID   string        `json:"person_id"`
	PersonName string        `json:"person_name"`
	Actions    []ActionEntry `json:"actions"`
}

// PersonActionList is one person plus their open actions.
type PersonActionList struct {
	Person  *PersonRecordView `json:"person"`
	Actions []ActionEntry     `json:"actions"`
}

// NoteRecordView is a note snapshot with stable JSON tags.
type NoteRecordView struct {
	ID         string    `json:"id"`
	PersonID   string    `json:"person_id,omitempty"`
	PersonName string    `json:"person_name,omitempty"`
	Content    string    `json:"content"`
	Category   string    `json:"category,omitempty"`
	Visibility string    `json:"visibility"`
	Labels     []string  `json:"labels"`
	References []string  `json:"references"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// NoteView contains a single note.
type NoteView struct {
	Note *NoteRecordView `json:"note"`
}

// PersonNotesView is a person plus their newest-first notes.
type PersonNotesView struct {
	Person *PersonRecordView `json:"person"`
	Notes  []*NoteRecordView `json:"notes"`
}

// MeetingTemplateSnapshotSectionView is one section from a meeting template snapshot.
type MeetingTemplateSnapshotSectionView struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	SortOrder   int    `json:"sort_order"`
}

// MeetingSectionView is one saved meeting section.
type MeetingSectionView struct {
	ID          string `json:"id"`
	MeetingID   string `json:"meeting_id"`
	SectionName string `json:"section_name"`
	Content     string `json:"content"`
	SortOrder   int    `json:"sort_order"`
}

// MeetingHistoryEntry is a meeting snapshot used by list and detail views.
type MeetingHistoryEntry struct {
	ID               string                               `json:"id"`
	PersonID         string                               `json:"person_id"`
	PersonName       string                               `json:"person_name"`
	TemplateName     string                               `json:"template_name"`
	Summary          string                               `json:"summary,omitempty"`
	MeetingDate      string                               `json:"meeting_date"`
	CreatedAt        time.Time                            `json:"created_at"`
	UpdatedAt        time.Time                            `json:"updated_at"`
	HasSummary       bool                                 `json:"has_summary"`
	TemplateSnapshot []MeetingTemplateSnapshotSectionView `json:"template_snapshot"`
}

// MeetingListView contains a person and their meetings.
type MeetingListView struct {
	Person   *PersonRecordView      `json:"person"`
	Meetings []*MeetingHistoryEntry `json:"meetings"`
}

// MeetingView contains a meeting plus its related sections and links.
type MeetingView struct {
	Meeting          *MeetingHistoryEntry  `json:"meeting"`
	Sections         []*MeetingSectionView `json:"sections"`
	LinkedNotes      []*NoteRecordView     `json:"linked_notes"`
	CarryOverActions []ActionEntry         `json:"carry_over_actions"`
}

// InitiativeRecordView is an initiative snapshot with stable JSON tags.
type InitiativeRecordView struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Status      string    `json:"status"`
	StartDate   string    `json:"start_date,omitempty"`
	EndDate     string    `json:"end_date,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// InitiativeView contains an initiative and its linked persons.
type InitiativeView struct {
	Initiative *InitiativeRecordView `json:"initiative"`
	Persons    []*PersonRecordView   `json:"persons"`
}

// InitiativeGroup groups initiatives by status for display.
type InitiativeGroup struct {
	Status      string                  `json:"status"`
	Initiatives []*InitiativeRecordView `json:"initiatives"`
}

// AgendaItemView is a topic snapshot with stable JSON tags.
type AgendaItemView struct {
	ID         string    `json:"id"`
	PersonID   string    `json:"person_id"`
	PersonName string    `json:"person_name"`
	Content    string    `json:"content"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// BirthdayReminder describes an upcoming birthday prompt.
type BirthdayReminder struct {
	Month     int `json:"month"`
	Day       int `json:"day"`
	DaysUntil int `json:"days_until"`
}

// OnboardingMilestoneView is one milestone in an onboarding plan snapshot.
type OnboardingMilestoneView struct {
	ID            string     `json:"id"`
	PlanID        string     `json:"plan_id"`
	Title         string     `json:"title"`
	Description   string     `json:"description,omitempty"`
	Category      string     `json:"category"`
	ExpectedDate  string     `json:"expected_date"`
	Status        string     `json:"status"`
	SortOrder     int        `json:"sort_order"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	LinkedNoteIDs []string   `json:"linked_note_ids,omitempty"`
}

// OnboardingPlanRecordView is the resolved active onboarding plan for one person.
type OnboardingPlanRecordView struct {
	ID           string                     `json:"id"`
	PersonID     string                     `json:"person_id"`
	PersonName   string                     `json:"person_name"`
	TemplateID   string                     `json:"template_id"`
	TemplateName string                     `json:"template_name"`
	Status       string                     `json:"status"`
	CreatedAt    time.Time                  `json:"created_at"`
	Milestones   []*OnboardingMilestoneView `json:"milestones"`
}

// OnboardingPlanView is the resolved active onboarding plan for one person.
type OnboardingPlanView struct {
	Person              *PersonRecordView         `json:"person"`
	Plan                *OnboardingPlanRecordView `json:"plan"`
	CompletedMilestones int                       `json:"completed_milestones"`
	PendingMilestones   int                       `json:"pending_milestones"`
}

// OnboardingProgressView describes one active plan grouped by time horizon.
type OnboardingProgressView struct {
	TemplateName        string                     `json:"template_name"`
	CompletedMilestones int                        `json:"completed_milestones"`
	PendingMilestones   int                        `json:"pending_milestones"`
	Overdue             []*OnboardingMilestoneView `json:"overdue"`
	Current             []*OnboardingMilestoneView `json:"current"`
	Upcoming            []*OnboardingMilestoneView `json:"upcoming"`
}

// PrepMeetingSummary contains the most recent meeting summary, if any.
type PrepMeetingSummary struct {
	Date    string `json:"date"`
	Summary string `json:"summary"`
}

// PrepNoteGap marks a long gap since the latest note.
type PrepNoteGap struct {
	HasNotes          bool `json:"has_notes"`
	DaysSinceLastNote int  `json:"days_since_last_note,omitempty"`
}

// PrepOnboardingSummary captures the active onboarding progress shown in prep output.
type PrepOnboardingSummary = OnboardingProgressView

// PrepSection is the ordered section key used by prep summaries.
type PrepSection string

const (
	PrepSectionPersonalContext PrepSection = "personal_context"
	PrepSectionTopics          PrepSection = "topics"
	PrepSectionLastMeeting     PrepSection = "last_meeting"
	PrepSectionCommitments     PrepSection = "commitments"
	PrepSectionGoals           PrepSection = "goals"
	PrepSectionMyGoals         PrepSection = "my_goals"
	PrepSectionGrowth          PrepSection = "growth"
	PrepSectionOnboarding      PrepSection = "onboarding"
	PrepSectionActions         PrepSection = "actions"
	PrepSectionInitiatives     PrepSection = "initiatives"
	PrepSectionMyNotes         PrepSection = "my_recent_notes"
	PrepSectionRecentNotes     PrepSection = "recent_notes"
	PrepSectionNoteGap         PrepSection = "note_gap"
)

// PrepView is the assembled report-prep view for one person.
type PrepView struct {
	Person           *PersonRecordView       `json:"person"`
	Relationship     string                  `json:"relationship"`
	Sections         []PrepSection           `json:"sections"`
	Commitments      []ActionEntry           `json:"commitments,omitempty"`
	Goals            []GoalEntry             `json:"goals,omitempty"`
	MyGoals          []GoalEntry             `json:"my_goals,omitempty"`
	Growth           *GrowthProfileView      `json:"growth,omitempty"`
	Actions          []ActionEntry           `json:"actions,omitempty"`
	Initiatives      []*InitiativeRecordView `json:"initiatives,omitempty"`
	BirthdayReminder *BirthdayReminder       `json:"birthday_reminder,omitempty"`
	PersonalContext  *PersonalContextProfile `json:"personal_context,omitempty"`
	MyRecentNotes    []*NoteRecordView       `json:"my_recent_notes,omitempty"`
	RecentNotes      []*NoteRecordView       `json:"recent_notes,omitempty"`
	RecentNotesSince time.Time               `json:"recent_notes_since,omitempty"`
	LastMeeting      *PrepMeetingSummary     `json:"last_meeting,omitempty"`
	Topics           []*AgendaItemView       `json:"topics,omitempty"`
	NoteGap          *PrepNoteGap            `json:"note_gap,omitempty"`
	Onboarding       *PrepOnboardingSummary  `json:"onboarding,omitempty"`
}

// PrepSummary is retained as a compatibility alias for existing prep call sites.
type PrepSummary = PrepView

// StatusNoteGap records the note-gap metric for the status dashboard.
type StatusNoteGap struct {
	DaysSinceLastNote int `json:"days_since_last_note"`
}

// StatusUrgency classifies the dashboard urgency bucket.
type StatusUrgency string

const (
	StatusUrgencyNeedsAttention StatusUrgency = "needs_attention"
	StatusUrgencyUpcoming       StatusUrgency = "upcoming"
	StatusUrgencyOnTrack        StatusUrgency = "on_track"
	StatusUrgencyNotScheduled   StatusUrgency = "not_scheduled"
)

// StatusSelfSummary is the self section of the status dashboard.
type StatusSelfSummary struct {
	Person         *PersonRecordView `json:"person"`
	Goals          []GoalEntry       `json:"goals"`
	OverdueActions []ActionEntry     `json:"overdue_actions"`
	Urgency        StatusUrgency     `json:"urgency"`
}

// StatusPersonSummary is one tracked person on the status dashboard.
type StatusPersonSummary struct {
	Person                      *PersonRecordView `json:"person"`
	Relationship                string            `json:"relationship"`
	OverdueNextMeeting          bool              `json:"overdue_next_meeting"`
	OverdueOnboardingMilestones int               `json:"overdue_onboarding_milestones"`
	OverdueGoals                int               `json:"overdue_goals"`
	ApproachingGoals            int               `json:"approaching_goals"`
	OverdueActions              int               `json:"overdue_actions"`
	ApproachingActions          int               `json:"approaching_actions"`
	OverdueCommitments          int               `json:"overdue_commitments"`
	ApproachingCommitments      int               `json:"approaching_commitments"`
	BirthdayReminder            *BirthdayReminder `json:"birthday_reminder,omitempty"`
	NoteGap                     *StatusNoteGap    `json:"note_gap,omitempty"`
	Urgency                     StatusUrgency     `json:"urgency"`
}

// StatusRelationshipGroup groups people by relationship.
type StatusRelationshipGroup struct {
	Relationship string                `json:"relationship"`
	People       []StatusPersonSummary `json:"people"`
}

// StatusUrgencyGroup groups people by urgency bucket.
type StatusUrgencyGroup struct {
	Bucket StatusUrgency         `json:"bucket"`
	People []StatusPersonSummary `json:"people"`
}

// StatusView is the assembled dashboard view.
type StatusView struct {
	GeneratedAt        time.Time                 `json:"generated_at"`
	Self               *StatusSelfSummary        `json:"self"`
	RelationshipGroups []StatusRelationshipGroup `json:"relationship_groups"`
	UrgencyGroups      []StatusUrgencyGroup      `json:"urgency_groups"`
}

// GrowthAssessmentView is one growth assessment with stable JSON tags.
type GrowthAssessmentView struct {
	ID          string    `json:"id"`
	PersonID    string    `json:"person_id"`
	DimensionID string    `json:"dimension_id"`
	Rating      int       `json:"rating"`
	Note        string    `json:"note,omitempty"`
	AssessedAt  time.Time `json:"assessed_at"`
}

// GrowthDimensionHistoryView groups growth assessments by dimension.
type GrowthDimensionHistoryView struct {
	DimensionID string                  `json:"dimension_id"`
	Assessments []*GrowthAssessmentView `json:"assessments"`
}

// GrowthProfileView is the assembled growth profile for a person.
type GrowthProfileView struct {
	PersonID string                       `json:"person_id"`
	Latest   []*GrowthAssessmentView      `json:"latest"`
	History  []GrowthDimensionHistoryView `json:"history"`
}

// GrowSectionKey is the stable JSON key for each GROW section.
type GrowSectionKey string

const (
	GrowSectionGoal    GrowSectionKey = "goal"
	GrowSectionReality GrowSectionKey = "reality"
	GrowSectionOptions GrowSectionKey = "options"
	GrowSectionWill    GrowSectionKey = "will"
)

// GrowDocument is the read-only coaching document for one person.
type GrowDocument struct {
	Person   *PersonRecordView `json:"person"`
	Sections []GrowSection     `json:"sections"`
}

// GrowSection is one ordered GROW section.
type GrowSection struct {
	Key     GrowSectionKey      `json:"key"`
	Title   string              `json:"title"`
	Prompt  string              `json:"prompt"`
	Goal    *GrowGoalSection    `json:"goal,omitempty"`
	Reality *GrowRealitySection `json:"reality,omitempty"`
	Will    *GrowWillSection    `json:"will,omitempty"`
}

// GrowGoalSection contains the live data hooks for the Goal section.
type GrowGoalSection struct {
	Goals             []GoalEntry             `json:"goals"`
	GrowthAssessments []*GrowthAssessmentView `json:"growth_assessments"`
}

// GrowRealitySection contains the live data hooks for the Reality section.
type GrowRealitySection struct {
	RecentNotes    []*NoteRecordView       `json:"recent_notes"`
	Initiatives    []*InitiativeRecordView `json:"initiatives"`
	OverdueActions []ActionEntry           `json:"overdue_actions"`
	Onboarding     *OnboardingProgressView `json:"onboarding,omitempty"`
}

// GrowWillSection contains commitment-oriented live data for the Will section.
type GrowWillSection struct {
	OpenActions []ActionEntry           `json:"open_actions"`
	Onboarding  *OnboardingProgressView `json:"onboarding,omitempty"`
}
