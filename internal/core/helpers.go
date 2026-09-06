package core

import (
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"log"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/softcatala/diccionari-erotic/data"
)

// accentReplacer strips vowel accents only. ç is kept distinct from c for search;
// letter browsing maps ç → c separately in entryFirstLetter.
var accentReplacer = strings.NewReplacer(
	"à", "a",
	"è", "e", "é", "e",
	"í", "i", "ï", "i",
	"ò", "o", "ó", "o",
	"ú", "u", "ü", "u",
)

// sortAccentReplacer is accentReplacer plus ç → c for sort keys (Catalan alphabet).
var sortAccentReplacer = strings.NewReplacer(
	"à", "a",
	"è", "e", "é", "e",
	"í", "i", "ï", "i",
	"ò", "o", "ó", "o",
	"ú", "u", "ü", "u",
	"ç", "c",
)

// trailingNumberRe matches a title that ends with an optional space and one or more digits.
var trailingNumberRe = regexp.MustCompile(`^(.*?)\s*(\d+)$`)

var numberedSubentryStartRe = regexp.MustCompile(`(?:^|<br>)\s*\d+\s*`)

// numberedSubentryBeforeStrongRe matches when a <strong> is the headword of a numbered sense.
var numberedSubentryBeforeStrongRe = regexp.MustCompile(`(?:^|<br>)\s*\d+\s*$`)

var leadingStrongTextRe = regexp.MustCompile(`^\s*<strong>\s*([^<]*?)\s*</strong>`)

var strongTagRe = regexp.MustCompile(`(?is)<strong>(.*?)</strong>`)

// plainVegeuRe matches untagged "Vegeu …" cross-references up to '.' or '<'.
// May include a trailing {link override} before the period.
var plainVegeuRe = regexp.MustCompile(`(?i)Vegeu\s+([^<.]+)`)

// braceOverrideRe matches tematic-style {link target} markup (not shown in output).
var braceOverrideRe = regexp.MustCompile(`\{([^}]+)\}`)

// braceOverrideAtRe matches optional whitespace + {target} at the start of a string.
var braceOverrideAtRe = regexp.MustCompile(`^(\s*)\{([^}]+)\}`)

// FormatTitleHTML returns the title as HTML with any trailing number wrapped in <sup>.
func FormatTitleHTML(title string) template.HTML {
	m := trailingNumberRe.FindStringSubmatch(title)
	if m == nil {
		return template.HTML(template.HTMLEscapeString(title))
	}
	return template.HTML(template.HTMLEscapeString(m[1]) + "<sup>" + m[2] + "</sup>")
}

// FormatTitlePlain returns the title with a space before any trailing number (for <title> tags).
func FormatTitlePlain(title string) string {
	m := trailingNumberRe.FindStringSubmatch(title)
	if m == nil {
		return title
	}
	return m[1] + " " + m[2]
}

// NormalizeTitle returns a lowercase, accent-stripped sort key (ç maps to c).
func NormalizeTitle(s string) string {
	return sortAccentReplacer.Replace(strings.ToLower(s))
}

// NormalizeSearchText returns a lowercase, accent-stripped search key.
// ç is kept as ç so it does not match plain c (and vice versa).
// Must stay in sync with js/autocomplete.js normalizeSearchText.
func NormalizeSearchText(s string) string {
	return accentReplacer.Replace(strings.ToLower(s))
}

// normalizeLookupName returns a normalized version of the lookup name,
// cleaning up HTML entities, non-breaking spaces, smart quotes, redundant whitespace,
// trailing dots, and normalizing accents and casing.
func normalizeLookupName(s string) string {
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.ReplaceAll(s, "’", "'")
	s = strings.Join(strings.Fields(s), " ")
	s = strings.Trim(s, ".")
	return NormalizeTitle(s)
}

