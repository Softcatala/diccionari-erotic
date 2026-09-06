package core

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestRenderEntryPreservesBreaksAndSeparators(t *testing.T) {
	entryIndexBySlug = map[string]int{}
	subentrySlugByName = map[string]string{}
	entry := Entry{
		DisplayTitle: "abaixar",
		Content:      `1 <em>v tr </em>Fer descendir.<br>2 <strong>abaixar-se el </strong>cos // 2 Continuació`,
	}

	got := RenderEntry(entry)
	want := `<h2>abaixar</h2><div>1 <em>v tr </em>Fer descendir.<br>2 <strong>abaixar-se el </strong>cos // 2 Continuació</div>`
	if got != want {
		t.Fatalf("RenderEntry() = %q, want %q", got, want)
	}
}

func TestRenderEntryLinksCrossReferences(t *testing.T) {
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{
				"collonar**": "Burlar-se.",
				"gla": "Bellota.",
				"primer": "El qui ha desverjat una dona. Vegeu <strong>ser el primer David que toca aquella arpa, ser el primer a menjar la marjada, ser el primer que cull les magranes</strong> i <strong>ser el primer que suca magre.</strong>",
				"ser": "1 Verb.<br><br>24 <strong>ser el primer a menjar la marjada </strong>Desflorar.<br><br>25 <strong>ser el primer David que toca aquella arpa </strong>Desflorar.<br><br>26 <strong>ser el primer que cull les magranes </strong>Desflorar.<br><br>27 <strong>ser el primer que suca magre </strong>Desflorar.",
				"acollonar**": "Vegeu <strong>collonar.</strong>",
				"aglà": "Vegeu <strong>gla.</strong>",
				"abominable": "Vegeu pecat abominable.",
				"pecat": "1 Concepte.<br><br>2 <strong>pecat abominable </strong>Sodomia.",
				"albada": "<strong>Vegeu fer albades amb so de cornetes</strong> i <strong>tocar albades.</strong>",
				"fer": "1 Verb.<br><br>2 <strong>fer albades amb so de cornetes </strong>Adulteri.",
				"tocar2": "1 Verb.<br><br>2 <strong>tocar albades </strong>Copular.",
				"fus": "Vegeu <strong>venir</strong> <strong>balder el</strong> <strong>fus</strong> <strong>al</strong> <strong>canó.</strong>",
				"venir1": "1 Verb.<br><br>4 <strong>venir balder el fus al canó </strong>Ser impotent."
			}`),
		},
	}

	if err := LoadDataFromFS(fsys, "dictionary.json"); err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}

	t.Run("comma-separated subentries", func(t *testing.T) {
		html, ok := RenderEntryBySlug("primer")
		if !ok {
			t.Fatal("primer not found")
		}
		for _, phrase := range []string{
			"ser el primer David que toca aquella arpa",
			"ser el primer a menjar la marjada",
			"ser el primer que cull les magranes",
		} {
			want := `<a href="/lema/ser">` + phrase + `</a>`
			if !strings.Contains(html, want) {
				t.Errorf("missing link for %q in:\n%s", phrase, html)
			}
		}
		// Trailing period stays outside the anchor.
		if !strings.Contains(html, `<a href="/lema/ser">ser el primer que suca magre</a>.`) {
			t.Errorf("missing link with external period in:\n%s", html)
		}
	})

	t.Run("main entry with trailing period", func(t *testing.T) {
		html, ok := RenderEntryBySlug("aglà")
		if !ok {
			t.Fatal("aglà not found")
		}
		// Period is sentence punctuation, not part of the link text.
		want := `<a href="/lema/gla">gla</a>.`
		if !strings.Contains(html, want) {
			t.Fatalf("got %s, want substring %s", html, want)
		}
	})

	t.Run("asterisk mismatch is not linked", func(t *testing.T) {
		// Same rule as tematic: exact main slug only. "collonar." does not match "collonar**".
		html, ok := RenderEntryBySlug("acollonar**")
		if !ok {
			t.Fatal("acollonar** not found")
		}
		if strings.Contains(html, `<a href=`) {
			t.Fatalf("expected no link for asterisk mismatch, got %s", html)
		}
	})

	t.Run("plain Vegeu without strong", func(t *testing.T) {
		html, ok := RenderEntryBySlug("abominable")
		if !ok {
			t.Fatal("abominable not found")
		}
		want := `Vegeu <a href="/lema/pecat">pecat abominable</a>.`
		if !strings.Contains(html, want) {
			t.Fatalf("got %s, want substring %s", html, want)
		}
	})

	t.Run("Vegeu prefix inside strong", func(t *testing.T) {
		html, ok := RenderEntryBySlug("albada")
		if !ok {
			t.Fatal("albada not found")
		}
		if !strings.Contains(html, `Vegeu <a href="/lema/fer">fer albades amb so de cornetes</a>`) {
			t.Fatalf("missing fer link in %s", html)
		}
		if !strings.Contains(html, `<a href="/lema/tocar2">tocar albades</a>.`) {
			t.Fatalf("missing tocar2 link in %s", html)
		}
	})

	t.Run("does not link numbered subentry headers", func(t *testing.T) {
		html, ok := RenderEntryBySlug("ser")
		if !ok {
			t.Fatal("ser not found")
		}
		// Subentry titles on their own page must stay plain strong text.
		if strings.Contains(html, `<a href="/lema/ser">ser el primer a menjar la marjada`) {
			t.Fatalf("numbered subentry was linked to self: %s", html)
		}
		if !strings.Contains(html, `<strong>ser el primer a menjar la marjada </strong>`) {
			t.Fatalf("numbered subentry strong missing: %s", html)
		}
	})

	t.Run("joins split strong tags including trailing period", func(t *testing.T) {
		// Word splits "venir balder el fus al canó." across several <strong> tags.
		html, ok := RenderEntryBySlug("fus")
		if !ok {
			t.Fatal("fus not found")
		}
		want := `<strong><a href="/lema/venir1">venir balder el fus al canó</a>.</strong>`
		if !strings.Contains(html, want) {
			t.Fatalf("got %s, want substring %s", html, want)
		}
	})
}

func TestRenderEntryBraceLinkOverride(t *testing.T) {
	// Same convention as tematic: display text + {lookup target}, braces not shown.
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{
				"francès -esa": "Vegeu <strong>fer el francès </strong>i <strong>petons francesos</strong> {petó francès}.",
				"fer": "1 V.<br><br>2 <strong>fer el francès </strong>X.",
				"petó": "1 N.<br><br>2 <strong>petó francès</strong> Y.",
				"fotranca**; a la fotranca": "Vegeu <strong>a la fotrenca</strong> {fotrenca**; a la fotrenca}.",
				"fotrenca**; a la fotrenca": "Locució."
			}`),
		},
	}
	if err := LoadDataFromFS(fsys, "dictionary.json"); err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}

	html, ok := RenderEntryBySlug("francès_-esa")
	if !ok {
		t.Fatal("francès -esa not found")
	}
	if strings.Contains(html, "{") || strings.Contains(html, "}") {
		t.Fatalf("braces should not be visible: %s", html)
	}
	if !strings.Contains(html, `<a href="/lema/fer">fer el francès </a>`) &&
		!strings.Contains(html, `<a href="/lema/fer">fer el francès</a>`) {
		// trailing space may be inside link text from strong content
		if !strings.Contains(html, `href="/lema/fer"`) {
			t.Fatalf("missing fer el francès link: %s", html)
		}
	}
	if !strings.Contains(html, `<a href="/lema/petó">petons francesos</a>`) {
		t.Fatalf("missing petons francesos → petó override link: %s", html)
	}

	html, ok = RenderEntryBySlug("fotranca**;_a_la_fotranca")
	if !ok {
		t.Fatal("fotranca not found")
	}
	if strings.Contains(html, "{") {
		t.Fatalf("braces should not be visible: %s", html)
	}
	if !strings.Contains(html, `<a href="/lema/fotrenca**;_a_la_fotrenca">a la fotrenca</a>`) {
		t.Fatalf("missing fotrenca override link: %s", html)
	}
}

