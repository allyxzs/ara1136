package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func urgencyOf(t *testing.T, in GuideInput) GuideResult {
	t.Helper()
	res, err := Guide(in)
	if err != nil {
		t.Fatalf("%+v: %v", in, err)
	}
	return res
}

func TestEmergencySymptoms(t *testing.T) {
	for _, s := range []string{"sudden_loss", "curtain", "double_vision"} {
		if r := urgencyOf(t, GuideInput{[]string{s}, 0}); r.Urgency != "emergency" || r.UrgencyRank != 3 {
			t.Errorf("%s: %s", s, r.Urgency)
		}
	}
	// emergency wins over mild symptoms in the same report
	r := urgencyOf(t, GuideInput{[]string{"dryness", "curtain"}, 30})
	if r.Urgency != "emergency" || r.NextSteps[0] != "step_seek_emergency_now" {
		t.Fatalf("%+v", r)
	}
}

func TestUrgentSameDay(t *testing.T) {
	cases := []GuideInput{
		{[]string{"flashes_floaters"}, 1},
		{[]string{"eye_pain"}, 1},
		{[]string{"light_sensitivity"}, 1},
		{[]string{"redness", "eye_pain"}, 1},
		{[]string{"redness", "light_sensitivity"}, 1},
		{[]string{"gradual_blur"}, 0}, // recent/unknown onset escalates
		{[]string{"gradual_blur"}, 2},
	}
	for _, in := range cases {
		if r := urgencyOf(t, in); r.Urgency != "urgent_soon" {
			t.Errorf("%+v: %s", in, r.Urgency)
		}
	}
}

func TestBookExamAndSelfCare(t *testing.T) {
	if r := urgencyOf(t, GuideInput{[]string{"gradual_blur"}, 90}); r.Urgency != "book_exam" {
		t.Fatal(r.Urgency)
	}
	if r := urgencyOf(t, GuideInput{[]string{"redness"}, 3}); r.Urgency != "book_exam" {
		t.Fatal(r.Urgency)
	}
	if r := urgencyOf(t, GuideInput{[]string{"dryness", "screen_headache"}, 14}); r.Urgency != "self_care_routine" {
		t.Fatal(r.Urgency)
	}
	// persistent mild symptoms escalate to a booked exam
	if r := urgencyOf(t, GuideInput{[]string{"dryness"}, 45}); r.Urgency != "book_exam" {
		t.Fatal(r.Urgency)
	}
	if r := urgencyOf(t, GuideInput{nil, 0}); r.Urgency != "self_care_routine" || len(r.Topics) != 7 {
		t.Fatalf("%+v", r)
	}
}

func TestDemoIsUrgentSoon(t *testing.T) {
	r := urgencyOf(t, DemoInput())
	if r.Urgency != "urgent_soon" || !r.EducationalOnly || r.Date != "2026-12-17" {
		t.Fatalf("%+v", r)
	}
	if len(r.Reasons) != 2 || len(r.NextSteps) == 0 || len(r.Topics) == 0 {
		t.Fatalf("%+v", r)
	}
}

func TestGuideValidationAndDedup(t *testing.T) {
	if _, err := Guide(GuideInput{[]string{"itchy"}, 1}); err == nil {
		t.Fatal("unknown symptom should fail")
	}
	if _, err := Guide(GuideInput{[]string{"dryness"}, -1}); err == nil {
		t.Fatal("negative duration should fail")
	}
	r := urgencyOf(t, GuideInput{[]string{"dryness", "dryness"}, 3})
	if len(r.Symptoms) != 1 {
		t.Fatalf("dedup: %+v", r.Symptoms)
	}
}

func TestTopicsRelevant(t *testing.T) {
	r := urgencyOf(t, GuideInput{[]string{"dryness"}, 3})
	joined := strings.Join(r.Topics, ",")
	for _, want := range []string{"dry_eye", "rule_202020", "warning_signs"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing topic %s in %s", want, joined)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(), ChartSVG()
	if a != b || !strings.Contains(a, "emergency") || !strings.Contains(a, "self_care_routine") {
		t.Fatal("chart")
	}
}

func dictKeys(t *testing.T, lang string) map[string]bool {
	t.Helper()
	start := strings.Index(pageHTML, "\n"+lang+":{")
	if start < 0 {
		t.Fatalf("dictionary %s not found", lang)
	}
	rest := pageHTML[start:]
	end := strings.Index(rest, "},\n")
	if lang == "es" {
		end = strings.Index(rest, "}};")
	}
	if end < 0 {
		t.Fatalf("dictionary %s not terminated", lang)
	}
	keys := map[string]bool{}
	for _, m := range regexp.MustCompile(`([a-z0-9_]+):"`).FindAllStringSubmatch(rest[:end], -1) {
		keys[m[1]] = true
	}
	return keys
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"localStorage", "ara1136-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "document.documentElement.lang"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	en, pt, es := dictKeys(t, "en"), dictKeys(t, "pt"), dictKeys(t, "es")
	if len(en) < 80 {
		t.Fatalf("only %d en keys", len(en))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Errorf("key %s missing in pt/es", k)
		}
	}
	if len(pt) != len(en) || len(es) != len(en) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
	for _, k := range []string{"title", "sym_sudden_loss", "urg_emergency", "reason_curtain", "step_seek_emergency_now", "topic_myopia_b", "topic_rule_202020_t", "limits"} {
		if !en[k] {
			t.Errorf("missing key %s", k)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"assets/demo.gif", "assets/print.png", "assets/grafico.svg", "11360"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
		// each README links the other two languages
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if other != f && !strings.Contains(string(raw), "("+other+")") {
				t.Errorf("%s missing link to %s", f, other)
			}
		}
	}
}
