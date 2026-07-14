package sanitize

import "testing"

func TestPlainTextStripsTagsAndControlCharacters(t *testing.T) {
	input := "  <script>alert(1)</script>Hello\x00 world  "
	got := PlainText(input)

	if got != "alert(1)Hello world" {
		t.Fatalf("unexpected sanitized text: %q", got)
	}
}