func TestLinkPhraseWhitespaceOnlyDoesNotPanic(t *testing.T) {
	entryIndexBySlug = map[string]int{}
	subentrySlugByName = map[string]string{}
	for _, text := range []string{"", " ", "  ", "\t", ", ", " , "} {
		got, ok := linkPhrase(text, "other", "")
		if ok {
			t.Errorf("linkPhrase(%q) linked unexpectedly: %q", text, got)
		}
		if got != text {
			t.Errorf("linkPhrase(%q) = %q, want unchanged", text, got)
		}
	}
}

func TestRenderEntryCommaListWithEmptySegments(t *testing.T) {
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{"foo": "A.", "bar": "B."}`),
		},
	}
	if err := LoadDataFromFS(fsys, "dictionary.json"); err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}
	entry := Entry{
		Slug:         "test",
		DisplayTitle: "test",
		// Empty/whitespace segments between commas used to panic in linkPhrase.
		Content: `Vegeu <strong>foo, , bar</strong>.`,
	}
	got := RenderEntry(entry)
	if !strings.Contains(got, `<a href="/lema/foo">foo</a>`) {
		t.Fatalf("missing foo link: %s", got)
	}
	if !strings.Contains(got, `<a href="/lema/bar">bar</a>`) {
		t.Fatalf("missing bar link: %s", got)
	}
}

func TestRenderEntryCommaInsideVegeuPhrase(t *testing.T) {
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{
				"source": "Vegeu <strong>entendre les coses com els gegants, per la bragueta</strong>.",
				"entendre": "1 Verb.<br>2 <strong>entendre les coses com els gegants, per la bragueta </strong>Interpretar malament les coses."
			}`),
		},
	}
	if err := LoadDataFromFS(fsys, "dictionary.json"); err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}

	html, ok := RenderEntryBySlug("source")
	if !ok {
		t.Fatal("source not found")
	}
	want := `<a href="/lema/entendre">entendre les coses com els gegants, per la bragueta</a>`
	if !strings.Contains(html, want) {
		t.Fatalf("got %s, want substring %s", html, want)
	}
}