// numberedStrongSubentries extracts text from within numbered bold (strong) subentries
// found inside the content.
func numberedStrongSubentries(content string) []string {
	var subentries []string
	for _, loc := range numberedSubentryStartRe.FindAllStringIndex(content, -1) {
		rest := content[loc[1]:]
		parts := []string{}
		for {
			m := leadingStrongTextRe.FindStringSubmatchIndex(rest)
			if m == nil {
				break
			}
			part := strings.TrimSpace(rest[m[2]:m[3]])
			if part != "" {
				parts = append(parts, part)
			}
			rest = rest[m[1]:]
		}
		if len(parts) > 0 {
			subentries = append(subentries, strings.Join(parts, " "))
		}
	}
	return subentries
}

// entryFirstLetter returns the lowercase letter used to group an entry in letter browsing.
// Scans past any leading non-letter characters (e.g. '-') to find the first actual letter.
// Maps ç → c (Catalan convention: ç is not a separate letter).
// Returns "" if no letter is found.
func entryFirstLetter(normalizedTitle string) string {
	for _, r := range normalizedTitle {
		if unicode.IsLetter(r) {
			if r == 'ç' {
				return "c"
			}
			return string(r)
		}
	}
	return ""
}

// GetServerAddress returns the server address from the PORT env variable.
func GetServerAddress() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "80"
	}
	return ":" + port
}

// Init loads all application data and initializes templates.
// This function should be called once at startup by both the server and generator.
func Init() error {
	err := LoadDataFromFS(data.FS, "dictionary.json")
	if err != nil {
		return fmt.Errorf("failed to load data: %w", err)
	}

	log.Printf("Loaded %d entries.\n", len(AllEntries))

	err = LoadTematicDataFromFS(data.FS, "tematic.json")
	if err != nil {
		return fmt.Errorf("failed to load tematic data: %w", err)
	}

	log.Printf("Loaded %d tematic rows.\n", len(AllTematicRows))

	funcMap := template.FuncMap{
		"upper": strings.ToUpper,
	}
	MainTemplate, err = template.New("main.html").Funcs(funcMap).ParseFS(templateFS, "templates/*.html", "templates/partials/*.html")
	if err != nil {
		return fmt.Errorf("failed to initialize templates: %w", err)
	}

	return nil
}

// LoadDataFromFS loads and processes all dictionary data from a filesystem.
// It populates the global variables: AllEntries, entryIndexBySlug, subentrySlugByName,
// and DictionaryLetters.
func LoadDataFromFS(fsys fs.FS, filePath string) error {
	f, err := fsys.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open %s: %w", filePath, err)
	}
	defer func() { _ = f.Close() }()

	var rawData map[string]string
	err = json.NewDecoder(f).Decode(&rawData)
	if err != nil {
		return fmt.Errorf("failed to decode JSON: %w", err)
	}

	entries := make([]Entry, 0, len(rawData))
	for key, content := range rawData {
		if key == "" {
			continue
		}
		entries = append(entries, Entry{
			Slug:            strings.ReplaceAll(key, " ", "_"),
			DisplayTitle:    key,
			NormalizedTitle: NormalizeTitle(key),
			Content:         content,
		})
	}

	// Sort by normalized title, skipping any leading non-letter characters
	// so that e.g. "-gin" sorts near "gin". When keys collide (brac / braç both
	// normalize to "brac"), break ties with the original title so c sorts before ç.
	sortKey := func(s string) string {
		for i, r := range s {
			if unicode.IsLetter(r) {
				return s[i:]
			}
		}
		return s
	}
	slices.SortFunc(entries, func(a, b Entry) int {
		if cmp := strings.Compare(sortKey(a.NormalizedTitle), sortKey(b.NormalizedTitle)); cmp != 0 {
			return cmp
		}
		return strings.Compare(a.DisplayTitle, b.DisplayTitle)
	})

	AllEntries = entries

	entryIndexBySlug = make(map[string]int, len(AllEntries))
	subentrySlugByName = make(map[string]string)
	letterMap := make(map[string]bool)
	for i, entry := range AllEntries {
		entryIndexBySlug[entry.Slug] = i
		l := entryFirstLetter(entry.NormalizedTitle)
		if l != "" {
			letterMap[l] = true
		}
		for _, subentry := range numberedStrongSubentries(entry.Content) {
			name := normalizeLookupName(subentry)
			if name != "" {
				if _, exists := subentrySlugByName[name]; !exists {
					subentrySlugByName[name] = entry.Slug
				}
			}
		}
	}
	DictionaryLetters = slices.Sorted(maps.Keys(letterMap))

	return nil
}

