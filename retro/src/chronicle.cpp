#include "chronicle.h"

// chronicle.cpp - translation of internal/chronicle/chronicle.go and internal/chronicle/battlechart.go.
//
// Package chronicle turns the engine's flat log lines into the things the game tells as a story: the
// steward's spring briefing, the year-end chronicle, and the closing epitaph. The terminal and the
// browser both tell it from here, so that they say the same things.
//
// PORT-NOTE: BuildStory, BuildEpitaph, CaptureYearStart, RoundChart, ResultChart and wholeBattle
// return a pointer to a new struct in Go. Here the struct is made in the temporary arena by
// placement construction, `new (tmpAlloc(sizeof(T))) T`, so it lives as long as the other
// temporaries do: until the enclosing TmpScope ends or the front end calls tmpReset. Nothing is
// ever freed or destroyed one by one. A nil result is 0.

// BriefItem is one line of the steward's spring briefing: something that needs the ruler,
// its tone (bad, warn, good or empty) and the council door that deals with it.
// StoryLine is one plain sentence of the year-end chronicle.
// Delta is one before/after line of the year-end chronicle.
// BattleStory is a short account of one of the player's battles, with the blow-by-blow kept aside.
// Story is the year-end chronicle told as a story rather than a log.
// EpitaphRow compares one measure of the realm at accession and at the end.
// Epitaph is the closing page of a chronicle.
// (These structs are in chronicle_types.h.)

// ---------------------------------------------------------------------------
// Text cleanup
// ---------------------------------------------------------------------------

// PORT-NOTE: Go compiles seven regular expressions here. There is no regular-expression library
// in the port, so each pattern has one small matcher written by hand, with the Go pattern quoted
// above it, and the Go calls (FindString, ReplaceAllString, ReplaceAllStringFunc) are small
// functions built on the matchers and named after the Go variable. The matchers work on bytes.
// The text is UTF-8, and the only characters of the patterns outside ASCII are ’ (U+2019, bytes
// E2 80 99) and − (U+2212, bytes E2 88 92), matched as those byte sequences. Go's \s is
// [\t\n\f\r ] (no vertical tab), \d is [0-9], and \b is a boundary between a word byte
// [0-9A-Za-z_] and anything else (every byte outside ASCII counts as "anything else", as in Go).
//
// Go finds the leftmost match and prefers the longest repetition, giving characters back only
// when the rest of the pattern cannot otherwise match. Each matcher's comment says why its
// simple left-to-right scan gives the same answer.

