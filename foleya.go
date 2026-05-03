package foleya

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Medium identifies the kind of creative project a scene belongs to.
type Medium string

const (
	MediumHomeVideo Medium = "home_video"
	MediumPodcast   Medium = "podcast_scene"
	MediumSlideshow Medium = "slideshow"
	MediumCraft     Medium = "craft_tutorial"
	MediumClassroom Medium = "classroom_presentation"
	MediumTabletop  Medium = "tabletop_session"
	MediumTheater   Medium = "theater_rehearsal"
	MediumPostcard  Medium = "sound_postcard"
)

// Layer separates Foley and soundscape material by listening role.
type Layer string

const (
	LayerForeground  Layer = "foreground_foley"
	LayerRoomTone    Layer = "room_tone_keynote"
	LayerEnvironment Layer = "environmental_layer"
	LayerSoundmark   Layer = "soundmark"
	LayerTransition  Layer = "transition"
	LayerSilence     Layer = "silence_rest"
)

// CueType describes the instrument/family for a planned sound.
type CueType string

const (
	CueFootstep CueType = "footstep"
	CueCloth    CueType = "cloth_move"
	CueProp     CueType = "prop_material"
	CueAmbience CueType = "ambience_keynote"
	CueSilence  CueType = "intentional_silence"
)

// AttackDecay captures the perceived envelope of a sound.
type AttackDecay string

const (
	EnvelopeSnap   AttackDecay = "snap_short"
	EnvelopeThud   AttackDecay = "soft_thud"
	EnvelopeRing   AttackDecay = "ring_decay"
	EnvelopeRustle AttackDecay = "rustle_irregular"
	EnvelopeSwell  AttackDecay = "swell_fade"
	EnvelopeRest   AttackDecay = "rest"
)

// Loudness is a relative mixing intention, not a measured value.
type Loudness string

const (
	LoudnessLow    Loudness = "low"
	LoudnessMedium Loudness = "medium"
	LoudnessHigh   Loudness = "high"
)

// Project contains high-level context for exported cue sheets.
type Project struct {
	ID             string  `json:"id,omitempty"`
	Title          string  `json:"title"`
	Medium         Medium  `json:"medium"`
	TargetDuration int     `json:"target_duration_seconds"`
	Audience       string  `json:"audience,omitempty"`
	Notes          string  `json:"notes,omitempty"`
	Scenes         []Scene `json:"scenes,omitempty"`
}

// SceneRequest is the main planning input.
type SceneRequest struct {
	ProjectID         string   `json:"project_id,omitempty"`
	Title             string   `json:"title"`
	DurationSeconds   int      `json:"duration_seconds"`
	Location          string   `json:"location"`
	Mood              string   `json:"mood"`
	Audience          string   `json:"audience,omitempty"`
	ActionBeats       []string `json:"action_beats"`
	AvailableObjects  []string `json:"available_objects,omitempty"`
	RecordingDevice   string   `json:"recording_device,omitempty"`
	RoomConstraints   []string `json:"room_constraints,omitempty"`
	LivePlayback      bool     `json:"live_playback"`
	DeliberateSilence bool     `json:"deliberate_silence"`
}

// Scene is a planned scene card.
type Scene struct {
	ID              string     `json:"id,omitempty"`
	ProjectID       string     `json:"project_id,omitempty"`
	Title           string     `json:"title"`
	DurationSeconds int        `json:"duration_seconds"`
	Location        string     `json:"location"`
	Mood            string     `json:"mood"`
	ActionBeats     []string   `json:"action_beats"`
	Cues            []SoundCue `json:"cues"`
	Layers          SoundLayer `json:"layers"`
	Warnings        []Warning  `json:"warnings,omitempty"`
	SafetyNotes     []string   `json:"safety_notes,omitempty"`
}