// resolveEntrySlug finds the dictionary slug for a name (main lema or numbered subentry).
// Used by the thematic index (via name/link fields) and in-content cross-references.
//
// Main entries match by exact slug only. A trailing full stop is ignored (common in
// cross-refs). Numbered subentries match via accent-insensitive normalized names.
func resolveEntrySlug(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	if slug := exactEntrySlug(name); slug != "" {
		return slug
	}
	if trimmed := strings.TrimRight(name, "."); trimmed != name {
		if slug := exactEntrySlug(trimmed); slug != "" {
			return slug
		}
	}
	return subentrySlugByName[normalizeLookupName(name)]
}

func exactEntrySlug(name string) string {
	if name == "" {
		return ""
	}
	slug := strings.ReplaceAll(name, " ", "_")
	if _, ok := entryIndexBySlug[slug]; ok {
		return slug
	}
	return ""
}

// parseBraceOverride splits tematic-style "display {link target}" markup.
// display has all {…} removed; override is the first {target} or "".
// Same convention as tematic.json's name + link fields.
func parseBraceOverride(s string) (display, override string) {
	if m := braceOverrideRe.FindStringSubmatch(s); m != nil {
		override = strings.TrimSpace(m[1])
	}
	display = strings.TrimSpace(braceOverrideRe.ReplaceAllString(s, ""))
	return display, override
}

// consumeBraceOverride reads optional " {target}" at content[pos] (as after a </strong>).
// Returns the target and the index after the closing brace; if none, ("", pos).
func consumeBraceOverride(content string, pos int) (override string, newPos int) {
	if pos < 0 || pos > len(content) {
		return "", pos
	}
	m := braceOverrideAtRe.FindStringSubmatchIndex(content[pos:])
	if m == nil {
		return "", pos
	}
	return strings.TrimSpace(content[pos+m[4] : pos+m[5]]), pos + m[1]
}

// lookupNameForLink returns the name to resolve: explicit override, else display text.
func lookupNameForLink(display, override string) string {
	if override != "" {
		return override
	}
	return display
}

// isNumberedSubentryStrong reports whether a <strong> at strongStart is a numbered
// subentry headword (or a whitespace-only continuation of one), not a cross-ref.
//
// Cross-refs are sometimes split across several <strong> tags too (Word export);
// those must not be treated as numbered continuations. Only chains that begin
// with a "...<br>N " (or start-of-content "N ") marker count as numbered.
func isNumberedSubentryStrong(content string, strongStart int) bool {
	start := strongStart
	for {
		pre := content[:start]
		if numberedSubentryBeforeStrongRe.MatchString(pre) {
			return true
		}
		// Walk back one adjacent <strong>…</strong> if only whitespace separates them.
		const closeTag = "</strong>"
		closeAt := strings.LastIndex(strings.ToLower(pre), closeTag)
		if closeAt < 0 || strings.TrimSpace(pre[closeAt+len(closeTag):]) != "" {
			return false
		}
		openAt := strings.LastIndex(strings.ToLower(pre[:closeAt]), "<strong")
		if openAt < 0 {
			return false
		}
		start = openAt
	}
}

func entryLink(slug, display string) string {
	return `<a href="/lema/` + html.EscapeString(slug) + `">` + display + `</a>`
}

