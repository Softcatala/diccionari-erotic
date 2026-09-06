package core

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestUnresolvedVegeuRefsReport(t *testing.T) {
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{
				"gla": "Bellota.",
				"aglà": "Vegeu <strong>gla.</strong>",
				"abominable": "Vegeu pecat abominable.",
				"pecat": "1 X.<br><br>2 <strong>pecat abominable </strong>Y.",
				"acollonar**": "Vegeu <strong>collonar.</strong>",
				"collonar**": "Burlar-se.",
				"orphan": "Vegeu <strong>no existeix.</strong>",
				"plainfail": "Vegeu mot inexistent.",
				"alcalde": "Vegeu <strong>ser l'alcalde de Banyoles</strong><strong>.</strong>",
				"ser": "1 V.<br><br>2 <strong>ser l'alcalde de Banyoles </strong>X.",
				"bandola": "Vegeu <strong>donar-se a la ban</strong><strong>dola</strong>.",
				"donar": "1 V.<br><br>2 <strong>donar-se a la bandola </strong>X."
			}`),
		},
	}
	if err := LoadDataFromFS(fsys, "dictionary.json"); err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}

	refs := UnresolvedVegeuRefs()
	got := map[string]bool{}
	for _, r := range refs {
		got[r.EntryTitle+"|"+r.Phrase] = true
	}

	// Resolvable — must not appear (including Word-split consecutive strongs).
	for _, key := range []string{
		"aglà|gla",
		"abominable|pecat abominable",
		"alcalde|ser l'alcalde de Banyoles",
		"bandola|donar-se a la bandola",
	} {
		if got[key] {
			t.Errorf("unexpected unresolved ref %q in %v", key, refs)
		}
	}

	// Unresolvable (exact slug mismatch / missing targets). Trailing periods stripped in labels.
	for _, key := range []string{
		"acollonar**|collonar",
		"orphan|no existeix",
		"plainfail|mot inexistent",
	} {
		if !got[key] {
			t.Errorf("missing unresolved ref %q; got %v", key, refs)
		}
	}
}

func TestUnresolvedVegeuWithBraceOverride(t *testing.T) {
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{
				"a": "Vegeu <strong>petons francesos</strong> {petó francès}.",
				"petó": "1 N.<br><br>2 <strong>petó francès</strong> Y.",
				"b": "Vegeu <strong>missing display</strong> {no such target}."
			}`),
		},
	}
	if err := LoadDataFromFS(fsys, "dictionary.json"); err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}
	refs := UnresolvedVegeuRefs()
	for _, r := range refs {
		if r.EntryTitle == "a" {
			t.Fatalf("brace override should resolve for a: %+v", refs)
		}
	}
	found := false
	for _, r := range refs {
		if r.EntryTitle == "b" && strings.Contains(r.Phrase, "no such target") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected unresolved override for b, got %v", refs)
	}
}

func TestFormatUnresolvedVegeuReport(t *testing.T) {
	empty := FormatUnresolvedVegeuReport(nil)
	if !strings.Contains(empty, "All Vegeu") {
		t.Fatalf("empty report = %q", empty)
	}
	report := FormatUnresolvedVegeuReport([]VegeuRef{
		{EntryTitle: "foo", Phrase: "bar."},
	})
	if !strings.Contains(report, "Found 1") || !strings.Contains(report, "Vegeu bar.") {
		t.Fatalf("report = %q", report)
	}
}

func TestIgnoredVegeuReference(t *testing.T) {
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{
				"entrar": "Vegeu el text anterior on es parla d'eixir de Xiva, és a dir, lliurar-se de ser banyut)"
			}`),
		},
	}
	if err := LoadDataFromFS(fsys, "dictionary.json"); err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}
	if refs := UnresolvedVegeuRefs(); len(refs) != 0 {
		t.Fatalf("expected ignored Vegeu reference to be omitted, got %v", refs)
	}
}

func TestSelfVegeuRefs(t *testing.T) {
	fsys := fstest.MapFS{
		"dictionary.json": {
			Data: []byte(`{
				"tirar": "Vegeu <strong>(no) poder tirar</strong> {tirar}.",
				"poder": "1 X.<br>2 <strong>no poder tirar </strong>Y."
			}`),
		},
	}
	if err := LoadDataFromFS(fsys, "dictionary.json"); err != nil {
		t.Fatalf("LoadDataFromFS() error = %v", err)
	}

	refs := SelfVegeuRefs()
	if len(refs) != 1 || refs[0].EntryTitle != "tirar" || !strings.Contains(refs[0].Phrase, "{tirar}") {
		t.Fatalf("SelfVegeuRefs() = %v", refs)
	}
	if report := FormatSelfVegeuReport(refs); !strings.Contains(report, "tirar") {
		t.Fatalf("FormatSelfVegeuReport() = %q", report)
	}
}