// SoundCue is a planned cue with sync information and substitutions.
type SoundCue struct {
	ID            string               `json:"id"`
	CueType       CueType              `json:"cue_type"`
	Description   string               `json:"description"`
	SyncTime      int                  `json:"sync_time_seconds"`
	Layer         Layer                `json:"layer"`
	Loudness      Loudness             `json:"loudness"`
	AttackDecay   AttackDecay          `json:"attack_decay"`
	Status        string               `json:"status"`
	MoodTags      []string             `json:"mood_tags,omitempty"`
	MaterialTags  []string             `json:"material_tags,omitempty"`
	RecordingNote string               `json:"recording_note"`
	Substitutions []ObjectSubstitution `json:"substitutions,omitempty"`
}

// ObjectSubstitution describes a safe household recording recipe.
type ObjectSubstitution struct {
	HouseholdObject    string `json:"household_object"`
	Technique          string `json:"technique"`
	SafetyNote         string `json:"safety_note,omitempty"`
	BelievabilityScore int    `json:"believability_score"`
}

// SoundLayer is a compact layer map for a scene.
type SoundLayer struct {
	Foreground    []string `json:"foreground"`
	Keynote       string   `json:"keynote"`
	Soundmark     string   `json:"soundmark,omitempty"`
	Transition    string   `json:"transition,omitempty"`
	SilenceBudget int      `json:"silence_budget_seconds"`
	Contrast      string   `json:"contrast"`
}

// TakeLog stores post-recording notes.
type TakeLog struct {
	CueID        string `json:"cue_id"`
	TakeNumber   int    `json:"take_number"`
	FileRef      string `json:"file_ref,omitempty"`
	Rating       string `json:"rating"`
	RetakeReason string `json:"retake_reason,omitempty"`
}

// Warning explains masking, density, missing layer, or safety issues.
type Warning struct {
	Code       string `json:"code"`
	Severity   string `json:"severity"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion"`
}

// CueSheet is the full export structure produced by the planner.
type CueSheet struct {
	ProjectTitle string    `json:"project_title,omitempty"`
	GeneratedAt  time.Time `json:"generated_at"`
	Scene        Scene     `json:"scene"`
	Checklist    []string  `json:"recording_checklist"`
	TakeLog      []TakeLog `json:"take_log_template"`
}

// Planner is a deterministic rule engine. It does not call APIs or generate audio.
type Planner struct {
	objects []string
}

// NewPlanner creates a planner with optional default available household objects.
func NewPlanner(availableObjects []string) Planner {
	return Planner{objects: normalizeList(availableObjects)}
}

// PlanScene turns a scene request into a reusable Foley cue sheet.
func (p Planner) PlanScene(req SceneRequest) CueSheet {
	duration := req.DurationSeconds
	if duration <= 0 {
		duration = 60
	}
	objects := mergeObjects(p.objects, req.AvailableObjects)
	cues := make([]SoundCue, 0, len(req.ActionBeats)+3)
	keynote := keynoteFor(req.Location, req.Mood)
	keynoteCue := SoundCue{
		ID: "cue-001", CueType: CueAmbience, Description: keynote,
		SyncTime: 0, Layer: LayerRoomTone, Loudness: LoudnessLow, AttackDecay: EnvelopeSwell,
		Status: "planned", MoodTags: moodTags(req.Mood), RecordingNote: "Record 20-30 seconds of steady room tone before close Foley takes.",
		Substitutions: substitutionsFor(CueAmbience, req.Location, objects),
	}
	cues = append(cues, keynoteCue)

	beats := req.ActionBeats
	if len(beats) == 0 {
		beats = []string{"establish the place", "small human movement", "transition out"}
	}
	step := duration / (len(beats) + 1)
	if step < 4 {
		step = 4
	}
	for i, beat := range beats {
		cueType, mats := classifyBeat(beat)
		env := envelopeFor(cueType, beat, mats)
		cue := SoundCue{
			ID:            fmt.Sprintf("cue-%03d", len(cues)+1),
			CueType:       cueType,
			Description:   describeCue(cueType, beat, req.Mood),
			SyncTime:      min(duration-1, (i+1)*step),
			Layer:         layerFor(cueType),
			Loudness:      loudnessFor(req.Mood, cueType),
			AttackDecay:   env,
			Status:        "planned",
			MoodTags:      moodTags(req.Mood),
			MaterialTags:  mats,
			RecordingNote: recordingNoteFor(cueType, req.RecordingDevice, req.LivePlayback),
			Substitutions: substitutionsFor(cueType, beat+" "+strings.Join(mats, " "), objects),
		}
		cues = append(cues, cue)
	}

	if !req.DeliberateSilence {
		cues = append(cues, SoundCue{ID: fmt.Sprintf("cue-%03d", len(cues)+1), CueType: CueSilence, Description: "intentional pause to let the previous texture read", SyncTime: max(1, duration-5), Layer: LayerSilence, Loudness: LoudnessLow, AttackDecay: EnvelopeRest, Status: "planned", RecordingNote: "Leave this space uncluttered; do not fill every moment with sound."})
	}
	sort.SliceStable(cues, func(i, j int) bool { return cues[i].SyncTime < cues[j].SyncTime })
	for i := range cues {
		cues[i].ID = fmt.Sprintf("cue-%03d", i+1)
	}

	scene := Scene{ProjectID: req.ProjectID, Title: req.Title, DurationSeconds: duration, Location: req.Location, Mood: req.Mood, ActionBeats: beats, Cues: cues}
	scene.Layers = buildLayers(scene)
	scene.Warnings = analyzeWarnings(scene, req)
	scene.SafetyNotes = safetyNotes(cues, req.RoomConstraints)
	return CueSheet{GeneratedAt: time.Now().UTC(), Scene: scene, Checklist: checklist(cues), TakeLog: takeLogTemplate(cues)}
}