// linkPhrase resolves a phrase to an entry and wraps it in a link.
// Surrounding whitespace is kept; a leading "Vegeu " stays outside the link.
// Trailing full stops are left outside the anchor (they are sentence punctuation,
// not part of the headword).
//
// override, when non-empty, is a tematic-style {link target} used for resolution
// while display text stays as written (braces themselves are never shown).
func linkPhrase(text, currentSlug, override string) (string, bool) {
	core := strings.TrimSpace(text)
	if core == "" {
		return text, false
	}
	lead, trail, found := strings.Cut(text, core)
	if !found {
		return text, false
	}

	prefix, display := "", core
	if len(core) >= 6 && strings.EqualFold(core[:6], "vegeu ") {
		prefix, display = core[:6], core[6:]
	}
	// Braces may sit inside the phrase text itself.
	cleaned, fromText := parseBraceOverride(display)
	if override == "" {
		override = fromText
	}
	display = cleaned
	if display == "" {
		return text, false
	}

	// Keep trailing full stops outside the link text.
	linkText := strings.TrimRight(display, ".")
	dots := display[len(linkText):]
	if linkText == "" {
		return text, false
	}

	// Superscript entry numbers are display markup, not part of the lookup text.
	slug := resolveEntrySlug(stripTags(lookupNameForLink(linkText, override)))
	if slug == "" || slug == currentSlug {
		return text, false
	}
	return lead + prefix + entryLink(slug, linkText) + dots + trail, true
}

// linkStrongInner links a whole phrase first, then falls back to a comma list.
// The fallback applies override to the last comma-separated segment.
func linkStrongInner(inner, currentSlug, override string) string {
	if linked, ok := linkPhrase(inner, currentSlug, override); ok {
		return linked
	}

	parts := strings.Split(inner, ",")
	anyLinked := false
	for i, part := range parts {
		o := ""
		if i == len(parts)-1 {
			o = override
		}
		if linked, ok := linkPhrase(part, currentSlug, o); ok {
			parts[i] = linked
			anyLinked = true
		} else if o != "" {
			// Still strip any braces left in the part.
			cleaned, _ := parseBraceOverride(part)
			if cleaned != part {
				parts[i] = cleaned
				anyLinked = true
			}
		}
	}
	if !anyLinked {
		return inner
	}
	return strings.Join(parts, ",")
}

// linkInternalReferences turns cross-references in entry content into entry links.
// Supports tematic-style {link target} overrides after (or inside) phrases; braces
// are never rendered.
func linkInternalReferences(content, currentSlug string) string {
	locs := strongTagRe.FindAllStringSubmatchIndex(content, -1)
	var b strings.Builder
	pos := 0
	for i := 0; i < len(locs); {
		loc := locs[i]
		fullStart, fullEnd, innerStart, innerEnd := loc[0], loc[1], loc[2], loc[3]
		b.WriteString(content[pos:fullStart])

		if isNumberedSubentryStrong(content, fullStart) {
			b.WriteString(content[fullStart:fullEnd])
			pos = fullEnd
			i++
			continue
		}

		// Word often splits one cross-ref across consecutive <strong> tags
		// (e.g. venir</strong> <strong>balder el</strong> … <strong>canó.).
		// Join a run of adjacent non-numbered strongs separated only by whitespace.
		runEnd := i + 1
		for runEnd < len(locs) {
			nextStart := locs[runEnd][0]
			if isNumberedSubentryStrong(content, nextStart) {
				break
			}
			between := content[locs[runEnd-1][1]:nextStart]
			if strings.TrimSpace(between) != "" {
				break
			}
			runEnd++
		}

		runLastEnd := locs[runEnd-1][1]
		override, afterBrace := consumeBraceOverride(content, runLastEnd)

		if runEnd == i+1 {
			b.WriteString(content[fullStart:innerStart])
			b.WriteString(linkStrongInner(content[innerStart:innerEnd], currentSlug, override))
			b.WriteString(content[innerEnd:fullEnd])
			pos = afterBrace
			i++
			continue
		}

		var phrase strings.Builder
		for k := i; k < runEnd; k++ {
			if k > i {
				phrase.WriteString(content[locs[k-1][1]:locs[k][0]])
			}
			phrase.WriteString(content[locs[k][2]:locs[k][3]])
		}
		joined := phrase.String()
		linked := linkStrongInner(joined, currentSlug, override)
		if linked != joined {
			b.WriteString("<strong>")
			b.WriteString(linked)
			b.WriteString("</strong>")
		} else {
			for k := i; k < runEnd; k++ {
				if k > i {
					b.WriteString(content[locs[k-1][1]:locs[k][0]])
				}
				l := locs[k]
				// Override only applies to the last strong in the run.
				o := ""
				if k == runEnd-1 {
					o = override
				}
				b.WriteString(content[l[0]:l[2]])
				b.WriteString(linkStrongInner(content[l[2]:l[3]], currentSlug, o))
				b.WriteString(content[l[3]:l[1]])
			}
		}
		pos = afterBrace
		i = runEnd
	}
	b.WriteString(content[pos:])
	content = b.String()

	// Plain "Vegeu …" (optional {override}); strip braces from the visible phrase.
	b.Reset()
	pos = 0
	for _, loc := range plainVegeuRe.FindAllStringSubmatchIndex(content, -1) {
		phraseStart, phraseEnd := loc[2], loc[3]
		phrase := content[phraseStart:phraseEnd]
		display, override := parseBraceOverride(phrase)
		display = strings.TrimSpace(display)
		if display == "" {
			continue
		}
		slug := resolveEntrySlug(lookupNameForLink(display, override))
		if slug == "" || slug == currentSlug {
			if override != "" {
				b.WriteString(content[pos:phraseStart])
				b.WriteString(display)
				pos = phraseEnd
			}
			continue
		}
		b.WriteString(content[pos:phraseStart])
		b.WriteString(entryLink(slug, display))
		pos = phraseEnd
	}
	b.WriteString(content[pos:])
	content = b.String()

	// Drop any leftover {…} markup (should be rare).
	return braceOverrideRe.ReplaceAllString(content, "")
}

