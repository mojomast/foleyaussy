# Foleya

Foleya is a pure Go library for planning Foley cue sheets and small soundscape sketches for everyday creative media. It helps non-professional creators decide what to record, where cues should land, which household objects can imitate sounds, and when a scene is becoming too dense or unsafe.

This repository implements the reusable planning core from the Foleya spec as a Go package, not an audio editor and not an audio generator. It is offline, deterministic, and uses only the Go standard library.

## Module

```bash
go get github.com/mojomast/foleyaussy
```

`go.mod` uses:

```text
module github.com/mojomast/foleyaussy
```

## What the library does

- Builds a `CueSheet` from a `SceneRequest`.
- Creates cue records with sync times, layer, loudness, attack/decay, mood tags, material tags, and recording notes.
- Suggests household-object substitutions with safety notes and believability scores.
- Separates soundscape layers into foreground Foley, room tone/keynote, environmental material, soundmark, transition, and intentional silence.
- Flags masking and density problems when too many foreground cues collide.
- Adds safety reminders for water near electronics, powder, slipping hazards, glass, fire, and sharp tools.
- Exports cue sheets as JSON, CSV timeline rows, printable cue cards, recording checklists, and take-log templates.

## Implemented core instruments

Foleya currently focuses on four practical Foley/soundscape families:

1. **Footsteps** — movement, surface, pacing, weight, and place.
2. **Cloth moves** — human presence, nervousness, effort, intimacy, and transitions.
3. **Prop/material cues** — paper, ceramic, metal, wood, water, mechanisms, and general tactile object actions.
4. **Ambience/keynote** — room tone and environmental beds such as kitchen hum, classroom murmur, rain, street, or natural air.

An additional `intentional_silence` cue type is used to reserve contrast/rest moments.

## Quick usage

```go
package main

import (
    "fmt"
    "log"

    "github.com/mojomast/foleyaussy"
)

func main() {
    planner := foleya.NewPlanner([]string{"paper", "mug", "keys", "towel"})

    sheet := planner.PlanScene(foleya.SceneRequest{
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
        RecordingDevice: "phone",
    })

    csvText, err := sheet.ToCSV()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(csvText)

    for _, card := range sheet.CueCards() {
        fmt.Println("---")
        fmt.Println(card)
    }
}
```

## API concepts

### `SceneRequest`

The main input. It captures scene duration, location, mood, action beats, available household objects, recording device, room constraints, and whether the cues are for live playback.

### `Planner`

`NewPlanner` creates a deterministic planner. `PlanScene` applies rule tables for action, material, mood, object substitution, safety, and masking analysis.

### `CueSheet`

The main output. It contains the planned `Scene`, a recording checklist, a take-log template, and export helpers:

- `ToJSON()` for structured archival or app integration.
- `ToCSV()` for spreadsheet/video-editor timeline planning.
- `CueCards()` for printable or live-performance cue cards.

### `SoundCue`

A cue has a type, description, sync time, layer, loudness, attack/decay envelope, recording note, material tags, mood tags, and substitutions.

### `ObjectSubstitution`

A safe household recipe such as paper for page turns, shoes on cardboard for steps, keys for metal, bowl water for puddle/cup movement, or room tone from a phone recording.

### Warnings

Foleya emits warnings for:

- Missing room tone/keynote when silence was not requested.
- Too many foreground cues landing in the same 10-second window.
- Too many cues for the scene duration.
- Safety-sensitive substitutions such as water, powder, slipping hazards, or glass-related cautions.

## Running tests

```bash
go test ./...
```

The test suite covers planning, instrument classification, substitutions, safety notes, density warnings, JSON export, CSV export, cue cards, default scene generation, deliberate silence behavior, layer maps, checklists, and take logs.

## Design notes

Foleya does not ship copyrighted audio, call cloud APIs, use machine learning, or edit media files. The purpose is to help creators think like Foley artists and acoustic ecologists: every sound should communicate action, material, place, mood, memory, or contrast.