// ToJSON exports a cue sheet as pretty JSON.
func (c CueSheet) ToJSON() ([]byte, error) { return json.MarshalIndent(c, "", "  ") }

// ToCSV exports timeline rows compatible with spreadsheets or editors.
func (c CueSheet) ToCSV() (string, error) {
	var b strings.Builder
	w := csv.NewWriter(&b)
	if err := w.Write([]string{"sync_seconds", "layer", "cue_type", "description", "loudness", "attack_decay", "recording_note", "substitutions"}); err != nil {
		return "", err
	}
	for _, cue := range c.Scene.Cues {
		if err := w.Write([]string{fmt.Sprint(cue.SyncTime), string(cue.Layer), string(cue.CueType), cue.Description, string(cue.Loudness), string(cue.AttackDecay), cue.RecordingNote, substitutionSummary(cue.Substitutions)}); err != nil {
			return "", err
		}
	}
	w.Flush()
	return b.String(), w.Error()
}

// CueCards returns printable cue card text for tabletop, theater, or recording sessions.
func (c CueSheet) CueCards() []string {
	cards := make([]string, 0, len(c.Scene.Cues))
	for _, cue := range c.Scene.Cues {
		cards = append(cards, fmt.Sprintf("[%02d:%02d] %s / %s\n%s\nTry: %s\nNote: %s", cue.SyncTime/60, cue.SyncTime%60, cue.Layer, cue.CueType, cue.Description, substitutionSummary(cue.Substitutions), cue.RecordingNote))
	}
	return cards
}

func classifyBeat(beat string) (CueType, []string) {
	b := strings.ToLower(beat)
	materials := materialTags(b)
	switch {
	case containsAny(b, "walk", "step", "foot", "run", "pace", "shoe", "gravel", "floor"):
		return CueFootstep, appendUnique(materials, "surface")
	case containsAny(b, "coat", "cloth", "shirt", "sleeve", "dress", "blanket", "hug", "body", "movement"):
		return CueCloth, appendUnique(materials, "fabric")
	case containsAny(b, "room", "market", "street", "rain", "wind", "crowd", "kitchen", "forest", "cave", "library", "classroom", "ambience"):
		return CueAmbience, appendUnique(materials, "space")
	default:
		return CueProp, materials
	}
}

