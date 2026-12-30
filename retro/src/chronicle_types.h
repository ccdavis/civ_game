// chronicle_types.h - the structs of the Go game's chronicle package (the year's story).
#ifndef KALYRIA_CHRONICLE_TYPES_H
#define KALYRIA_CHRONICLE_TYPES_H

#include "types.h"

// internal/chronicle/battlechart.go
struct Host {
    Str Name; // json:"name"
    Int Began; // json:"began"
    Int Now; // json:"now"
    Int Sick; // json:"sick,omitempty"
    Int Rejoined; // json:"rejoined,omitempty"
    Int Fallen; // json:"fallen,omitempty"
    Int Captured; // json:"captured,omitempty"
    real Morale; // json:"morale"
    real MoraleWas; // json:"morale_was"

    Host() : Name(""), Began(0), Now(0), Sick(0), Rejoined(0), Fallen(0), Captured(0), Morale(0), MoraleWas(0) {}
};

// internal/chronicle/battlechart.go
struct BattleChart {
    Str Title; // json:"title"
    bool Fought; // json:"fought"
    bool Morale; // json:"has_morale"
    Host Ours; // json:"ours"
    Host Theirs; // json:"theirs"
    Str Caption; // json:"caption,omitempty"

    BattleChart() : Title(""), Fought(false), Morale(false), Caption("") {}
};

// internal/chronicle/chronicle.go
struct BriefItem {
    Str Tone; // json:"tone"
    Str Text; // json:"text"
    Str Door; // json:"door"
    Str Page; // json:"page,omitempty"

    BriefItem() : Tone(""), Text(""), Door(""), Page("") {}
};

// internal/chronicle/chronicle.go
struct StoryLine {
    Str Tone; // json:"tone"
    Str Text; // json:"text"

    StoryLine() : Tone(""), Text("") {}
};

// internal/chronicle/chronicle.go
struct Delta {
    Str Label; // json:"label"
    Str Before; // json:"before"
    Str After; // json:"after"
    Str Tone; // json:"tone"

    Delta() : Label(""), Before(""), After(""), Tone("") {}
};

// internal/chronicle/chronicle.go
struct BattleStory {
    Str Title; // json:"title"
    Str Outcome; // json:"outcome"
    Str Text; // json:"text"
    StrList Details; // json:"details,omitempty"
    BattleChart *Chart; // json:"chart,omitempty"

    BattleStory() : Title(""), Outcome(""), Text(""), Chart(0) {}
};

// internal/chronicle/chronicle.go
struct Story {
    Str Headline; // json:"headline"
    Str Climate; // json:"climate,omitempty"
    List<Delta> Deltas; // json:"deltas,omitempty"
    StrList Deputy; // json:"deputy,omitempty"
    List<BattleStory> Battles; // json:"battles,omitempty"
    List<StoryLine> Realm; // json:"realm,omitempty"
    StrList Minor; // json:"minor,omitempty"
    List<StoryLine> World; // json:"world,omitempty"
    StrList WorldMore; // json:"world_more,omitempty"

    Story() : Headline(""), Climate("") {}
};

// internal/chronicle/chronicle.go
struct EpitaphRow {
    Str Label; // json:"label"
    Str Then; // json:"then"
    Str Now; // json:"now"

    EpitaphRow() : Label(""), Then(""), Now("") {}
};

// internal/chronicle/chronicle.go
struct Epitaph {
    Int Year; // json:"year"
    Str Title; // json:"title"
    Str Verdict; // json:"verdict"
    List<EpitaphRow> Rows; // json:"rows"
    StrList Moments; // json:"moments,omitempty"

    Epitaph() : Year(0), Title(""), Verdict("") {}
};

// internal/chronicle/chronicle.go
struct YearStart {
    real Treasury;
    real Grain;
    real Stability;
    Int Troops;
    Int Stage;
    real Works;
    StrList Provinces;
    SMap<Str, 32> Owners;
    StrList Enemies;
    StrList Alive;

    YearStart() : Treasury(0), Grain(0), Stability(0), Troops(0), Stage(0), Works(0) {}
};

// internal/chronicle/chronicle.go
struct rankedLine {
    Int rank;
    Int order;
    StoryLine line;

    rankedLine() : rank(0), order(0) {}
};

#endif