func TestRenderEntryLinksSuperscriptReference(t *testing.T) {
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{
				"source": "Vegeu <strong>cargol<sup>1</sup></strong>.",
				"cargol1": "Un cargol."
			}`),
		},
	}
	if err := LoadDataFromFS(fsys, "dictionary.json"); err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}

	html, ok := RenderEntryBySlug("source")
	if !ok {
		t.Fatal("source not found")
	}
	want := `<a href="/lema/cargol1">cargol<sup>1</sup></a>`
	if !strings.Contains(html, want) {
		t.Fatalf("got %s, want substring %s", html, want)
	}
}

func TestLoadTematicDataLinksNumberedStrongSubentries(t *testing.T) {
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{
				"allò": "1 Aquella cosa.<br><br>5<strong> allò d'anar a missa </strong><em>col</em> Penis."
			}`),
		},
		"tematic.json": {
			Data: []byte(`[
				{"name":"Tema"},
				{"name":"allò d'anar a missa","parent":"Tema"}
			]`),
		},
	}

	err := LoadDataFromFS(fsys, "dictionary.json")
	if err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}
	err = LoadTematicDataFromFS(fsys, "tematic.json")
	if err != nil {
		t.Fatalf("LoadTematicDataFromFS() error = %v", err)
	}

	got := AllTematicRows[1].Items[0].Slug
	want := "allò"
	if got != want {
		t.Fatalf("subentry slug = %q, want %q", got, want)
	}
}