func materialTags(text string) []string {
	pairs := map[string][]string{
		"paper": {"paper"}, "book": {"paper", "cardboard"}, "cardboard": {"cardboard"}, "ceramic": {"ceramic"}, "cup": {"ceramic"}, "mug": {"ceramic"}, "glass": {"glass"}, "metal": {"metal"}, "keys": {"metal"}, "door": {"wood", "mechanism"}, "wood": {"wood"}, "water": {"water"}, "rain": {"water"}, "snow": {"crunch"}, "gravel": {"grit"}, "plastic": {"plastic"}, "zipper": {"mechanism", "metal"}, "pencil": {"wood", "point"},
	}
	var tags []string
	for k, vs := range pairs {
		if strings.Contains(text, k) {
			for _, v := range vs {
				tags = appendUnique(tags, v)
			}
		}
	}
	if len(tags) == 0 {
		tags = []string{"general"}
	}
	sort.Strings(tags)
	return tags
}

func substitutionsFor(cueType CueType, context string, available []string) []ObjectSubstitution {
	ctx := strings.ToLower(context)
	var subs []ObjectSubstitution
	add := func(obj, tech, safety string, score int) {
		subs = append(subs, ObjectSubstitution{obj, tech, safety, score})
	}
	switch cueType {
	case CueFootstep:
		add("shoes on towel/cardboard/wood board", "Change surface under the same shoe to imply carpet, hallway, or porch.", "Keep boards flat to avoid slipping.", 82)
		add("gravel or dry rice in a tray", "Press fingers or shoe sole into the tray for crunchy exterior steps.", "Do not scatter small grains on walking paths.", 78)
		if strings.Contains(ctx, "snow") {
			add("cornstarch in a cloth pouch", "Squeeze and step lightly for snow-like crunch.", "Avoid inhaling powder; clean dust before using electronics.", 86)
		}
	case CueCloth:
		add("cotton shirt or towel", "Rustle close to the microphone for body presence and nervous movement.", "Keep fabric away from candles, heaters, and fans.", 84)
		add("jacket zipper and sleeve", "Zip once, then brush sleeve across itself for transition movement.", "Avoid recording while wearing headphones with loose cables.", 79)
	case CueAmbience:
		add("phone room-tone recording", "Record the actual room for 30 seconds, then keep it low as the keynote.", "Use airplane mode to avoid notification sounds.", 90)
		add("rice, foil, or fingertips on paper", "Layer very softly for rain, crowd texture, or distant activity.", "Do not use liquids near recording devices.", 73)
	case CueProp:
		if strings.Contains(ctx, "paper") {
			add("printer paper or envelope", "Fold, slide, and tap edges for pages, wings, or craft handling.", "Use blunt folds; avoid paper cuts during repeated takes.", 86)
		}
		if strings.Contains(ctx, "metal") || strings.Contains(ctx, "keys") {
			add("keys or spoon", "Small controlled clinks for latch, tool, or pocket detail.", "Do not strike glass or sharp tools.", 82)
		}
		if strings.Contains(ctx, "water") {
			add("bowl of water", "Dip fingers or spoon slowly for puddle and cup movement.", "Keep water away from phones, laptops, and power strips.", 80)
		}
		if strings.Contains(ctx, "wood") || strings.Contains(ctx, "door") {
			add("wooden spoon and cutting board", "Tap, scrape, or flex gently for door, desk, or old-house cues.", "Do not force hinges or break furniture for sound.", 81)
		}
		if len(subs) == 0 {
			add("cup, spoon, paper, or small box", "Perform the object action in miniature close to the microphone.", "Prefer soft replicas; never break glass or use blades for Foley.", 70)
		}
	}
	if len(available) > 0 {
		for i := range subs {
			if matchesAvailable(subs[i].HouseholdObject, available) {
				subs[i].BelievabilityScore += 5
			}
		}
	}
	sort.SliceStable(subs, func(i, j int) bool { return subs[i].BelievabilityScore > subs[j].BelievabilityScore })
	if len(subs) > 3 {
		subs = subs[:3]
	}
	return subs
}

