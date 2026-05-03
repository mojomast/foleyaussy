package foleya

import (
	"encoding/json"
	"strings"
	"testing"
)

func sampleRequest() SceneRequest {
	return SceneRequest{
		Title:           "Cozy kitchen memory",
		DurationSeconds: 75,
		Location:        "old kitchen",
		Mood:            "cozy quiet",
		ActionBeats: []string{
			"walk across wood floor",
			"paper recipe card turns",
			"mug set down on table",
			"coat sleeve movement",
		},
		AvailableObjects: []string{"paper", "mug", "keys", "towel"},
		RecordingDevice:  "phone",
	}
}

func TestPlanSceneIncludesRequiredLayerTypes(t *testing.T) {
	sheet := NewPlanner(nil).PlanScene(sampleRequest())
	if sheet.Scene.Layers.Keynote == "" {
		t.Fatal("expected keynote layer")
	}
	if len(sheet.Scene.Layers.Foreground) == 0 {
		t.Fatal("expected foreground cues")
	}
	foundSilence := false
	for _, cue := range sheet.Scene.Cues {
		if cue.CueType == CueSilence {
			foundSilence = true
		}
	}
	if !foundSilence {
		t.Fatal("expected intentional silence cue")
	}
}

func TestClassifiesFootstepClothPropAndAmbience(t *testing.T) {
	cases := map[string]CueType{
		"run on gravel path":      CueFootstep,
		"shirt sleeve rustles":    CueCloth,
		"keys drop on metal tray": CueProp,
		"rain in city street":     CueAmbience,
	}
	for beat, want := range cases {
		got, _ := classifyBeat(beat)
		if got != want {
			t.Fatalf("%q classified as %s, want %s", beat, got, want)
		}
	}
}

func TestHouseholdSubstitutionsPreferAvailableObjects(t *testing.T) {
	subs := substitutionsFor(CueProp, "paper page turn", []string{"paper"})
	if len(subs) == 0 {
		t.Fatal("expected substitutions")
	}
	if !strings.Contains(subs[0].HouseholdObject, "paper") || subs[0].BelievabilityScore < 90 {
		t.Fatalf("expected available paper boost, got %#v", subs[0])
	}
}

func TestSafetyNotesIncludeDangerousPracticeBlock(t *testing.T) {
	sheet := NewPlanner(nil).PlanScene(sampleRequest())
	joined := strings.Join(sheet.Scene.SafetyNotes, " ")
	if !strings.Contains(joined, "Never break glass") {
		t.Fatalf("missing dangerous practice safety note: %s", joined)
	}
}

func TestMaskingDensityWarning(t *testing.T) {
	req := sampleRequest()
	req.DurationSeconds = 20
	req.ActionBeats = []string{"paper tap", "spoon tap", "mug drop", "keys clink", "door latch"}
	sheet := NewPlanner(nil).PlanScene(req)
	found := false
	for _, w := range sheet.Scene.Warnings {
		if w.Code == "masking_density" || w.Code == "busy_scene" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected density warning, got %#v", sheet.Scene.Warnings)
	}
}

func TestJSONExportIsValid(t *testing.T) {
	sheet := NewPlanner(nil).PlanScene(sampleRequest())
	data, err := sheet.ToJSON()
	if err != nil {
		t.Fatal(err)
	}
	var decoded CueSheet
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Scene.Title != sampleRequest().Title {
		t.Fatalf("bad decoded title %q", decoded.Scene.Title)
	}
}

func TestCSVExportHasTimelineRows(t *testing.T) {
	sheet := NewPlanner(nil).PlanScene(sampleRequest())
	csvText, err := sheet.ToCSV()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(csvText, "sync_seconds,layer,cue_type") {
		t.Fatal(csvText)
	}
	if !strings.Contains(csvText, "foreground_foley") {
		t.Fatal(csvText)
	}
}

func TestCueCardsArePrintable(t *testing.T) {
	sheet := NewPlanner(nil).PlanScene(sampleRequest())
	cards := sheet.CueCards()
	if len(cards) != len(sheet.Scene.Cues) {
		t.Fatalf("cards %d cues %d", len(cards), len(sheet.Scene.Cues))
	}
	if !strings.Contains(cards[0], "Try:") {
		t.Fatalf("unexpected card: %s", cards[0])
	}
}

func TestDefaultSceneWhenNoBeats(t *testing.T) {
	sheet := NewPlanner(nil).PlanScene(SceneRequest{Title: "Empty", Location: "classroom", Mood: "tense"})
	if sheet.Scene.DurationSeconds != 60 {
		t.Fatalf("expected default duration, got %d", sheet.Scene.DurationSeconds)
	}
	if len(sheet.Scene.Cues) < 3 {
		t.Fatalf("expected generated cues, got %d", len(sheet.Scene.Cues))
	}
}

func TestDeliberateSilenceDoesNotAddRestCue(t *testing.T) {
	req := sampleRequest()
	req.DeliberateSilence = true
	sheet := NewPlanner(nil).PlanScene(req)
	for _, cue := range sheet.Scene.Cues {
		if cue.CueType == CueSilence {
			t.Fatal("did not expect generated silence cue")
		}
	}
}

func TestLayerMapSelectsSoundmark(t *testing.T) {
	sheet := NewPlanner(nil).PlanScene(sampleRequest())
	if sheet.Scene.Layers.Soundmark == "" {
		t.Fatal("expected a soundmark")
	}
	if !strings.Contains(sheet.Scene.Layers.Contrast, "contrast") {
		t.Fatalf("unexpected contrast: %s", sheet.Scene.Layers.Contrast)
	}
}

func TestTakeLogAndChecklistSkipSilence(t *testing.T) {
	sheet := NewPlanner(nil).PlanScene(sampleRequest())
	for _, item := range sheet.Checklist {
		if strings.Contains(item, string(CueSilence)) {
			t.Fatalf("checklist includes silence: %s", item)
		}
	}
	for _, log := range sheet.TakeLog {
		if log.Rating != "untested" || log.TakeNumber != 1 {
			t.Fatalf("bad take log: %#v", log)
		}
	}
}