LOCAL bool reSpace(char c) { return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r'; }
LOCAL bool reDigit(char c) { return c >= '0' && c <= '9'; }
LOCAL bool reUpper(char c) { return c >= 'A' && c <= 'Z'; }
LOCAL bool reWord(char c) { return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_'; }

// reNationTag = `^\[[^\]]+\]\s*`
//
// matchNationTag returns the length of the match at the start of s, or 0 when there is none (a
// match is never empty). Nothing in the pattern can match in two ways, so there is nothing to
// give back.
LOCAL int matchNationTag(Str s) {
    if (s[0] != '[') return 0;
    int i = 1;
    while (s[i] != 0 && s[i] != ']') i++;
    if (i == 1 || s[i] != ']') return 0;
    i++;
    while (reSpace(s[i])) i++;
    return i;
}

// shoutChar returns how many bytes of s at i are one character of the class [A-Z'’&-], or 0.
LOCAL int shoutChar(Str s, int i) {
    unsigned char c = (unsigned char)s[i];
    if ((c >= 'A' && c <= 'Z') || c == '\'' || c == '&' || c == '-') return 1;
    if (c == 0xE2 && (unsigned char)s[i + 1] == 0x80 && (unsigned char)s[i + 2] == 0x99) return 3; // ’
    return 0;
}

// reShoutPrefix = `^(?:[A-Z][A-Z'’&-]*)(?: [A-Z&][A-Z'’&-]*)*[!:]\s*`
//
// matchShoutPrefix returns the length of the match at the start of s, or 0 when there is none.
// The word class holds neither a space nor ! nor :, so the character after a word decides alone
// what comes next: a space begins another word, ! or : ends the prefix, anything else fails.
// Giving characters back could never help.
LOCAL int matchShoutPrefix(Str s) {
    if (!reUpper(s[0])) return 0;
    int i = 1;
    int w;
    while ((w = shoutChar(s, i)) != 0) i += w;
    while (s[i] == ' ' && (reUpper(s[i + 1]) || s[i + 1] == '&')) {
        i += 2;
        while ((w = shoutChar(s, i)) != 0) i += w;
    }
    if (s[i] != '!' && s[i] != ':') return 0;
    i++;
    while (reSpace(s[i])) i++;
    return i;
}

// reShoutRun = `\b[A-Z]{3,}(?:[ '-][A-Z]{2,})*\b`
//
// matchShoutRun returns the start of the leftmost match at or after from, and sets *end to the
// position after it; it returns -1 when there is no match. The \b at the start looks at the byte
// before the match in the whole of s, which is why the matcher takes s and a position rather than
// the rest of the string.
//
// A run of capitals must be taken whole: stopping inside one leaves a capital next, which is
// neither a separator nor a word boundary. So the match is the first run (three capitals or more)
// and then as many "separator, run of two or more" groups as follow, ending after the last run
// that is followed by a word boundary. Only the very last run can lack one (when a lower-case
// letter, digit or underscore follows it), and then Go gives that group back and ends the match
// after the run before; with no group to give back there is no match at this start.
LOCAL int matchShoutRun(Str s, int from, int *end) {
    for (int i = from; s[i] != 0; i++) {
        if (!reUpper(s[i])) continue;
        if (i > 0 && reWord(s[i - 1])) continue; // \b
        int j = i;
        while (reUpper(s[j])) j++;
        if (j - i < 3) continue;
        int good = -1;
        if (!reWord(s[j])) good = j; // \b (the end of s is a boundary too)
        for (;;) {
            char c = s[j];
            if (c != ' ' && c != '\'' && c != '-') break;
            int k = j + 1;
            while (reUpper(s[k])) k++;
            if (k - (j + 1) < 2) break;
            j = k;
            if (!reWord(s[j])) good = j;
        }
        if (good < 0) continue;
        *end = good;
        return i;
    }
    return -1;
}

// reStatParen = `\s*\((?:[-+−]|added )\d[^()]*\)`
//
// matchStatParen returns the start of the leftmost match at or after from and sets *end, or
// returns -1. The part from "(" on can match in one way only ([^()]* stops at the first bracket,
// which must be the closing one). The leftmost match begins at the start of the white space
// that runs up to that "(": the first "(" that matches, taken with all the white space before it
// (but none from before `from`, where the search began).
LOCAL int matchStatParen(Str s, int from, int *end) {
    for (int p = from; s[p] != 0; p++) {
        if (s[p] != '(') continue;
        int i = p + 1;
        if (s[i] == '-' || s[i] == '+') {
            i++;
        } else if ((unsigned char)s[i] == 0xE2 && (unsigned char)s[i + 1] == 0x88 && (unsigned char)s[i + 2] == 0x92) { // −
            i += 3;
        } else if (strncmp(s + i, "added ", 6) == 0) {
            i += 6;
        } else {
            continue;
        }
        if (!reDigit(s[i])) continue;
        i++;
        while (s[i] != 0 && s[i] != '(' && s[i] != ')') i++;
        if (s[i] != ')') continue;
        int start = p;
        while (start > from && reSpace(s[start - 1])) start--;
        *end = i + 1;
        return start;
    }
    return -1;
}

// reMenuRef = `\s*\[\d+\]\s*`
//
// matchMenuRef returns the start of the leftmost match at or after from and sets *end, or
// returns -1: the first "[digits]", with all the white space on both sides of it.
LOCAL int matchMenuRef(Str s, int from, int *end) {
    for (int p = from; s[p] != 0; p++) {
        if (s[p] != '[') continue;
        int i = p + 1;
        while (reDigit(s[i])) i++;
        if (i == p + 1 || s[i] != ']') continue;
        i++;
        while (reSpace(s[i])) i++;
        int start = p;
        while (start > from && reSpace(s[start - 1])) start--;
        *end = i;
        return start;
    }
    return -1;
}

// reSkillParen = `\s*\([^()]*Skill \d+/10\)`
//
// matchSkillParen returns the start of the leftmost match at or after from and sets *end, or
// returns -1. [^()]* cannot cross a bracket, so the ")" of the pattern is the first bracket after
// the "(", and what stands between the two must end in "Skill ", then digits, then "/10". The
// digits are the whole run of digits before "/10", because the space that ends "Skill " is not
// a digit. White space before the "(" is part of the match, as in reStatParen.
LOCAL int matchSkillParen(Str s, int from, int *end) {
    for (int p = from; s[p] != 0; p++) {
        if (s[p] != '(') continue;
        int q = p + 1;
        while (s[q] != 0 && s[q] != '(' && s[q] != ')') q++;
        if (s[q] != ')') continue;
        int t = q - 3; // where "/10" must begin
        if (t < p + 1 || strncmp(s + t, "/10", 3) != 0) continue;
        int d = t; // where the digits begin
        while (d > p + 1 && reDigit(s[d - 1])) d--;
        if (d == t) continue;
        if (d - 6 < p + 1 || strncmp(s + (d - 6), "Skill ", 6) != 0) continue;
        int start = p;
        while (start > from && reSpace(s[start - 1])) start--;
        *end = q + 1;
        return start;
    }
    return -1;
}

// reYearPrefix = `^Year (\d+): `
//
// matchYearPrefix returns the length of the match at the start of s, or 0 when there is none.
// (The Go code never asks for the bracketed group, only for the whole match.)
LOCAL int matchYearPrefix(Str s) {
    if (strncmp(s, "Year ", 5) != 0) return 0;
    int i = 5;
    while (reDigit(s[i])) i++;
    if (i == 5 || s[i] != ':' || s[i + 1] != ' ') return 0;
    return i + 2;
}

// reFinder is the shape of the matchers that search: the start of the next match at or after
// from, with *end set to the position after it, or -1.
typedef int (*reFinder)(Str s, int from, int *end);

// reReplaceAll is Regexp.ReplaceAllString for a pattern that never matches the empty string:
// every match, found left to right with each search beginning where the last match ended, is
// replaced by repl. (None of the replacements used here holds a "$", so repl is taken as it is.)
LOCAL Str reReplaceAll(Str s, reFinder find, Str repl) {
    int end = 0;
    int start = find(s, 0, &end);
    if (start < 0) return s;
    SB sb;
    int last = 0;
    while (start >= 0) {
        sb.add(ssub(s, last, start));
        sb.add(repl);
        last = end;
        start = find(s, last, &end);
    }
    sb.add(sfrom(s, last));
    return sb.str();
}

// reReplaceAllFunc is Regexp.ReplaceAllStringFunc: each match is replaced by repl(match).
LOCAL Str reReplaceAllFunc(Str s, reFinder find, Str (*repl)(Str)) {
    int end = 0;
    int start = find(s, 0, &end);
    if (start < 0) return s;
    SB sb;
    int last = 0;
    while (start >= 0) {
        sb.add(ssub(s, last, start));
        sb.add(repl(ssub(s, start, end)));
        last = end;
        start = find(s, last, &end);
    }
    sb.add(sfrom(s, last));
    return sb.str();
}

// reNationTag.FindString(s): the match, or "" when there is none.
LOCAL Str reNationTag_FindString(Str s) { return ssub(s, 0, matchNationTag(s)); }

// reNationTag.ReplaceAllString(s, repl). The pattern begins with ^, so it can match only once,
// at the start.
LOCAL Str reNationTag_ReplaceAllString(Str s, Str repl) {
    int n = matchNationTag(s);
    if (n == 0) return s;
    if (sempty(repl)) return sfrom(s, n);
    return scat(repl, sfrom(s, n));
}

// reShoutPrefix.FindString(s)
LOCAL Str reShoutPrefix_FindString(Str s) { return ssub(s, 0, matchShoutPrefix(s)); }

// reShoutRun.ReplaceAllStringFunc(s, repl)
LOCAL Str reShoutRun_ReplaceAllStringFunc(Str s, Str (*repl)(Str)) { return reReplaceAllFunc(s, matchShoutRun, repl); }

// reStatParen.ReplaceAllString(s, repl)
LOCAL Str reStatParen_ReplaceAllString(Str s, Str repl) { return reReplaceAll(s, matchStatParen, repl); }

// reMenuRef.ReplaceAllString(s, repl)
LOCAL Str reMenuRef_ReplaceAllString(Str s, Str repl) { return reReplaceAll(s, matchMenuRef, repl); }

// reSkillParen.ReplaceAllString(s, repl)
LOCAL Str reSkillParen_ReplaceAllString(Str s, Str repl) { return reReplaceAll(s, matchSkillParen, repl); }

// reYearPrefix.FindString(s)
LOCAL Str reYearPrefix_FindString(Str s) { return ssub(s, 0, matchYearPrefix(s)); }

// PORT-NOTE: replacePairs is strings.NewReplacer(old1, new1, old2, new2, ...).Replace(s), which
// core.h lacks. As Go does, it walks s from left to right; at each position it takes the first
// pair, in the order given, whose old text begins there, writes the new text and steps past the
// old; where none begins it steps one byte. (An empty old text, which Go would insert at every
// position, is skipped: no replacer here has one.)
LOCAL Str replacePairs(Str s, const Str *oldnew, int pairs) {
    SB sb;
    bool changed = false;
    int last = 0;
    int i = 0;
    while (s[i] != 0) {
        int hit = -1;
        for (int k = 0; k < pairs; k++) {
            Str old = oldnew[2 * k];
            if (old[0] != 0 && s[i] == old[0] && shasPrefix(s + i, old)) {
                hit = k;
                break;
            }
        }
        if (hit < 0) {
            i++;
            continue;
        }
        sb.add(ssub(s, last, i));
        sb.add(oldnew[2 * hit + 1]);
        i += slen(oldnew[2 * hit]);
        last = i;
        changed = true;
    }
    if (!changed) return s;
    sb.add(sfrom(s, last));
    return sb.str();
}

// PORT-NOTE: trimCutset is strings.Trim(s, cutset) for a cutset of ASCII characters, which
// core.h lacks: it drops every leading and trailing byte of s that is in cutset.
LOCAL Str trimCutset(Str s, Str cutset) {
    while (*s != 0 && strchr(cutset, *s) != 0) s++;
    int n = slen(s);
    while (n > 0 && strchr(cutset, s[n - 1]) != 0) n--;
    if (s[n] == 0) return s;
    return ssub(s, 0, n);
}

// PORT-NOTE: cutStr is strings.Cut(s, sep), which core.h lacks: the text before the first sep
// and the text after it, and whether sep was found. Without sep, before is s and after is "".
LOCAL bool cutStr(Str s, Str sep, Str *before, Str *after) {
    int i = sindex(s, sep);
    if (i < 0) {
        *before = s;
        *after = "";
        return false;
    }
    *before = ssub(s, 0, i);
    *after = sfrom(s, i + slen(sep));
    return true;
}

// PORT-NOTE: Go's menuRefReplacer is a strings.Replacer; here it is the table of its pairs
// (old, new, old, new, ...), applied by replacePairs.
static const Str menuRefReplacer[] = {
    "Ransom or exchange them in [4] Diplomacy.", "Your envoys can ransom or exchange them.",
    "— respond in [8] Religion & Temples.", "— they await your answer at the temple.",
    "respond in [8] Religion & Temples", "answer them at the temple",
    "in [4] Diplomacy", "through your envoys",
    "in [8] Religion & Temples", "at the temple",
};
static const int menuRefReplacer_PAIRS = 5;

// ScrubMenuRefs removes terminal-menu numbers ("[4] Diplomacy") that the engine writes for the CLI.
Str ScrubMenuRefs(Str s) {
    s = replacePairs(s, menuRefReplacer, menuRefReplacer_PAIRS);
    return reMenuRef_ReplaceAllString(s, " ");
}

// PORT-NOTE: titleCaseRun_fields is strings.FieldsFunc(run, func(r rune) bool { return r == ' ' }):
// the pieces of run between spaces, leaving out empty ones.
LOCAL StrList titleCaseRun_fields(Str run) {
    StrList r;
    const char *p = run;
    for (;;) {
        while (*p == ' ') p++;
        if (!*p) break;
        const char *q = p;
        while (*q && *q != ' ') q++;
        r.push(ssub(p, 0, (int)(q - p)));
        p = q;
    }
    return r;
}

// PORT-NOTE (here and wherever the first letter of a sentence is raised): Go writes
// strings.ToUpper(s[:1]) + s[1:], which is scapitalize(s). Both change an ASCII letter only.
// They differ for a string that begins with a character outside ASCII (an em dash, say): this
// port leaves it as it is, where Go's ToUpper, handed the first byte alone, turns that byte into
// the three bytes of U+FFFD and so spoils the character. No line of the game begins that way
// once cleaned. slower and supper likewise change ASCII letters only and pass other bytes through.
Str titleCaseRun(Str run) {
    StrList words = titleCaseRun_fields(run);
    for (int i = 0; i < words.len(); i++) {
        Str w = words[i];
        Str lw = slower(w);
        if (i > 0 && (seq(lw, "for") || seq(lw, "of") || seq(lw, "the") || seq(lw, "and") || seq(lw, "with"))) {
            words[i] = lw;
            continue;
        }
        StrList parts = ssplit(lw, "-");
        for (int j = 0; j < parts.len(); j++) {
            Str part = parts[j];
            if (!sempty(part)) {
                parts[j] = scapitalize(part);
            }
        }
        words[i] = sjoin(parts, "-");
    }
    return sjoin(words, " ");
}

// CleanNote rewrites one engine log line as a plain sentence: no realm tag, no shouted prefix,
// no bracketed stat changes, no terminal menu numbers.
Str CleanNote(Str line) {
    Str s = strimSpace(line);
    s = ScrubMenuRefs(s);
    s = reNationTag_ReplaceAllString(s, "");
    Str m = reShoutPrefix_FindString(s);
    if (!sempty(m) && slen(strimSpace(sfrom(s, slen(m)))) > 0) {
        s = sfrom(s, slen(m));
    }
    s = reShoutRun_ReplaceAllStringFunc(s, titleCaseRun);
    s = reStatParen_ReplaceAllString(s, "");
    s = reSkillParen_ReplaceAllString(s, "");
    s = sreplaceAll(s, " !", "!");
    s = sreplaceAll(s, " .", ".");
    s = strimSpace(s);
    if (!sempty(s)) {
        s = scapitalize(s);
    }
    return s;
}

// firstPerson retells a line about the player's realm from the throne's point of view.
// PORT-NOTE: Go's parameter is named `short`, a C++ keyword; it is `short_` here.
Str firstPerson(Str s, Str short_) {
    Str pairs[6];
    pairs[0] = scat(short_, "'s ");
    pairs[1] = "our ";
    pairs[2] = scat(" from ", short_);
    pairs[3] = " from us";
    pairs[4] = scat(" against ", short_);
    pairs[5] = " against us";
    s = replacePairs(s, pairs, 3);
    if (!sempty(s)) {
        s = scapitalize(s);
    }
    return s;
}

// PORT-NOTE: CleanEntry is the body of the loop in Go's CleanEntries, made a function of its own
// (see chronicle.h): it cleans one chronicle entry.
Str CleanEntry(Str l) {
    Str m = reYearPrefix_FindString(l);
    if (!sempty(m)) {
        Str body = CleanNote(sfrom(l, slen(m)));
        Str tag = reNationTag_FindString(sfrom(l, slen(m)));
        if (!sempty(tag)) {
            Str plain;
            bool ok;
            plainDecline(l, trimCutset(strimSpace(tag), "[]"), &plain, &ok);
            if (ok) {
                body = plain;
            }
        }
        return scat(m, body);
    }
    return CleanNote(l);
}

StrList CleanEntries(StrList lines) {
    StrList out;
    out.grow(lines.len());
    for (int i = 0; i < lines.len(); i++) {
        Str l = lines[i];
        out.push(CleanEntry(l));
    }
    return out;
}

// plainDecline retells the engine's maintenance-crisis lines without their arithmetic.
// who is a realm's name, or empty for the player's own realm.
void plainDecline(Str raw, Str who, Str *out1, bool *out2) {
    if (scontains(raw, "SEVERE DECLINE")) {
        if (sempty(who)) {
            *out1 = "The realm can no longer maintain all that it has built; roads, canals, and public halls are falling into ruin.";
            *out2 = true;
            return;
        }
        *out1 = scat(who, " has entered a steep decline; unable to maintain all it has built, it watches its public works fall into ruin.");
        *out2 = true;
        return;
    } else if (scontains(raw, "MAINTENANCE CRISIS")) {
        if (sempty(who)) {
            *out1 = "Upkeep exceeded the realm's output this year, leaving roads and canals to crumble unrepaired.";
            *out2 = true;
            return;
        }
        *out1 = scat(who, " could not meet its yearly upkeep, leaving part of its public works to crumble into ruin.");
        *out2 = true;
        return;
    }
    *out1 = "";
    *out2 = false;
}

// CleanLines cleans each line and drops list dashes.
StrList CleanLines(StrList lines) {
    StrList out;
    out.grow(lines.len());
    for (int i = 0; i < lines.len(); i++) {
        Str l = lines[i];
        Str c = strimPrefix(CleanNote(l), "- ");
        if (!sempty(c)) {
            out.push(c);
        }
    }
    return out;
}

Str joinNames(StrList names) {
    switch (names.len()) {
    case 0:
        return "";
    case 1:
        return names[0];
    case 2:
        return scat3(names[0], " and ", names[1]);
    }
    return scat3(sjoin(names.slice(0, names.len() - 1), ", "), " and ", names[names.len() - 1]);
}

Str plural(Int n, Str one, Str many) {
    if (n == 1) {
        return one;
    }
    return many;
}

// ---------------------------------------------------------------------------
// Spring briefing
// ---------------------------------------------------------------------------

Str ObjectivePhrase(Str obj) {
    if (seq(obj, "raid")) {
        return "to raid our borderlands";
    } else if (seq(obj, "conquer_border")) {
        return "to seize a border province";
    } else if (seq(obj, "besiege_capital")) {
        return "to besiege the capital";
    } else if (seq(obj, "naval_raid")) {
        return "to raid our coast";
    }
    return "against us";
}

// Briefing_add is the closure `add` of Briefing: it appends one line, its text formatted.
LOCAL void Briefing_add(List<BriefItem> *out, Str tone, Str door, const char *format, ...) PRINTF_LIKE(4, 5);
LOCAL void Briefing_add(List<BriefItem> *out, Str tone, Str door, const char *format, ...) {
    va_list ap;
    va_start(ap, format);
    BriefItem item;
    item.Tone = tone;
    item.Door = door;
    item.Text = svfmt(format, ap);
    va_end(ap);
    out->push(item);
}

// Briefing_aboutWorks is the closure `aboutWorks` of Briefing.
// PORT-NOTE: Go's help[:1] would panic on an empty help text; here an empty one adds nothing
// between "most: " and the full stop.
LOCAL void Briefing_aboutWorks(List<BriefItem> *out, const WorksReport &works, Str tone, Str text) {
    if (works.Help.len() > 0 && !seq(tone, "good")) {
        Str help;
        Str rest;
        cutStr(works.Help[0].Text, ".", &help, &rest);
        Str lowered = "";
        if (!sempty(help)) {
            lowered = scat(slower(ssub(help, 0, 1)), sfrom(help, 1));
        }
        text = scat(text, scat3(" What would help most: ", lowered, "."));
    }
    BriefItem item;
    item.Tone = tone;
    item.Door = "steward";
    item.Page = "works";
    item.Text = text;
    out->push(item);
}

// Briefing lists what needs the ruler this spring, most consequential first.
List<BriefItem> Briefing(WorldState *w, Nation *p) {
    List<BriefItem> out;

    Int deployed = 0;
    List<Campaign *> incoming, mine;
    for (int i = 0; i < w->Campaigns.len(); i++) {
        Campaign *cp = w->Campaigns[i];
        if (seq(cp->AttackerID, p->ID)) {
            deployed += cp->TroopsCommitted;
            mine.push(cp);
        }
        if (seq(cp->DefenderID, p->ID)) {
            incoming.push(cp);
        }
    }
    (void)deployed; // Go counts it and never reads it
    Int home = w->HomeTroops(p->ID);

    // 1. Armies marching on us.
    for (int i = 0; i < incoming.len(); i++) {
        Campaign *cp = incoming[i];
        Nation *atk = w->Nations.get(cp->AttackerID);
        Str guard = sfmt("We have %s soldiers at home.", FormatComma(home));
        if (home == 0) {
            guard = "We have no soldiers at home.";
        }
        Briefing_add(&out, "bad", "marshal", "%s marches upon us with %s men %s. %s",
                     atk->ShortName, FormatComma(cp->TroopsCommitted), ObjectivePhrase(cp->Objective), guard);
    }

    // 1b. Nothing left to lose but the capital.
    if (p->Provinces <= 1) {
        Str tone = "warn";
        if (incoming.len() > 0 || w->EnemiesOf(p->ID).len() > 0) {
            tone = "bad";
        }
        Briefing_add(&out, tone, "marshal", "We hold nothing but %s; should the city fall, the realm perishes with it.", p->Capital);
    }

    // 2. Wars.
    StrList enemies;
    {
        StrList foes = w->EnemiesOf(p->ID);
        for (int i = 0; i < foes.len(); i++) {
            Str e = foes[i];
            if (w->Nations.get(e)->Alive) {
                enemies.push(w->Nations.get(e)->ShortName);
            }
        }
    }
    if (enemies.len() > 0) {
        if (p->StandingTroops == 0) {
            Briefing_add(&out, "bad", "marshal", "We are at war with %s, yet have no army in the field.", joinNames(enemies));
        } else if (home < 1500 && incoming.len() == 0 && mine.len() == 0) {
            Briefing_add(&out, "bad", "marshal", "We are at war with %s, yet muster only %s soldiers at home.", joinNames(enemies), FormatComma(home));
        } else if (incoming.len() == 0) {
            Briefing_add(&out, "warn", "envoys", "We remain at war with %s.", joinNames(enemies));
        }
    }

    // 2b. Naval blockade & starving armies in the field.
    {
        real sev;
        Str bID;
        NavalBlockadeSeverity(p, w, &sev, &bID);
        if (sev >= 0.18 && w->Nations.get(bID) != 0) {
            Str tone = "warn";
            if (sev >= 0.40 || p->IsIsland) {
                tone = "bad";
            }
            Briefing_add(&out, tone, "marshal", "Warships of %s are blockading our ports, cutting off sea trade, fisheries, and grain imports.", w->Nations.get(bID)->ShortName);
        }
    }
    for (int i = 0; i < mine.len(); i++) {
        Campaign *cp = mine[i];
        if (cp->SupplyLevel > 0 && cp->SupplyLevel < 60.0) {
            Nation *dfn = w->Nations.get(cp->DefenderID);
            Str tone = "warn";
            Str text = sfmt("Our army under %s against %s is running short of supplies in the field.", cp->GeneralName, dfn->ShortName);
            if (cp->SupplyLevel < 38.0) {
                tone = "bad";
                text = sfmt("Our army under %s against %s is starving in the field; soldiers are deserting unless supply lines are secured or it forages the countryside.", cp->GeneralName, dfn->ShortName);
            }
            BriefItem item;
            item.Tone = tone;
            item.Door = "marshal";
            item.Page = "field";
            item.Text = text;
            out.push(item);
        }
    }

    // 3. Food.
    GrainBalance gb = EstimateGrainBalance(p, w, 1.0, -1.0);
    if (p->GrainStores < 1 && gb.Net < 0) {
        Briefing_add(&out, "bad", "steward", "The public granaries stand empty and the coming harvest cannot feed the people; famine is certain unless grain is bought.");
    } else if (gb.Net < 0 && p->GrainStores + gb.Net < 0) {
        Briefing_add(&out, "bad", "steward", "The coming harvest will fall short of our needs, and the granaries hold too little to cover the dearth; buy grain before winter or hunger will follow.");
    } else if (gb.Net < 0) {
        Briefing_add(&out, "warn", "steward", "Our people consume more grain than our fields yield, though the granaries hold enough to see us through this year.");
    }

    // 4. Coin.
    if (p->Treasury <= 0) {
        Briefing_add(&out, "bad", "steward", "The treasury stands empty.");
    } else if (p->LastCoinNet < 0 && p->Treasury + p->LastCoinNet * 2 < 0) {
        Briefing_add(&out, "warn", "steward", "Outlay exceeds revenue; at this pace the treasury will be exhausted within two years.");
    }

    // 5. The long descent: upkeep against output, and what would ease it.
    WorksReport works = ReportOnWorks(w, p);
    Int stage = p->Greer.CollapseStage;
    if (seq(works.Tone, "bad") && stage >= 2) {
        Briefing_aboutWorks(&out, works, "bad", "The realm is in decline: upkeep outstrips all that we produce, leaving our roads, aqueducts, and public halls to decay.");
    } else if (seq(works.Tone, "bad")) {
        Briefing_aboutWorks(&out, works, "bad", "Maintaining our roads and public buildings now consumes more than the realm produces; left unaddressed, such overextension marks the onset of decline.");
    } else if (seq(works.Tone, "warn") && (stage >= 1 || p->Greer.Capital <= p->Greer.LastCapital - 0.5)) {
        Briefing_aboutWorks(&out, works, "warn", "Our revenues barely suffice to keep our roads and public works in repair; a single lean harvest would leave them to decay.");
    } else if (stage >= 2) {
        Briefing_aboutWorks(&out, works, "good", "The realm is recovering its footing; our yearly output once more covers the upkeep of our public works.");
    } else if (seq(works.Tone, "good") && seq(p->Policy.CapitalStance, "retrench")) {
        Briefing_aboutWorks(&out, works, "good", "Retrenchment has done its work: having relinquished our costliest obligations, we can readily maintain what remains.");
    }
    if (p->UrbanFree > 350.0 && AqueductCoverage(p) < 0.55) {
        BriefItem item;
        item.Tone = "warn";
        item.Door = "steward";
        item.Page = "works";
        item.Text = sfmt("Crowded quarters in %s are outgrowing our aqueducts and sewers; without fresh waterworks, fever and pestilence threaten.", p->Capital);
        out.push(item);
    } else if (p->GrainStores >= p->GranaryCapacity() * 0.92 && gb.Net >= 15.0) {
        BriefItem item;
        item.Tone = "";
        item.Door = "steward";
        item.Page = "granary";
        item.Text = "Our public granaries stand nearly full; surplus grain will spoil unless we sell excess, trade with grain-hungry realms, build granaries, or shift labor away from farming by resting the fields or chartering towns and workshops.";
        out.push(item);
    }

    // 6. Order.
    if (p->Stability < 25) {
        Briefing_add(&out, "bad", "steward", "The commons stand on the brink of revolt.");
    } else if (p->Stability < 40) {
        Briefing_add(&out, "warn", "steward", "Discontent stirs among the commons.");
    }
    if (p->SlaveUnrest >= 60) {
        Briefing_add(&out, "bad", "steward", "Servile insurrection threatens across the estates.");
    } else if (p->SlaveUnrest >= 45) {
        Briefing_add(&out, "warn", "steward", "Dangerous unrest simmers among the bound laborers.");
    }

    // 7. Faith.
    {
        Int total = w->TotalCapturedPriestsOf(p->ID);
        if (total > 0) {
            StrList holders;
            StrList ids = w->OrderedNationIDs();
            for (int i = 0; i < ids.len(); i++) {
                Str nid = ids[i];
                if (w->GetCapturedPriests(nid, p->ID) > 0) {
                    holders.push(w->Nations.get(nid)->ShortName);
                }
            }
            Briefing_add(&out, "bad", "envoys", "%ld of our priests languish in captivity in %s; every year they go unransomed deepens the anger of the temple.",
                         total, joinNames(holders));
        }
    }
    {
        ReligiousRequest *req = p->Religion.PendingRequest;
        if (req != 0) {
            if (req->Accepted) {
                Briefing_add(&out, "", "temple", "We are sworn to a sacred mandate: %s (%ld %s left).", req->Title, req->YearsLeft, plural(req->YearsLeft, "year", "years"));
            } else {
                Briefing_add(&out, "warn", "temple", "The priesthood petitions the throne: %s. The temple awaits your answer.", req->Title);
            }
        }
    }
    if (p->Religion.PriesthoodSatisfaction < 30) {
        Briefing_add(&out, "warn", "temple", "The priesthood is deeply estranged from the throne.");
    }

    // 7b. A rival's zealous faith among our own people.
    {
        StrList ids = w->OrderedNationIDs();
        for (int i = 0; i < ids.len(); i++) {
            Str nid = ids[i];
            Nation *other = w->Nations.get(nid);
            if (seq(nid, p->ID) || !other->Alive || w->IsAllied(p->ID, nid)) {
                continue;
            }
            real chance = FifthColumnChance(other, p);
            if (chance >= 0.15) {
                const ReligionSpec &faith = Religions(other->Religion.StateReligionID);
                Briefing_add(&out, "warn", "temple", "%.0f in every hundred of our people follow %s, the faith of %s. Should %s invade our borders, zealots within the walls may aid the enemy.",
                             p->Religion.FaithShares.get(faith.ID) * 100, FaithWords(faith.ID), other->ShortName, other->ShortName);
            }
        }
    }

    // 8. Our own armies abroad.
    for (int i = 0; i < mine.len(); i++) {
        Campaign *cp = mine[i];
        Nation *dfn = w->Nations.get(cp->DefenderID);
        if (cp->MarchYearsLeft > 0) {
            Briefing_add(&out, "", "marshal", "Our host of %s under %s marches toward %s; the road is long, and it will not reach the frontier before year's end.",
                         FormatComma(cp->TroopsCommitted), cp->GeneralName, dfn->ShortName);
            continue;
        }
        Briefing_add(&out, "", "marshal", "Our army of %s under %s is in the field against %s.",
                     FormatComma(cp->TroopsCommitted), cp->GeneralName, dfn->ShortName);
    }
    for (int i = 0; i < w->ReturningArmies.len(); i++) {
        const ReturningArmy &r = w->ReturningArmies[i];
        if (seq(r.NationID, p->ID)) {
            Briefing_add(&out, "", "marshal", "%s of our soldiers are on the homeward march from %s, due back in the spring.",
                         FormatComma(r.Troops), w->Nations.get(r.From)->ShortName);
        }
    }
    // PORT-NOTE: ReformTargetID is a *string in Go, nil when there is no reform; here it is a
    // Str, "" when there is none (see types.h).
    if (!sempty(p->ReformTargetID) && p->ReformYearsLeft > 0) {
        Briefing_add(&out, "", "marshal", "Reorganization of the army proceeds (%ld %s remaining).", p->ReformYearsLeft, plural(p->ReformYearsLeft, "year", "years"));
    }
    if (p->General.Loyalty < 38.0) {
        Str tone = "warn";
        if (p->General.Loyalty < 24.0) {
            tone = "bad";
        }
        BriefItem item;
        item.Tone = tone;
        item.Door = "marshal";
        item.Page = "officers";
        item.Text = sfmt("Gen. %s grows dangerously disaffected; without honors or a change of command, the cohorts may turn mutinous.", p->General.Name);
        out.push(item);
    }
    if (p->Deputy.Loyalty < 38.0) {
        Str tone = "warn";
        if (p->Deputy.Loyalty < 24.0) {
            tone = "bad";
        }
        BriefItem item;
        item.Tone = tone;
        item.Door = "marshal";
        item.Page = "officers";
        item.Text = sfmt("%s schemes in %s; leaving the capital unguarded invites factional intrigue.", p->Deputy.Titled(), p->Capital);
        out.push(item);
    }

    if (out.len() == 0) {
        Briefing_add(&out, "good", "", "Peace holds across the provinces, and the public granaries are well stocked.");
    }
    return out;
}

// ---------------------------------------------------------------------------
// Year-end story
// ---------------------------------------------------------------------------

// YearStart records the player's standing before a year is played out, for before/after lines.
// (The struct is in chronicle_types.h.)

// PORT-NOTE: the YearStart is made in the temporary arena (see the note at the top of this
// file), and so are its lists. It is captured before the year is played and read after it, so
// the front end must not call tmpReset in between; a TmpScope opened and closed in between does
// no harm, since it frees only what was made after it opened.
YearStart *CaptureYearStart(WorldState *w, Nation *p) {
    {
        TmpScope normScope;
        w->NormalizeProvinces();
    }
    YearStart *ys = new (tmpAlloc(sizeof(YearStart))) YearStart;
    ys->Treasury = p->Treasury;
    ys->Grain = p->GrainStores;
    ys->Stability = p->Stability;
    ys->Troops = p->StandingTroops;
    ys->Stage = p->Greer.CollapseStage;
    ys->Works = p->Greer.Capital;
    ys->Provinces = w->ProvincesControlledBy(p->ID);
    ys->Owners = provinceOwnersByName(w);
    ys->Enemies = w->EnemiesOf(p->ID).clone();
    ys->Alive = aliveIDs(w);
    return ys;
}

StrList aliveIDs(WorldState *w) {
    StrList out;
    StrList ids = w->AliveNationIDs();
    for (int i = 0; i < ids.len(); i++) {
        Str id = ids[i];
        out.push(id);
    }
    return out;
}

// PORT-NOTE: the map is an SMap<Str, 32> keyed by province name; the names are the literals of
// the province table, so the map need not keep its keys. An SMap's get returns a null pointer,
// not "", for a name it does not hold, so readers go through ownerByName below.
SMap<Str, 32> provinceOwnersByName(WorldState *w) {
    SMap<Str, 32> out;
    out.make();
    const ProvinceSpec *provinces = KalyriaProvinces();
    for (int i = 0; i < KalyriaProvinces_COUNT; i++) {
        const ProvinceSpec &pr = provinces[i];
        Str owner = pr.InitialOwner;
        if (w->ProvinceOwners.has(pr.ID)) {
            Str o = w->ProvinceOwners.get(pr.ID);
            if (!sempty(o)) {
                owner = o;
            }
        }
        out.set(pr.Name, owner);
    }
    return out;
}

// ownerByName is owners[name] as Go reads a map of strings: "" when the name is absent.
LOCAL Str ownerByName(const SMap<Str, 32> &owners, Str name) {
    int i = owners.find(name);
    if (i < 0) return "";
    return owners.vals[i];
}

Str TerrainPhrase(Str terrain) {
    if (seq(terrain, "plain")) {
        return "on the open plain";
    } else if (seq(terrain, "pass")) {
        return "in the mountain passes";
    } else if (seq(terrain, "hills")) {
        return "in the hills";
    } else if (seq(terrain, "river")) {
        return "at the river crossings";
    } else if (seq(terrain, "coastal")) {
        return "on the coast";
    } else if (seq(terrain, "siege")) {
        return "at the walls";
    }
    return "in the field";
}

Str lossPhrase(Int lost, Int captured) {
    if (lost <= 0) {
        return "no men";
    }
    Str s = scat3(FormatComma(lost), " ", plural(lost, "man", "men"));
    if (captured > 0) {
        s = scat(s, sfmt(" (%s taken captive)", FormatComma(captured)));
    }
    return s;
}

BattleStory battleStory(WorldState *w, Str pid, BattleResult br) {
    bool playerAttacks = seq(br.AttackerID, pid);
    Str foeID = br.AttackerID;
    Int myLost = br.DefenderLosses, myCap = br.DefenderCaptured, foeLost = br.AttackerLosses, foeCap = br.AttackerCaptured;
    if (playerAttacks) {
        foeID = br.DefenderID;
        myLost = br.AttackerLosses;
        myCap = br.AttackerCaptured;
        foeLost = br.DefenderLosses;
        foeCap = br.DefenderCaptured;
    }
    Str foe = w->Nations.get(foeID)->ShortName;
    bool won = (seq(br.WinnerSide, "attacker") == playerAttacks) && !seq(br.WinnerSide, "draw");

    BattleStory st;
    st.Chart = wholeBattle(foe, playerAttacks, br);
    Str turn = "";
    if (seq(br.WinnerSide, "draw")) {
        st.Outcome = "draw";
        st.Title = scat("Stalemate with ", foe);
        turn = "neither line would yield the ground";
    } else if (won && playerAttacks) {
        st.Outcome = "won";
        st.Title = scat("Victory over ", foe);
        turn = "we carried the field";
    } else if (won) {
        st.Outcome = "won";
        st.Title = scat(foe, " is thrown back");
        turn = "the invaders were driven back";
    } else if (playerAttacks) {
        st.Outcome = "lost";
        st.Title = scat("Defeat against ", foe);
        turn = "our host was driven from the field";
    } else {
        st.Outcome = "lost";
        st.Title = scat(foe, " breaks our defence");
        turn = "our defensive line was broken";
    }
    if (br.OverwhelmingVictory) {
        turn = scat(turn, ", the vanquished ranks dissolving into rout");
    }

    Str opening = scat("Our army met ", foe);
    if (!playerAttacks) {
        opening = scat("Our defenders met ", foe);
    }
    if (br.IsMeetingEngagement) {
        opening = scat3("Our vanguard collided with ", foe, " upon the march");
    }
    Str rounds = sfmt("%ld %s", br.RoundsFought, plural(br.RoundsFought, "round", "rounds"));
    st.Text = sfmt("%s %s. After %s of fighting, %s. Our losses numbered %s; theirs, %s.",
                   opening, TerrainPhrase(br.Terrain), rounds, turn, lossPhrase(myLost, myCap), lossPhrase(foeLost, foeCap));
    Int mySick = br.DefenderSick;
    if (playerAttacks) {
        mySick = br.AttackerSick;
    }
    if (mySick > 0) {
        st.Text = scat(st.Text, sfmt(" Camp sickness kept %s of our men out of the opening clash.", FormatComma(mySick)));
    }
    if (br.PlayerVisitedLate) {
        st.Text = scat(st.Text, " You rode onto the field only after the first engagement.");
    }

    if (!sempty(br.ModifiersSummary)) {
        st.Details.push(strimPrefix(br.ModifiersSummary, "Battle Factors -> "));
    }
    if (!sempty(br.NavalReport)) {
        st.Details.push(CleanNote(br.NavalReport));
    }
    for (int i = 0; i < br.RoundReports.len(); i++) {
        const BattleRoundReport &r = br.RoundReports[i];
        st.Details.push(r.Narrative);
    }
    return st;
}

// marchingOnUs reports whether the year's notes already say that the realm named at the start of
// a "dispatched" line has an army on the march toward the player.
bool marchingOnUs(StrList notes, Str dispatchLine) {
    Str who;
    Str rest;
    bool ok = cutStr(dispatchLine, " dispatched ", &who, &rest);
    if (!ok) {
        return false;
    }
    Str needle = scat3("from ", who, " is on the march toward us");
    for (int i = 0; i < notes.len(); i++) {
        Str n = notes[i];
        if (scontains(n, needle)) {
            return true;
        }
    }
    return false;
}

Str foreignBattleLine(WorldState *w, BattleResult br) {
    Str atk = w->Nations.get(br.AttackerID)->ShortName;
    Str dfn = w->Nations.get(br.DefenderID)->ShortName;
    Str where = TerrainPhrase(br.Terrain);
    if (seq(br.WinnerSide, "attacker")) {
        return sfmt("%s defeated %s %s.", atk, dfn, where);
    } else if (seq(br.WinnerSide, "defender")) {
        return sfmt("%s threw back an attack by %s %s.", dfn, atk, where);
    }
    return sfmt("%s and %s fought to a bloody stalemate %s.", atk, dfn, where);
}

const Str bookkeepingMarkers[] = {
    "End-of-year mustering",
    "Home militia toll",
    "Home militia stood down",
    "MILITIA CALLED OUT",
    "lightly wounded and scattered",
    "foreign slaves; Slave Unrest",
    "some of the public works were let go",
    "marched back to",
};
const int bookkeepingMarkers_COUNT = 8;

bool isBookkeeping(Str line) {
    for (int i = 0; i < bookkeepingMarkers_COUNT; i++) {
        Str m = bookkeepingMarkers[i];
        if (scontains(line, m)) {
            return true;
        }
    }
    return false;
}

// PORT-NOTE: this is the package's containsAny(s string, subs ...string), renamed because core.h
// and api.h each have a containsAny. The calls below that Go makes to it are written with core.h's
// containsAny(s, "A", "B", (Str)0), as README.md lays down for a call with a list of literals. It
// gives the same answer and makes no list for each call, which matters in rankMoment, called
// for every line of a chronicle that can be 2000 lines long.
bool containsAnyOf(Str s, const StrList &subs) {
    for (int i = 0; i < subs.len(); i++) {
        Str sub = subs[i];
        if (scontains(s, sub)) {
            return true;
        }
    }
    return false;
}

// rankPlayerNote_sided is the closure `sided` of rankPlayerNote.
LOCAL void rankPlayerNote_sided(bool playerActs, Int rank, Int *out1, Str *out2) {
    if (playerActs) {
        *out1 = rank;
        *out2 = "good";
        return;
    }
    *out1 = rank;
    *out2 = "bad";
}

// rankPlayerNote scores how much a line about the player's own realm matters (1 = most) and its tone.
void rankPlayerNote(Str raw, Nation *p, Int *out1, Str *out2) {
    Str body = reNationTag_ReplaceAllString(raw, "");
    Str m = reShoutPrefix_FindString(body);
    if (!sempty(m)) {
        body = sfrom(body, slen(m));
    }
    bool playerActs = shasPrefix(body, p->ShortName) || shasPrefix(body, p->Name) || shasPrefix(body, "You");
    if (scontains(raw, "REALM CONQUERED")) {
        if (scontains(raw, scat(p->Name, " has fallen"))) {
            *out1 = 1;
            *out2 = "bad";
            return;
        }
        *out1 = 1;
        *out2 = "good";
        return;
    } else if (containsAny(raw, "PROVINCE CONQUERED", "DECISIVE COLLAPSE", (Str)0)) {
        rankPlayerNote_sided(playerActs, 1, out1, out2);
        return;
    } else if (containsAny(raw, "FAMINE", "SLAVE UPRISING", "TREASURY EMPTY", "DECLINE", "MAINTENANCE CRISIS", "CONTRACTION", "MILITARY MUTINY", "PALACE COUP", (Str)0)) {
        *out1 = 1;
        *out2 = "bad";
        return;
    } else if (containsAny(raw, "VETERAN LAND CRISIS", "GENERAL FALLEN", (Str)0)) {
        *out1 = 2;
        *out2 = "bad";
        return;
    } else if (containsAny(raw, "CAPITAL INTRIGUE", (Str)0)) {
        *out1 = 2;
        *out2 = "warn";
        return;
    } else if (containsAny(raw, "OFFICER SUCCESSION", (Str)0)) {
        *out1 = 3;
        *out2 = "";
        return;
    } else if (scontains(raw, "failed three times running")) {
        *out1 = 2;
        *out2 = "good";
        return;
    } else if (scontains(raw, "FIFTH COLUMN")) {
        if (scontains(raw, scat("inside ", p->ShortName))) {
            *out1 = 1;
            *out2 = "bad";
            return;
        }
        *out1 = 1;
        *out2 = "good";
        return;
    } else if (scontains(raw, "RELIGIOUS STRIFE")) {
        *out1 = 2;
        *out2 = "bad";
        return;
    } else if (shasPrefix(raw, "MISSION:")) {
        *out1 = 2;
        *out2 = "warn";
        return;
    } else if (shasPrefix(raw, "SABOTAGE:")) {
        *out1 = 2;
        *out2 = "bad";
        return;
    } else if (shasPrefix(raw, "ENVOYS:")) {
        if (containsAny(raw, "swore a defensive alliance", "signed a trade pact", "brought gifts", "in ransom", (Str)0)) {
            *out1 = 3;
            *out2 = "good";
            return;
        }
        *out1 = 3;
        *out2 = "";
        return;
    } else if (scontains(raw, "is on the march toward us")) {
        *out1 = 2;
        *out2 = "warn";
        return;
    } else if (containsAny(raw, "spent the year on the march", "begun the long march home", "has come home from", (Str)0)) {
        *out1 = 3;
        *out2 = "";
        return;
    } else if (scontains(raw, "sued for peace") && scontains(raw, "refused")) {
        *out1 = 2;
        *out2 = "";
        return;
    } else if (containsAny(raw, "repulsed and withdrew", (Str)0)) {
        if (playerActs) {
            *out1 = 2;
            *out2 = "bad";
            return;
        }
        *out1 = 2;
        *out2 = "good";
        return;
    } else if (containsAny(raw, "RAID SUCCEEDED", "TEMPLE RAIDED", (Str)0)) {
        rankPlayerNote_sided(playerActs, 2, out1, out2);
        return;
    } else if (scontains(raw, "SICKNESS IN THE CAMP") || scontains(raw, "SHORTAGE IN CAMP")) {
        *out1 = 2;
        *out2 = "bad";
        return;
    } else if (scontains(raw, "NAVAL BLOCKADE")) {
        if (scontains(raw, scat("Warships of ", p->ShortName))) {
            *out1 = 2;
            *out2 = "good";
            return;
        }
        *out1 = 2;
        *out2 = "bad";
        return;
    } else if (containsAny(raw, "WAR DECLARED", "SURPRISE ATTACK", "CAPTIVE PRIESTS", "RELIGIOUS DISCORD", "ALLIANCE BROKEN", "ALLIANCE SHATTERED", "EXPOSED", "BLOW-BACK", "RETALIATION", (Str)0)) {
        *out1 = 2;
        *out2 = "bad";
        return;
    } else if (containsAny(raw, "PEACE", "ALLIANCE HONORED", "ALLIANCE FORGED", "LIBERATED", "RANSOMED", "FULFILLED", "RELIGIOUS REVIVAL", (Str)0)) {
        *out1 = 2;
        *out2 = "good";
        return;
    } else if (containsAny(raw, "plague", "Plague", "PLAGUE", "EARTHQUAKE", "pestilence", "locust", "Locust", (Str)0)) {
        *out1 = 2;
        *out2 = "bad";
        return;
    } else if (containsAny(raw, "BREAKTHROUGH", "REFORM COMPLETE", "discovered", "FLOOD", (Str)0)) {
        *out1 = 3;
        *out2 = "good";
        return;
    } else if (containsAny(raw, "PRIESTHOOD APPEAL", "request unanswered", "Priesthood request", (Str)0)) {
        *out1 = 3;
        *out2 = "warn";
        return;
    } else if (containsAny(raw, "drought", "Drought", "frost", "gales", "squalls", "crop failure", "debase", "restiveness", "protested", (Str)0)) {
        *out1 = 3;
        *out2 = "warn";
        return;
    } else if (containsAny(raw, "continues into the next season", (Str)0)) {
        *out1 = 3;
        *out2 = "";
        return;
    } else if (scontains(raw, " dispatched ") && scontains(raw, scat("against ", p->ShortName))) {
        *out1 = 4;
        *out2 = "warn";
        return;
    }
    *out1 = 4;
    *out2 = "";
}

Int rankWorldNote(Str raw) {
    if (containsAny(raw, "REALM CONQUERED", "fractured", (Str)0)) {
        return 0;
    } else if (containsAny(raw, "PROVINCE CONQUERED", "collapsed", "COLLAPSE", "fallen", "VICTOR'S PEACE", (Str)0)) {
        return 1;
    } else if (containsAny(raw, "WAR DECLARED", "ALLIANCE HONORED", "PEACE", "ALLIANCE SHATTERED", "ALLIANCE BROKEN", "SURPRISE ATTACK", "TRIBUTARY DEFIANCE", (Str)0)) {
        return 2;
    } else if (containsAny(raw, "DECLINE", "CRISIS", "FAMINE", "plague", "Plague", "PLAGUE", "EARTHQUAKE", "UPRISING", "FLOOD", "MILITARY MUTINY", "PALACE COUP", "GENERAL FALLEN", (Str)0)) {
        return 3;
    } else if (containsAny(raw, "FIFTH COLUMN", "RELIGIOUS STRIFE", "SICKNESS IN THE CAMP", "SHORTAGE IN CAMP", "NAVAL BLOCKADE", (Str)0)) {
        return 3;
    } else if (containsAny(raw, "ALLIANCE FORGED", "failed three times running", "SABOTAGE:", "MISSION:", (Str)0)) {
        return 5;
    } else if (scontains(raw, "sent envoys with gifts")) {
        return 7;
    } else if (containsAny(raw, " dispatched ", "secured passage", "PASSAGE", (Str)0)) {
        return 8;
    }
    return 6;
}

// (The struct rankedLine is in chronicle_types.h.)

Str fmtK(real v) { return sfmt("%.0fk", v); }

Str deltaTone(real before, real after, real slack) {
    if (after > before + slack) {
        return "good";
    } else if (after < before - slack) {
        return "bad";
    }
    return "";
}

// buildDeltas_one makes one Delta of the slice literal in buildDeltas.
LOCAL Delta buildDeltas_one(Str label, Str before, Str after, Str tone) {
    Delta d;
    d.Label = label;
    d.Before = before;
    d.After = after;
    d.Tone = tone;
    return d;
}

List<Delta> buildDeltas(YearStart *ys, WorldState *w, Nation *p) {
    if (ys == 0) {
        return List<Delta>();
    }
    List<Delta> ds;
    ds.push(buildDeltas_one("Treasury", FormatComma(realToInt(ys->Treasury)), FormatComma(realToInt(p->Treasury)), deltaTone(ys->Treasury, p->Treasury, 5)));
    ds.push(buildDeltas_one("Granaries", fmtK(ys->Grain), fmtK(p->GrainStores), deltaTone(ys->Grain, p->GrainStores, 5)));
    ds.push(buildDeltas_one("Army", FormatComma(ys->Troops), FormatComma(p->StandingTroops), deltaTone((real)ys->Troops, (real)p->StandingTroops, 250)));
    ds.push(buildDeltas_one("Order", sfmt("%.0f", ys->Stability), sfmt("%.0f", p->Stability), deltaTone(ys->Stability, p->Stability, 2)));
    ds.push(buildDeltas_one("Public works", sfmt("%.0f", ys->Works), sfmt("%.0f", p->Greer.Capital), deltaTone(ys->Works, p->Greer.Capital, 0.5)));
    Int now = (Int)w->ProvincesControlledBy(p->ID).len();
    if (now != (Int)ys->Provinces.len()) {
        ds.push(buildDeltas_one("Provinces", sfmt("%ld", (long)ys->Provinces.len()), sfmt("%ld", now),
                                deltaTone((real)ys->Provinces.len(), (real)now, 0)));
    }
    return ds;
}

// BuildStory_rankLess is the comparison of BuildStory's two sort.SliceStable calls: by rank.
LOCAL bool BuildStory_rankLess(const rankedLine &a, const rankedLine &b) { return a.rank < b.rank; }

// BuildStory assembles the year-end chronicle page from the engine's summary and a before/after comparison.
Story *BuildStory(WorldState *w, Nation *p, YearStart *ys, YearSummary sum) {
    w->NormalizeProvinces(); // the engine's province map can lag its counts until the map is next drawn
    Story *st = new (tmpAlloc(sizeof(Story))) Story;
    st->Climate = CleanNote(sum.ClimateAnnouncement);
    st->Deltas = buildDeltas(ys, w, p);
    st->Deputy = CleanLines(sum.DeputyReport);

    // Battles: the player's become short accounts, everyone else's one line of world news.
    // PORT-NOTE: foughtFoes is a map[string]bool used as a set of realm names; the keys are
    // the realms' ShortName strings, which live in the world.
    SMap<bool, 8> foughtFoes;
    foughtFoes.make();
    List<rankedLine> worldRanked;
    for (int i = 0; i < sum.BattleResults.len(); i++) {
        const BattleResult &br = sum.BattleResults[i];
        if (seq(br.AttackerID, p->ID) || seq(br.DefenderID, p->ID)) {
            st->Battles.push(battleStory(w, p->ID, br));
            foughtFoes.set(w->Nations.get(br.AttackerID)->ShortName, true);
            foughtFoes.set(w->Nations.get(br.DefenderID)->ShortName, true);
        } else {
            rankedLine rl;
            rl.rank = 4;
            rl.order = i;
            rl.line.Text = foreignBattleLine(w, br);
            worldRanked.push(rl);
        }
    }

    // The player's own realm.
    List<rankedLine> realm;
    StrList notes = sum.BattleNotes.clone();
    notes.append(sum.PlayerNotes);
    for (int i = 0; i < notes.len(); i++) {
        Str raw = notes[i];
        if (shasPrefix(raw, "  ->") && realm.len() > 0) {
            rankedLine *last = &realm[realm.len() - 1];
            last->line.Text = scat3(last->line.Text, " ", CleanNote(strimPrefix(strimSpace(raw), "->")));
            continue;
        }
        if (isBookkeeping(raw)) {
            st->Minor.push(firstPerson(CleanNote(raw), p->ShortName));
            continue;
        }
        Int rank;
        Str tone;
        rankPlayerNote(raw, p, &rank, &tone);
        if (rank == 4 && seq(tone, "warn") && marchingOnUs(notes, raw)) {
            // "X dispatched N troops against us" repeats "An army from X is on the march toward us".
            st->Minor.push(firstPerson(CleanNote(raw), p->ShortName));
            continue;
        }
        if (rank == 4 && seq(tone, "warn")) {
            // "X dispatched N troops against us" is already told by the battle account.
            bool redundant = false;
            for (int k = 0; k < foughtFoes.len(); k++) {
                Str foe = foughtFoes.keys[k];
                if (shasPrefix(raw, foe)) {
                    redundant = true;
                }
            }
            if (redundant) {
                st->Minor.push(firstPerson(CleanNote(raw), p->ShortName));
                continue;
            }
        }
        Str text = firstPerson(CleanNote(raw), p->ShortName);
        Str plain;
        bool ok;
        plainDecline(raw, "", &plain, &ok);
        if (ok) {
            text = plain;
        }
        rankedLine rl;
        rl.rank = rank;
        rl.order = i;
        rl.line.Tone = tone;
        rl.line.Text = text;
        realm.push(rl);
    }
    sortStable(realm.p, realm.len(), BuildStory_rankLess);
    const int maxRealm = 5;
    for (int i = 0; i < realm.len(); i++) {
        const rankedLine &r = realm[i];
        if (i < maxRealm) {
            st->Realm.push(r.line);
        } else {
            st->Minor.push(r.line.Text);
        }
    }

    // The wider world.
    for (int i = 0; i < sum.WorldNews.len(); i++) {
        Str raw = sum.WorldNews[i];
        if (containsAny(raw, "VICTORY FOR", "STALEMATE", (Str)0)) {
            continue; // told from the structured battle results above
        }
        Str text = CleanNote(raw);
        Str tag = reNationTag_FindString(raw);
        if (!sempty(tag)) {
            Str plain;
            bool ok;
            plainDecline(raw, trimCutset(strimSpace(tag), "[]"), &plain, &ok);
            if (ok) {
                text = plain;
            }
        }
        rankedLine rl;
        rl.rank = rankWorldNote(raw);
        rl.order = 100 + i;
        rl.line.Text = text;
        worldRanked.push(rl);
    }
    sortStable(worldRanked.p, worldRanked.len(), BuildStory_rankLess);
    const int maxWorld = 4;
    for (int i = 0; i < worldRanked.len(); i++) {
        const rankedLine &r = worldRanked[i];
        if (i < maxWorld && r.rank < 8) {
            st->World.push(r.line);
        } else {
            st->WorldMore.push(r.line.Text);
        }
    }

    st->Headline = storyHeadline(w, p, ys, sum, st);
    return st;
}

// BuildCLIStory builds only the Headline and Deltas that CLI::printYearSummary reads, avoiding
// CleanNote allocations across every chronicle line on memory-constrained targets.
Story *BuildCLIStory(WorldState *w, Nation *p, YearStart *ys, YearSummary sum) {
    {
        TmpScope normScope;
        w->NormalizeProvinces();
    }
    Story *st = new (tmpAlloc(sizeof(Story))) Story;
    st->Deltas = buildDeltas(ys, w, p);
    for (int i = 0; i < sum.BattleResults.len(); i++) {
        const BattleResult &br = sum.BattleResults[i];
        if (seq(br.AttackerID, p->ID) || seq(br.DefenderID, p->ID)) {
            st->Battles.push(battleStory(w, p->ID, br));
        }
    }
    st->Headline = storyHeadline(w, p, ys, sum, st);
    return st;
}

Str storyHeadline(WorldState *w, Nation *p, YearStart *ys, YearSummary sum, Story *st) {
    if (!p->Alive) {
        Nation *by = w->Nations.get(p->ConqueredBy);
        if (by != 0) {
            return sfmt("%s falls to %s", p->Capital, by->ShortName);
        }
        return scat("The fall of ", p->ShortName);
    }
    if (ys != 0) {
        for (int i = 0; i < ys->Alive.len(); i++) {
            Str id = ys->Alive[i];
            Nation *n = w->Nations.get(id);
            if (n != 0 && !n->Alive && seq(n->ConqueredBy, p->ID)) {
                return scat(n->ShortName, " is conquered");
            }
        }
        SMap<Str, 32> nowOwners = provinceOwnersByName(w);
        StrList lost, gained;
        Str lostTo = "", gainedFrom = "";
        const ProvinceSpec *provinces = KalyriaProvinces();
        for (int i = 0; i < KalyriaProvinces_COUNT; i++) {
            const ProvinceSpec &pr = provinces[i];
            Str was = ownerByName(ys->Owners, pr.Name), is = ownerByName(nowOwners, pr.Name);
            if (seq(was, p->ID) && !seq(is, p->ID)) {
                lost.push(pr.Name);
                Nation *n = w->Nations.get(is);
                if (n != 0) {
                    lostTo = n->ShortName;
                }
            }
            if (!seq(was, p->ID) && seq(is, p->ID)) {
                gained.push(pr.Name);
                Nation *n = w->Nations.get(was);
                if (n != 0) {
                    gainedFrom = n->ShortName;
                }
            }
        }
        if (lost.len() == 1 && !sempty(lostTo)) {
            return sfmt("%s is lost to %s", lost[0], lostTo);
        } else if (lost.len() > 0) {
            return sfmt("%d provinces are lost", lost.len());
        } else if (gained.len() == 1 && !sempty(gainedFrom)) {
            return sfmt("%s is taken from %s", gained[0], gainedFrom);
        } else if (gained.len() > 0) {
            return sfmt("%d provinces are won", gained.len());
        }

        StrList nowEnemies = w->EnemiesOf(p->ID);
        StrList newWars, ended;
        for (int i = 0; i < nowEnemies.len(); i++) {
            Str e = nowEnemies[i];
            if (!slContains(ys->Enemies, e)) {
                newWars.push(w->Nations.get(e)->ShortName);
            }
        }
        for (int i = 0; i < ys->Enemies.len(); i++) {
            Str e = ys->Enemies[i];
            if (!slContains(nowEnemies, e) && w->Nations.get(e)->Alive) {
                ended.push(w->Nations.get(e)->ShortName);
            }
        }
        if (newWars.len() > 0) {
            return scat("War with ", joinNames(newWars));
        }
        if (ended.len() > 0) {
            return scat("Peace with ", joinNames(ended));
        }
        if (p->Greer.CollapseStage > ys->Stage) {
            if (p->Greer.CollapseStage == 1) {
                return "The realm is overextended";
            }
            return "The decline deepens";
        }
        if (p->Greer.CollapseStage < ys->Stage) {
            return "The realm recovers";
        }
    }
    {
        int n = st->Battles.len();
        if (n > 0) {
            return st->Battles[n - 1].Title;
        }
    }
    StrList allNotes = sum.PlayerNotes.clone();
    allNotes.append(sum.BattleNotes);
    Str all = sjoin(allNotes, "\n");
    if (scontains(all, "FAMINE")) {
        return scat("Famine in ", p->ShortName);
    } else if (scontains(all, "SLAVE UPRISING")) {
        return "The slaves rise";
    } else if (containsAny(all, "plague", "Plague", "PLAGUE", "pestilence", (Str)0)) {
        return scat("Plague in ", p->ShortName);
    } else if (scontains(all, "EARTHQUAKE")) {
        return "The earth shakes";
    } else if (scontains(all, "TREASURY EMPTY")) {
        return "The treasury is empty";
    } else if (containsAny(all, "RAID SUCCEEDED", "TEMPLE RAIDED", (Str)0)) {
        return "Raiders cross the border";
    } else if (scontains(all, "FLOOD")) {
        return "The great flood";
    } else if (scontains(all, "BREAKTHROUGH")) {
        return "A breakthrough for our scholars";
    } else if (containsAny(all, "drought", "Drought", "frost", "crop failure", (Str)0)) {
        return "A hard harvest";
    }
    return "A quiet year";
}

// ---------------------------------------------------------------------------
// Epitaph
// ---------------------------------------------------------------------------

Int rankMoment(Str raw) {
    if (containsAny(raw, "REALM CONQUERED", "PROVINCE CONQUERED", "VICTOR'S PEACE", "collapsed", "fractured", "ascend", (Str)0)) {
        return 1;
    } else if (containsAny(raw, "WAR DECLARED", "PEACE", "SURPRISE ATTACK", "DECLINE", "MAINTENANCE CRISIS", "FAMINE", "SLAVE UPRISING", (Str)0)) {
        return 2;
    } else if (containsAny(raw, "VICTORY FOR", "STALEMATE", (Str)0)) {
        return 9;
    } else if (containsAny(raw, "ALLIANCE", "BREAKTHROUGH", "REFORM COMPLETE", "EARTHQUAKE", "plague", "Plague", (Str)0)) {
        return 3;
    }
    return 9;
}

// moment is the struct type declared inside BuildEpitaph in Go (a type used in a List must be
// declared at file scope).
struct moment {
    Int rank, order;
    Str text;

    moment() : rank(0), order(0), text("") {}
};

LOCAL bool BuildEpitaph_rankLess(const moment &a, const moment &b) { return a.rank < b.rank; }
LOCAL bool BuildEpitaph_orderLess(const moment &a, const moment &b) { return a.order < b.order; }

// BuildEpitaph_momentText is the text Go gives a moment: the chronicle line with what follows its
// "Year N: " cleaned, or the line as it stands when it has no such prefix.
LOCAL Str BuildEpitaph_momentText(Str raw) {
    Str text = raw;
    Str m = reYearPrefix_FindString(raw);
    if (!sempty(m)) {
        Str body = CleanNote(sfrom(raw, slen(m)));
        Str plain;
        bool ok;
        plainDecline(raw, "", &plain, &ok);
        if (ok) {
            body = plain;
        }
        text = scat(m, body);
    }
    return text;
}

// BuildEpitaph writes the closing page of a chronicle: a verdict, then-and-now, and the reign's key moments.
Epitaph *BuildEpitaph(WorldState *w, Nation *p) {
    w->NormalizeProvinces();
    // PORT-NOTE: Go's CreateInitialNations returns a new map of realms; here it fills a table,
    // which frees its realms when this function returns. Everything wanted of `start` is read
    // into locals or formatted before then.
    NationTable initial;
    CreateInitialNations(&initial);
    Nation *start = initial.get(p->ID);
    // The world's year has already moved on past the last one played.
    Epitaph *ep = new (tmpAlloc(sizeof(Epitaph))) Epitaph;
    ep->Year = imax(1, w->Year - 1);
    Int startProv = start->Provinces, nowProv = (Int)w->ProvincesControlledBy(p->ID).len();
    real startPop = start->TotalPopulation(), nowPop = p->TotalPopulation();

    if (!p->Alive) {
        ep->Title = scat("The Last Ruler of ", p->ShortName);
    } else if (nowProv >= startProv + 3) {
        ep->Title = "The Conqueror";
    } else if (nowProv > startProv && p->Greer.CollapseStage <= 1) {
        ep->Title = "The Builder";
    } else if (nowProv >= startProv && p->Greer.CollapseStage == 0 && p->Stability >= 55) {
        ep->Title = "The Good Steward";
    } else if (nowProv < startProv || p->Greer.CollapseStage >= 3) {
        ep->Title = "The Diminished";
    } else {
        ep->Title = "The Survivor";
    }

    SB sb;
    if (!p->Alive) {
        sb.add(FallVerdict(w, p, ep->Year));
    } else {
        sb.addf("%s endured. ", p->Name);
        if (nowProv > startProv) {
            sb.addf("Its dominion grew from %ld provinces to %ld. ", startProv, nowProv);
        } else if (nowProv < startProv) {
            sb.addf("Its territory shrank from %ld provinces to %ld. ", startProv, nowProv);
        } else {
            sb.addf("It held fast to the %ld provinces you inherited. ", nowProv);
        }
        if (nowPop > startPop * 1.08) {
            sb.add("Its people are more numerous than at your accession. ");
        } else if (nowPop < startPop * 0.92) {
            sb.add("Its people are fewer than when you took up the rule. ");
        }
        switch (p->Greer.CollapseStage) {
        case 0:
            sb.add("Its roads, aqueducts, and granaries remain sound, well within the means of the land to sustain.");
            break;
        case 1:
            sb.add("Its public works now stand at the outer limit of what the land can sustain.");
            break;
        default:
            sb.add("Yet its works now exceed what the land can maintain, leaving the first marks of ruin across the provinces.");
            break;
        }
    }
    ep->Verdict = sb.str();

    {
        EpitaphRow row;
        row.Label = "Provinces";
        row.Then = sfmt("%ld", startProv);
        row.Now = sfmt("%ld", nowProv);
        ep->Rows.push(row);
        row.Label = "People";
        row.Then = fmtK(startPop);
        row.Now = fmtK(nowPop);
        ep->Rows.push(row);
        row.Label = "Condition";
        row.Then = StageLabel(0);
        row.Now = StageLabel(p->Greer.CollapseStage);
        ep->Rows.push(row);
        row.Label = "Renown";
        row.Then = sfmt("%.0f", start->Prestige);
        row.Now = sfmt("%.0f", p->Prestige);
        ep->Rows.push(row);
    }

    // PORT-NOTE: Go cleans each moment's text as it gathers it and then keeps five. Here each
    // moment holds the raw chronicle line while they are gathered and sorted, and only the five
    // that are kept are cleaned (BuildEpitaph_momentText). The text is a function of the raw
    // line alone and the two sorts look only at rank and order, so the result is the same; a
    // long chronicle no longer fills the temporary arena with cleaned lines that are thrown away.
    List<moment> ms;
    for (int i = 0; i < w->Chronicle.len(); i++) {
        Str raw = w->Chronicle[i];
        if (!scontains(raw, p->ShortName) && !scontains(raw, p->Name) && !scontains(raw, "You ")) {
            continue;
        }
        Int r = rankMoment(raw);
        if (r < 9) {
            moment m;
            m.rank = r;
            m.order = i;
            m.text = raw;
            ms.push(m);
        }
    }
    sortStable(ms.p, ms.len(), BuildEpitaph_rankLess);
    const int maxMoments = 5;
    if (ms.len() > maxMoments) {
        ms = ms.slice(0, maxMoments);
    }
    sortStable(ms.p, ms.len(), BuildEpitaph_orderLess);
    for (int i = 0; i < ms.len(); i++) {
        const moment &m = ms[i];
        ep->Moments.push(BuildEpitaph_momentText(m.text));
    }
    return ep;
}

const Str collapseStageNames[] = {
    "Prosperous / Stable",
    "Overextended",
    "Maintenance Crisis",
    "Imperial Decline I",
    "Imperial Decline II",
    "Deep Contraction",
};
const int collapseStageNames_COUNT = 6;

// StageLabel names how far a realm has gone down the long descent.
Str StageLabel(Int stage) { return collapseStageNames[imin(imax(stage, 0), collapseStageNames_COUNT - 1)]; }

// ---------------------------------------------------------------------------
// battlechart.go
// ---------------------------------------------------------------------------

// Host is one army in a battle chart. Everyone it began with is still in the ranks, sick, or lost, and
// those lost since the chart was last shown are counted as fallen or captured.
// BattleChart sets the two armies against each other, in numbers.
// (These structs are in chronicle_types.h.)

// RoundChart_host is the closure `host` of RoundChart.
LOCAL Host RoundChart_host(Str name, const BattleSideState &s) {
    Host h;
    h.Name = name;
    h.Began = imax(s.InitialTroops, s.Troops + s.Sick);
    h.Now = s.Troops;
    h.Sick = s.Sick;
    h.Morale = s.Morale;
    h.MoraleWas = s.Morale;
    return h;
}

// RoundChart_tally is the closure `tally` of RoundChart.
LOCAL void RoundChart_tally(Host *h, Int ready, Int lost, Int captured, real moraleWas) {
    h->Captured = imin(captured, lost);
    h->Fallen = lost - h->Captured;
    h->Rejoined = imax(0, h->Now - (ready - lost));
    h->MoraleWas = moraleWas;
}

// RoundChart shows the armies as they stand, and what the round just fought cost them.
BattleChart *RoundChart(BattleSideState me, BattleSideState foe, List<BattleRoundReport> fought) {
    BattleChart *c = new (tmpAlloc(sizeof(BattleChart))) BattleChart;
    c->Title = "The armies face each other";
    c->Morale = true;
    c->Ours = RoundChart_host("Our army", me);
    c->Theirs = RoundChart_host(foe.Name, foe);
    if (fought.len() == 0) {
        return c;
    }
    BattleRoundReport r = fought[fought.len() - 1];
    c->Fought = true;
    c->Caption = r.Narrative;
    Host *mine = &c->Ours, *other = &c->Theirs;
    if (me.IsDefender) {
        Host *swap = mine;
        mine = other;
        other = swap;
    }
    // mine is now the attacker's side of the chart, and other the defender's.
    RoundChart_tally(mine, r.AttackerReady, r.AttackerLost, r.AttackerCaptured, r.AttackerMoraleWas);
    RoundChart_tally(other, r.DefenderReady, r.DefenderLost, r.DefenderCaptured, r.DefenderMoraleWas);

    Str ourEdge = "attacker", theirEdge = "defender";
    if (me.IsDefender) {
        Str swap = ourEdge;
        ourEdge = theirEdge;
        theirEdge = swap;
    }
    if (seq(r.Edge, ourEdge)) {
        c->Title = sfmt("We had the better of round %ld", r.RoundNum);
    } else if (seq(r.Edge, theirEdge)) {
        c->Title = sfmt("%s had the better of round %ld", foe.Name, r.RoundNum);
    } else {
        c->Title = sfmt("Neither side gained in round %ld", r.RoundNum);
    }
    return c;
}

// ResultChart shows what a whole battle cost both armies.
BattleChart *ResultChart(WorldState *w, Str pid, BattleResult br) {
    BattleStory st = battleStory(w, pid, br);
    BattleChart *c = new (tmpAlloc(sizeof(BattleChart))) BattleChart;
    *c = *st.Chart;
    c->Title = st.Title;
    c->Caption = st.Text;
    return c;
}

// wholeBattle_host is the closure `host` of wholeBattle.
LOCAL Host wholeBattle_host(Int began, Int lost, Int captured) {
    captured = imin(captured, lost);
    Host h;
    h.Began = began;
    h.Now = imax(0, began - lost);
    h.Fallen = lost - captured;
    h.Captured = captured;
    return h;
}

BattleChart *wholeBattle(Str foe, bool playerAttacks, BattleResult br) {
    Host atk = wholeBattle_host(br.AttackerInitial, br.AttackerLosses, br.AttackerCaptured);
    Host dfn = wholeBattle_host(br.DefenderInitial, br.DefenderLosses, br.DefenderCaptured);
    BattleChart *c = new (tmpAlloc(sizeof(BattleChart))) BattleChart;
    c->Fought = true;
    c->Ours = dfn;
    c->Theirs = atk;
    if (playerAttacks) {
        c->Ours = atk;
        c->Theirs = dfn;
    }
    c->Ours.Name = "Our army";
    c->Theirs.Name = foe;
    return c;
}