// RenderEntry renders the HTML for a dictionary entry.
func RenderEntry(entry Entry) string {
	content := linkInternalReferences(entry.Content, entry.Slug)
	return fmt.Sprintf(
		`<h2>%s</h2><div>%s</div>`,
		FormatTitleHTML(entry.DisplayTitle),
		content,
	)
}

// RenderEntryBySlug renders the HTML for a specific entry slug.
func RenderEntryBySlug(slug string) (string, bool) {
	i, ok := entryIndexBySlug[slug]
	if !ok {
		return "", false
	}
	return RenderEntry(AllEntries[i]), true
}

// GetAdjacentEntries returns the previous and next entry slugs and display titles for a given entry slug.
func GetAdjacentEntries(slug string) (prevSlug, prevTitle, nextSlug, nextTitle string) {
	i, ok := entryIndexBySlug[slug]
	if !ok {
		return prevSlug, prevTitle, nextSlug, nextTitle
	}
	if i > 0 {
		prevSlug = AllEntries[i-1].Slug
		prevTitle = AllEntries[i-1].DisplayTitle
	}
	if i < len(AllEntries)-1 {
		nextSlug = AllEntries[i+1].Slug
		nextTitle = AllEntries[i+1].DisplayTitle
	}
	return prevSlug, prevTitle, nextSlug, nextTitle
}

// GetNavigationLetters returns the previous and next letters for a given letter.
func GetNavigationLetters(letter string) (string, string) {
	i := slices.Index(DictionaryLetters, letter)
	if i < 0 {
		return "", ""
	}

	var prev, next string
	if i > 0 {
		prev = DictionaryLetters[i-1]
	}
	if i < len(DictionaryLetters)-1 {
		next = DictionaryLetters[i+1]
	}
	return prev, next
}

// CreateHomePageData creates a fully populated PageData struct for the homepage.
func CreateHomePageData() PageData {
	return PageData{
		PlainTextTitle: "Diccionari eròtic i sexual",
		PageType:       "home",
		Letters:        DictionaryLetters,
	}
}

// CreateStaticPageData creates a fully populated PageData struct for a static page.
func CreateStaticPageData(path, title string) PageData {
	return PageData{
		PlainTextTitle: title,
		PageType:       path,
	}
}

// CreateLetterPageData creates a fully populated PageData struct for a letter browsing page.
func CreateLetterPageData(letter string, entries []LetterEntry, prevLetter, nextLetter string) PageData {
	return PageData{
		PlainTextTitle: fmt.Sprintf("Paraules que comencen per %s", letter),
		PageType:       "letter",
		Letter:         letter,
		Entries:        entries,
		PrevLetter:     prevLetter,
		NextLetter:     nextLetter,
	}
}

