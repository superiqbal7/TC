package ai

import "testing"

func TestMapCategory(t *testing.T) {
	t.Parallel()

	categories := []CategoryOption{
		{ID: 1, Name: "Plumbing", Slug: "plumbing"},
		{ID: 2, Name: "Electrical", Slug: "electrical"},
	}

	mapped := mapCategory("plumber", categories)
	if mapped == nil {
		t.Fatal("expected plumber to map to plumbing category")
	}
	if mapped.ID != 1 {
		t.Fatalf("expected category id 1, got %d", mapped.ID)
	}
}

func TestNormalizeUrgency(t *testing.T) {
	t.Parallel()

	if got := normalizeUrgency("urgent", ""); got != "high" {
		t.Fatalf("expected urgent -> high, got %q", got)
	}

	if got := normalizeUrgency("", "water leak flooding bathroom"); got != "high" {
		t.Fatalf("expected leak/flood hint -> high, got %q", got)
	}

	if got := normalizeUrgency("", "paint touch up in spare room"); got != "low" {
		t.Fatalf("expected default low urgency, got %q", got)
	}
}

func TestCleanSuggestionList(t *testing.T) {
	t.Parallel()

	items := cleanSuggestionList([]string{
		"  leak repair ",
		"",
		"pipe inspection",
		"leak repair",
		"waterproofing check",
	}, 5)

	if len(items) != 3 {
		t.Fatalf("expected 3 unique items, got %d", len(items))
	}
	if items[0] != "leak repair" {
		t.Fatalf("expected first item leak repair, got %q", items[0])
	}
}
