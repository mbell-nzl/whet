package db

// careerTemplate returns the career meeting template with GROW sections per TRD-SEED-001
// and PRD-GR-006 question prompts in descriptions.
func careerTemplate() meetingTemplateData {
	return meetingTemplateData{
		name: "career",
		sections: []templateSection{
			{name: "Career Aspirations Check-in"},
			{
				name: "Goal \u2014 What do you want to achieve?",
				description: "What do you want to achieve? " +
					"What would success look like? " +
					"How will you know when you've reached it? " +
					"How does this connect to your longer-term growth? " +
					"What's the timeframe?",
			},
			{
				name: "Reality \u2014 Where are you now?",
				description: "Where are you now in relation to this goal? " +
					"What have you already tried? " +
					"What's working well? " +
					"What's getting in the way? " +
					"On a scale of 1\u201310, how would you rate your current progress?",
			},
			{
				name: "Options \u2014 What could you do?",
				description: "What could you do? " +
					"What else? " +
					"What would you do if there were no constraints? " +
					"Who could help you with this? " +
					"What has worked for you in similar situations before? " +
					"What's the simplest next step?",
			},
			{
				name: "Will \u2014 What will you commit to?",
				description: "What will you commit to doing? " +
					"When will you do it? " +
					"How will I know it's done? " +
					"What support do you need from me? " +
					"What might get in the way, and how will you handle it?",
			},
			{name: "Growth Dimensions Review"},
			{name: "Action Items & Commitments"},
		},
	}
}

// first11Template returns the first-1:1 meeting template per TRD-SEED-001.
// Section descriptions capture the guidance text in parentheticals.
func first11Template() meetingTemplateData {
	return meetingTemplateData{
		name: "first-1:1",
		sections: []templateSection{
			{name: "About You", description: "Background & Interests"},
			{name: "Working Style", description: "How do you prefer to work?"},
			{
				name:        "Feedback Preferences",
				description: "How do you like to receive feedback? (format, frequency, timing)",
			},
			{
				name:        "Recognition Preferences",
				description: "Public or private? What kind of recognition matters to you?",
			},
			{
				name:        "Signals",
				description: "How will I know when you're stressed, frustrated, or disengaged?",
			},
			{name: "Expectations of Me", description: "What do you need from your manager?"},
			{
				name:        "Career Snapshot",
				description: "Where are you heading? What are your goals for the next 3\u201312 months?",
			},
			{name: "Anything Else"},
		},
	}
}