func keynoteFor(location, mood string) string {
	l := strings.ToLower(location + " " + mood)
	switch {
	case containsAny(l, "kitchen", "cozy"):
		return "low kitchen room tone: fridge hum, distant kettle, soft utensil air"
	case containsAny(l, "street", "market", "travel"):
		return "distant street bed: soft traffic, foot traffic, bags, and air"
	case containsAny(l, "rain", "wet"):
		return "wet exterior bed: rain texture and muted pavement reflections"
	case containsAny(l, "classroom", "school"):
		return "classroom keynote: chair shifts, paper murmur, distant hall"
	case containsAny(l, "forest", "swamp", "cave"):
		return "natural place bed: air movement, insects or water kept low"
	default:
		return "quiet room tone that establishes the place without masking details"
	}
}

func envelopeFor(t CueType, beat string, mats []string) AttackDecay {
	b := strings.ToLower(beat + " " + strings.Join(mats, " "))
	switch {
	case t == CueSilence:
		return EnvelopeRest
	case containsAny(b, "metal", "glass", "bell", "keys"):
		return EnvelopeRing
	case containsAny(b, "paper", "cloth", "fabric", "rain"):
		return EnvelopeRustle
	case containsAny(b, "slam", "drop", "hit", "tap", "clap"):
		return EnvelopeSnap
	case t == CueAmbience:
		return EnvelopeSwell
	default:
		return EnvelopeThud
	}
}

func layerFor(t CueType) Layer {
	if t == CueAmbience {
		return LayerEnvironment
	}
	if t == CueSilence {
		return LayerSilence
	}
	return LayerForeground
}
func loudnessFor(mood string, t CueType) Loudness {
	if t == CueAmbience || t == CueSilence {
		return LoudnessLow
	}
	if containsAny(strings.ToLower(mood), "tense", "comic", "surprise") {
		return LoudnessMedium
	}
	return LoudnessLow
}
func describeCue(t CueType, beat, mood string) string {
	return fmt.Sprintf("%s cue for '%s' with %s feeling", strings.ReplaceAll(string(t), "_", " "), beat, emptyDefault(mood, "clear"))
}
func recordingNoteFor(t CueType, device string, live bool) string {
	mode := "Record two takes: one close and one one step back."
	if live {
		mode = "Prepare as a simple cue card and rehearse the trigger timing."
	}
	if device != "" {
		mode += " Device: " + device + "."
	}
	return mode
}

func buildLayers(scene Scene) SoundLayer {
	var fg []string
	keynote := ""
	soundmark := ""
	transition := ""
	silence := 0
	for _, c := range scene.Cues {
		switch c.Layer {
		case LayerForeground:
			fg = append(fg, c.Description)
		case LayerRoomTone, LayerEnvironment:
			if keynote == "" {
				keynote = c.Description
			}
		case LayerSoundmark:
			soundmark = c.Description
		case LayerTransition:
			transition = c.Description
		case LayerSilence:
			silence += 5
		}
	}
	if soundmark == "" && len(fg) > 0 {
		soundmark = fg[len(fg)-1]
	}
	return SoundLayer{Foreground: fg, Keynote: keynote, Soundmark: soundmark, Transition: transition, SilenceBudget: silence, Contrast: contrastFor(scene.Mood)}
}

func analyzeWarnings(scene Scene, req SceneRequest) []Warning {
	var out []Warning
	if scene.Layers.Keynote == "" && !req.DeliberateSilence {
		out = append(out, Warning{"missing_keynote", "medium", "Dense Foley scenes need a room-tone/keynote bed for place.", "Record 20 seconds of room tone before adding close props."})
	}
	buckets := map[int]int{}
	for _, c := range scene.Cues {
		if c.Layer == LayerForeground {
			buckets[c.SyncTime/10]++
		}
	}
	for bucket, n := range buckets {
		if n >= 3 {
			out = append(out, Warning{"masking_density", "high", fmt.Sprintf("%d foreground cues collide around %d-%d seconds.", n, bucket*10, bucket*10+9), "Remove one layer, lower ambience, or stagger sync points by 2-4 seconds."})
		}
	}
	if len(scene.Cues) > max(5, scene.DurationSeconds/8) {
		out = append(out, Warning{"busy_scene", "medium", "The cue plan may feel crowded for the scene length.", "Keep only sounds that reveal action, material, place, mood, or memory."})
	}
	for _, c := range scene.Cues {
		for _, s := range c.Substitutions {
			if containsAny(strings.ToLower(s.SafetyNote), "water", "glass", "powder", "slipping") {
				out = append(out, Warning{"safety_note", "low", s.SafetyNote, "Use the safer household substitute and keep recording gear protected."})
			}
		}
	}
	return dedupeWarnings(out)
}

