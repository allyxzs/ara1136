package main

import "fmt"

// Educational vision guide. It never diagnoses or prescribes: it maps
// reported symptom codes to an urgency level and plain-language topics,
// always escalating when in doubt.

var knownSymptoms = map[string]bool{
	"sudden_loss": true, "curtain": true, "double_vision": true,
	"flashes_floaters": true, "eye_pain": true, "redness": true,
	"light_sensitivity": true, "gradual_blur": true, "dryness": true,
	"screen_headache": true,
}

// canonical topic order for deterministic output
var topicOrder = []string{"myopia", "hyperopia", "astigmatism", "presbyopia", "dry_eye", "rule_202020", "warning_signs"}

type GuideInput struct {
	Symptoms     []string `json:"symptoms"`
	DurationDays int      `json:"duration_days"`
}

type GuideResult struct {
	Agent           string   `json:"agent"`
	Date            string   `json:"date"`
	Symptoms        []string `json:"symptoms"`
	DurationDays    int      `json:"duration_days"`
	Urgency         string   `json:"urgency"` // emergency|urgent_soon|book_exam|self_care_routine
	UrgencyRank     int      `json:"urgency_rank"`
	Reasons         []string `json:"reasons"`    // translatable codes
	NextSteps       []string `json:"next_steps"` // translatable codes
	Topics          []string `json:"topics"`     // translatable codes
	EducationalOnly bool     `json:"educational_only"`
}

var urgencyByRank = []string{"self_care_routine", "book_exam", "urgent_soon", "emergency"}

func stepsFor(rank int) []string {
	switch rank {
	case 3:
		return []string{"step_seek_emergency_now", "step_do_not_drive", "step_note_onset"}
	case 2:
		return []string{"step_contact_today", "step_avoid_rubbing", "step_bring_list", "step_return_if_worse"}
	case 1:
		return []string{"step_book_exam", "step_note_changes", "step_bring_glasses", "step_return_if_worse"}
	default:
		return []string{"step_rest_202020", "step_blink_humidify", "step_routine_exam", "step_return_if_worse"}
	}
}

// Guide applies the escalation rules. DurationDays 0 means "started today
// or unknown", which escalates blur instead of reassuring.
func Guide(in GuideInput) (GuideResult, error) {
	if in.DurationDays < 0 || in.DurationDays > 3650 {
		return GuideResult{}, fmt.Errorf("duration_days out of range")
	}
	has := map[string]bool{}
	symptoms := []string{}
	for _, s := range in.Symptoms {
		if !knownSymptoms[s] {
			return GuideResult{}, fmt.Errorf("unknown symptom code: %s", s)
		}
		if !has[s] {
			has[s] = true
			symptoms = append(symptoms, s)
		}
	}
	rank := 0
	reasons := []string{}
	raise := func(r int, reason string) {
		if r > rank {
			rank = r
		}
		reasons = append(reasons, reason)
	}
	// Emergency: sudden loss, curtain/shadow, new double vision.
	if has["sudden_loss"] {
		raise(3, "reason_sudden_loss")
	}
	if has["curtain"] {
		raise(3, "reason_curtain")
	}
	if has["double_vision"] {
		raise(3, "reason_double_vision")
	}
	// Same-day urgent: new flashes/floaters, eye pain, light sensitivity,
	// redness combined with pain or light sensitivity.
	if has["flashes_floaters"] {
		raise(2, "reason_flashes_floaters")
	}
	if has["eye_pain"] {
		raise(2, "reason_eye_pain")
	}
	if has["light_sensitivity"] {
		raise(2, "reason_light_sensitivity")
	}
	if has["redness"] && (has["eye_pain"] || has["light_sensitivity"]) {
		raise(2, "reason_redness_combo")
	} else if has["redness"] {
		raise(1, "reason_redness")
	}
	// Blur: recent onset escalates; truly gradual blur books an exam.
	if has["gradual_blur"] {
		if in.DurationDays <= 2 {
			raise(2, "reason_recent_blur")
		} else {
			raise(1, "reason_gradual_blur")
		}
	}
	// Mild symptoms: self-care, unless persistent for over a month.
	mild := false
	if has["dryness"] {
		mild = true
		reasons = append(reasons, "reason_dryness")
	}
	if has["screen_headache"] {
		mild = true
		reasons = append(reasons, "reason_screen_headache")
	}
	if mild && in.DurationDays > 30 && rank < 1 {
		rank = 1
		reasons = append(reasons, "reason_persistent_mild")
	}
	if len(symptoms) == 0 {
		reasons = append(reasons, "reason_no_symptoms")
	}

	topicSet := map[string]bool{"warning_signs": true}
	if has["gradual_blur"] || has["screen_headache"] {
		topicSet["astigmatism"] = true
		topicSet["presbyopia"] = true
	}
	if has["gradual_blur"] {
		topicSet["myopia"] = true
		topicSet["hyperopia"] = true
	}
	if has["dryness"] {
		topicSet["dry_eye"] = true
	}
	if has["dryness"] || has["screen_headache"] || len(symptoms) == 0 {
		topicSet["rule_202020"] = true
	}
	if len(symptoms) == 0 {
		for _, t := range topicOrder {
			topicSet[t] = true
		}
	}
	topics := []string{}
	for _, t := range topicOrder {
		if topicSet[t] {
			topics = append(topics, t)
		}
	}
	return GuideResult{
		Agent: "ara1136", Date: "2026-12-17", Symptoms: symptoms,
		DurationDays: in.DurationDays, Urgency: urgencyByRank[rank],
		UrgencyRank: rank, Reasons: reasons, NextSteps: stepsFor(rank),
		Topics: topics, EducationalOnly: true,
	}, nil
}

// DemoInput is fixed and deterministic: new flashes/floaters plus recent
// blur, which must escalate to same-day urgent care.
func DemoInput() GuideInput {
	return GuideInput{Symptoms: []string{"flashes_floaters", "gradual_blur"}, DurationDays: 2}
}