// CreateEntryPageData creates a fully populated PageData struct for an entry page.
func CreateEntryPageData(slug, entryHTML, prevSlug, prevTitle, nextSlug, nextTitle string) PageData {
	return PageData{
		PlainTextTitle: FormatTitlePlain(strings.ReplaceAll(slug, "_", " ")),
		PageType:       "entry",
		ContentHTML:    template.HTML(entryHTML),
		PrevSlug:       prevSlug,
		PrevTitle:      FormatTitlePlain(prevTitle),
		PrevTitleHTML:  FormatTitleHTML(prevTitle),
		NextSlug:       nextSlug,
		NextTitle:      FormatTitlePlain(nextTitle),
		NextTitleHTML:  FormatTitleHTML(nextTitle),
	}
}

// Create404PageData creates a fully populated PageData struct for the 404 error page.
func Create404PageData() PageData {
	return PageData{
		PlainTextTitle: "No s'ha trobat",
		PageType:       "404",
	}
}

// LoadTematicDataFromFS loads the thematic index from a filesystem and builds AllTematicRows.
func LoadTematicDataFromFS(fsys fs.FS, filePath string) error {
	f, err := fsys.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open %s: %w", filePath, err)
	}
	defer func() { _ = f.Close() }()

	type rawEntry struct {
		Name   string `json:"name"`
		Parent string `json:"parent"`
		Link   string `json:"link"`
	}

	var raw []rawEntry
	err = json.NewDecoder(f).Decode(&raw)
	if err != nil {
		return fmt.Errorf("failed to decode JSON: %w", err)
	}

	// Build set of names that are referenced as parents (i.e. headings).
	parentNames := make(map[string]bool, len(raw))
	for _, e := range raw {
		if e.Parent != "" {
			parentNames[e.Parent] = true
		}
	}

	// Compute depth for each entry via repeated relaxation (max depth = 4).
	levelMap := make(map[string]int, len(raw))
	for _, e := range raw {
		if e.Parent == "" {
			levelMap[e.Name] = 1
		}
	}
	for range 4 {
		for _, e := range raw {
			if e.Parent != "" && levelMap[e.Name] == 0 {
				lvl, ok := levelMap[e.Parent]
				if ok {
					levelMap[e.Name] = lvl + 1
				}
			}
		}
	}

	// Build flat TematicEntry list, grouping consecutive leaf entries.
	var rows []TematicEntry
	var pendingItems []TematicItem

	flushItems := func() {
		if len(pendingItems) > 0 {
			rows = append(rows, TematicEntry{Level: 0, ID: -1, Items: pendingItems})
			pendingItems = nil
		}
	}

	for i, e := range raw {
		lvl := levelMap[e.Name]
		if parentNames[e.Name] {
			// This is a heading.
			flushItems()
			rows = append(rows, TematicEntry{Name: e.Name, Level: lvl, ID: i})
		} else {
			// This is a leaf entry.
			item := TematicItem{Name: e.Name, ID: i}
			lookupName := e.Name
			if e.Link != "" {
				lookupName = e.Link
			}
			slug := resolveEntrySlug(lookupName)
			if slug != "" {
				item.Slug = slug
			}
			pendingItems = append(pendingItems, item)
		}
	}
	flushItems()

	AllTematicRows = rows
	return nil
}

// CreateTematicPageData creates a fully populated PageData struct for the thematic index page.
func CreateTematicPageData() PageData {
	return PageData{
		PlainTextTitle: "Índex temàtic",
		PageType:       "tematic",
		TematicRows:    AllTematicRows,
	}
}

// GetEntriesByFirstLetter returns entry data for entries grouped under the given letter.
func GetEntriesByFirstLetter(letter string) []LetterEntry {
	var entries []LetterEntry
	for _, entry := range AllEntries {
		if entryFirstLetter(entry.NormalizedTitle) == letter {
			entries = append(entries, LetterEntry{
				Slug:         entry.Slug,
				DisplayTitle: FormatTitleHTML(entry.DisplayTitle),
			})
		}
	}
	return entries
}
