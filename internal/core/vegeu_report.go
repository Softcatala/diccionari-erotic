package core

import (
	"fmt"
	"regexp"
	"strings"
)

// VegeuRef is one cross-reference phrase extracted from a "Vegeu …" mention.
type VegeuRef struct {
	EntryTitle string // dictionary lema containing the reference
	Phrase     string // target phrase as written (trimmed)
}

var (
	vegeuStartRe = regexp.MustCompile(`(?i)vegeu\b`)
	// Span after Vegeu ends at a definition break or end of content.
	vegeuSpanEndRe = regexp.MustCompile(`(?i)<br>|//`)
)

var ignoredVegeuRefs = map[string]bool{
	"entrar\x00el text anterior on es parla d'eixir de Xiva, és a dir, lliurar-se de ser banyut)": true,
}

// UnresolvedVegeuRefs returns all "Vegeu …" target phrases that do not resolve
// to a dictionary entry or numbered subentry (same rules as content linking).
// Phrases may include a tematic-style {link override}; braces are shown only in
// the report when the override is what failed (or is present).
func UnresolvedVegeuRefs() []VegeuRef {
	var out []VegeuRef
	seen := make(map[string]bool) // entry\0phrase to de-dupe per lema
	for _, entry := range AllEntries {
		for _, t := range vegeuTargetsInContent(entry.Content) {
			if resolveEntrySlug(t.lookup) != "" {
				continue
			}
			label := t.display
			if t.override != "" {
				label = t.display + " {" + t.override + "}"
			}
			key := entry.DisplayTitle + "\x00" + label
			if ignoredVegeuRefs[key] {
				continue
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, VegeuRef{
				EntryTitle: entry.DisplayTitle,
				Phrase:     label,
			})
		}
	}
	return out
}

// SelfVegeuRefs returns Vegeu references that resolve to the entry containing them.
func SelfVegeuRefs() []VegeuRef {
	var out []VegeuRef
	seen := make(map[string]bool)
	for _, entry := range AllEntries {
		for _, t := range vegeuTargetsInContent(entry.Content) {
			if resolveEntrySlug(t.lookup) != entry.Slug {
				continue
			}
			label := t.display
			if t.override != "" {
				label += " {" + t.override + "}"
			}
			key := entry.DisplayTitle + "\x00" + label
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, VegeuRef{EntryTitle: entry.DisplayTitle, Phrase: label})
		}
	}
	return out
}

// vegeuTarget is one cross-ref phrase with optional {override} lookup name.
type vegeuTarget struct {
	display  string
	override string
	lookup   string
}

// vegeuTargetsInContent extracts link targets from Vegeu cross-references.
func vegeuTargetsInContent(content string) []vegeuTarget {
	var out []vegeuTarget
	for _, loc := range vegeuStartRe.FindAllStringIndex(content, -1) {
		start := loc[1] // after "Vegeu"
		rest := content[start:]
		// Parenthetical bibliographic citations such as "vegeu <em>...</em>"
		// are not cross-reference lists.
		if strings.HasPrefix(strings.TrimSpace(rest), "<em>") {
			continue
		}
		if end := vegeuSpanEndRe.FindStringIndex(rest); end != nil {
			rest = rest[:end[0]]
		}
		out = append(out, vegeuTargetsInSpan(rest)...)
	}
	return out
}

func makeVegeuTarget(display, override string) vegeuTarget {
	display = strings.TrimSpace(display)
	if len(display) >= 6 && strings.EqualFold(display[:6], "vegeu ") {
		display = strings.TrimSpace(display[6:])
	}
	display = strings.TrimSpace(strings.TrimRight(display, "."))
	if d, o := parseBraceOverride(display); o != "" || d != display {
		display = d
		if override == "" {
			override = o
		}
	}
	return vegeuTarget{
		display:  display,
		override: override,
		lookup:   stripTags(lookupNameForLink(display, override)),
	}
}

func vegeuTargetsInSpan(span string) []vegeuTarget {
	// Prefer <strong> targets (usual dictionary style). Word often splits one
	// phrase across consecutive <strong> tags; join those before comma-splitting.
	strongLocs := strongTagRe.FindAllStringSubmatchIndex(span, -1)
	if len(strongLocs) > 0 {
		type block struct {
			text string
			end  int // index in span after the last </strong> of this block
		}
		var blocks []block
		var buf strings.Builder
		blockEnd := 0
		flush := func() {
			if buf.Len() == 0 {
				return
			}
			blocks = append(blocks, block{text: buf.String(), end: blockEnd})
			buf.Reset()
		}
		prevEnd := -1
		for _, loc := range strongLocs {
			fullStart, fullEnd, innerStart, innerEnd := loc[0], loc[1], loc[2], loc[3]
			inner := span[innerStart:innerEnd]
			if prevEnd >= 0 && strings.TrimSpace(span[prevEnd:fullStart]) == "" {
				buf.WriteString(span[prevEnd:fullStart])
				buf.WriteString(inner)
			} else {
				flush()
				buf.WriteString(inner)
			}
			prevEnd = fullEnd
			blockEnd = fullEnd
		}
		flush()

		var targets []vegeuTarget
		for _, bl := range blocks {
			// {override} after this strong block (before the next content).
			override, _ := consumeBraceOverride(span, bl.end)
			whole := makeVegeuTarget(bl.text, override)
			if resolveEntrySlug(whole.lookup) != "" {
				targets = append(targets, whole)
				continue
			}
			// Only the last comma segment gets the trailing brace override.
			parts := strings.Split(bl.text, ",")
			for pi, part := range parts {
				o := ""
				if pi == len(parts)-1 {
					o = override
				}
				t := makeVegeuTarget(part, o)
				if t.display == "" || strings.Trim(t.display, " .") == "" {
					continue
				}
				targets = append(targets, t)
			}
		}
		return targets
	}

	// Plain text: Vegeu <phrase> [{override}].
	plain := strings.TrimSpace(stripTags(span))
	plain = strings.TrimSpace(strings.TrimRight(plain, "."))
	if plain == "" {
		return nil
	}
	t := makeVegeuTarget(plain, "")
	if t.display == "" {
		return nil
	}
	return []vegeuTarget{t}
}

func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// FormatUnresolvedVegeuReport returns a human-readable report of unresolved refs.
func FormatUnresolvedVegeuReport(refs []VegeuRef) string {
	if len(refs) == 0 {
		return "All Vegeu cross-references resolve to a dictionary entry.\n"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Found %d unresolved Vegeu cross-reference(s):\n\n", len(refs))
	for _, r := range refs {
		fmt.Fprintf(&b, "  %s\n    Vegeu %s\n", r.EntryTitle, r.Phrase)
	}
	return b.String()
}

// FormatSelfVegeuReport returns a human-readable report of self-references.
func FormatSelfVegeuReport(refs []VegeuRef) string {
	if len(refs) == 0 {
		return "No self-referencing Vegeu cross-references found.\n"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Found %d self-referencing Vegeu cross-reference(s):\n\n", len(refs))
	for _, r := range refs {
		fmt.Fprintf(&b, "  %s\n    Vegeu %s\n", r.EntryTitle, r.Phrase)
	}
	return b.String()
}