func safetyNotes(cues []SoundCue, constraints []string) []string {
	m := map[string]bool{"Never break glass, use sharp blades, start fires, or pour liquids near electronics for Foley.": true}
	for _, c := range cues {
		for _, s := range c.Substitutions {
			if s.SafetyNote != "" {
				m[s.SafetyNote] = true
			}
		}
	}
	for _, con := range constraints {
		if strings.TrimSpace(con) != "" {
			m["Room constraint: "+strings.TrimSpace(con)] = true
		}
	}
	return sortedKeys(m)
}

func checklist(cues []SoundCue) []string {
	var out []string
	for _, c := range cues {
		if c.CueType != CueSilence {
			out = append(out, fmt.Sprintf("%s at %ds: %s", c.CueType, c.SyncTime, firstSub(c.Substitutions)))
		}
	}
	return out
}
func takeLogTemplate(cues []SoundCue) []TakeLog {
	logs := make([]TakeLog, 0, len(cues))
	for _, c := range cues {
		if c.CueType != CueSilence {
			logs = append(logs, TakeLog{CueID: c.ID, TakeNumber: 1, Rating: "untested"})
		}
	}
	return logs
}
func substitutionSummary(subs []ObjectSubstitution) string {
	parts := []string{}
	for _, s := range subs {
		parts = append(parts, s.HouseholdObject+" ("+s.Technique+")")
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, "; ")
}
func firstSub(subs []ObjectSubstitution) string {
	if len(subs) == 0 {
		return "no object needed"
	}
	return subs[0].HouseholdObject
}
func containsAny(s string, needles ...string) bool {
	for _, n := range needles {
		if strings.Contains(s, n) {
			return true
		}
	}
	return false
}
func normalizeList(in []string) []string {
	var out []string
	for _, x := range in {
		x = strings.ToLower(strings.TrimSpace(x))
		if x != "" {
			out = appendUnique(out, x)
		}
	}
	sort.Strings(out)
	return out
}
func mergeObjects(a, b []string) []string {
	return normalizeList(append(append([]string{}, a...), b...))
}
func matchesAvailable(obj string, available []string) bool {
	o := strings.ToLower(obj)
	for _, a := range available {
		if strings.Contains(o, a) || strings.Contains(a, o) {
			return true
		}
	}
	return false
}
func appendUnique(xs []string, x string) []string {
	for _, e := range xs {
		if e == x {
			return xs
		}
	}
	return append(xs, x)
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func emptyDefault(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return strings.TrimSpace(s)
}
func moodTags(mood string) []string {
	return normalizeList(strings.FieldsFunc(mood, func(r rune) bool { return r == ',' || r == ' ' || r == '/' }))
}
func contrastFor(mood string) string {
	if containsAny(strings.ToLower(mood), "tense", "grief", "quiet") {
		return "quiet/loud contrast: leave rests so small details feel close"
	}
	if containsAny(strings.ToLower(mood), "wet", "cozy") {
		return "wet/dry and close/far contrast: keep keynote low under tactile cues"
	}
	return "sharp/soft contrast: alternate detailed Foley with room tone"
}
func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
func dedupeWarnings(in []Warning) []Warning {
	seen := map[string]bool{}
	var out []Warning
	for _, w := range in {
		key := w.Code + "|" + w.Message
		if !seen[key] {
			seen[key] = true
			out = append(out, w)
		}
	}
	return out
}