func TestLoadTematicDataDoesNotAccentFoldMainEntries(t *testing.T) {
	// Main lemas must match by exact slug only. "facil" must not resolve to "fàcil".
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{"fàcil": "Adj."}`),
		},
		"tematic.json": {
			Data: []byte(`[
				{"name":"Tema"},
				{"name":"facil","parent":"Tema"},
				{"name":"fàcil","parent":"Tema"}
			]`),
		},
	}

	if err := LoadDataFromFS(fsys, "dictionary.json"); err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}
	if err := LoadTematicDataFromFS(fsys, "tematic.json"); err != nil {
		t.Fatalf("LoadTematicDataFromFS() error = %v", err)
	}

	items := AllTematicRows[1].Items
	if items[0].Name != "facil" || items[0].Slug != "" {
		t.Fatalf("accent-folded main entry should not link: %+v", items[0])
	}
	if items[1].Name != "fàcil" || items[1].Slug != "fàcil" {
		t.Fatalf("exact main entry should link: %+v", items[1])
	}
}

func TestLoadTematicDataLinksConsecutiveNumberedStrongSubentries(t *testing.T) {
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{
				"allò": "6<strong> allò que diferencia</strong><strong> els mascles de les femelles </strong><em>aut/iròn</em> Òrgans genitals masculins."
			}`),
		},
		"tematic.json": {
			Data: []byte(`[
				{"name":"Tema"},
				{"name":"allò que diferencia els mascles de les femelles","parent":"Tema"}
			]`),
		},
	}

	err := LoadDataFromFS(fsys, "dictionary.json")
	if err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}
	err = LoadTematicDataFromFS(fsys, "tematic.json")
	if err != nil {
		t.Fatalf("LoadTematicDataFromFS() error = %v", err)
	}

	got := AllTematicRows[1].Items[0].Slug
	want := "allò"
	if got != want {
		t.Fatalf("subentry slug = %q, want %q", got, want)
	}
}

func TestResolveEntrySlugSameRulesForContentAndTematic(t *testing.T) {
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{
				"fàcil": "Adj.",
				"collonar**": "Verb.",
				"allò": "1 X.<br><br>5<strong> allò d'anar a missa </strong>Y."
			}`),
		},
	}
	if err := LoadDataFromFS(fsys, "dictionary.json"); err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}

	cases := []struct {
		name string
		want string
	}{
		{"fàcil", "fàcil"},
		{"facil", ""},
		{"fàcil.", "fàcil"},
		{"collonar**", "collonar**"},
		{"collonar", ""},
		{"allò d'anar a missa", "allò"},
		{"allo d'anar a missa", "allò"}, // subentries still accent-fold
	}
	for _, tc := range cases {
		if got := resolveEntrySlug(tc.name); got != tc.want {
			t.Errorf("resolveEntrySlug(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestNormalizeSearchTextKeepsCedilla(t *testing.T) {
	if got := NormalizeSearchText("Romanç"); got != "romanç" {
		t.Fatalf("NormalizeSearchText(Romanç) = %q, want romanç", got)
	}
	if got := NormalizeTitle("Romanç"); got != "romanc" {
		t.Fatalf("NormalizeTitle(Romanç) = %q, want romanc (sort key)", got)
	}
	// Vowel accents still fold in search.
	if got := NormalizeSearchText("Fàcil"); got != "facil" {
		t.Fatalf("NormalizeSearchText(Fàcil) = %q, want facil", got)
	}
}

func TestLoadDataSortsCBeforeCedillaWhenNormalizedEqual(t *testing.T) {
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{"braç": "with cedilla", "brac": "without", "braga": "later"}`),
		},
	}
	if err := LoadDataFromFS(fsys, "dictionary.json"); err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}
	var titles []string
	for _, e := range AllEntries {
		titles = append(titles, e.DisplayTitle)
	}
	want := []string{"brac", "braç", "braga"}
	if len(titles) != len(want) {
		t.Fatalf("got %v", titles)
	}
	for i := range want {
		if titles[i] != want[i] {
			t.Fatalf("order = %v, want %v", titles, want)
		}
	}
}
