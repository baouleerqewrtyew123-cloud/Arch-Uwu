package humor

import "testing"

func TestTaglinesAreNonEmptyAndOffSwitchWorks(t *testing.T) {
	for _, l := range lines {
		if l == "" {
			t.Fatal("empty joke")
		}
	}
	if len(lines) < 15 {
		t.Fatalf("only %d lines", len(lines))
	}
	Enabled = false
	defer func() { Enabled = true }()
	if Tagline() != "" || Success() != "" || Percent(50) != "" {
		t.Fatal("-no-humor must silence every joke")
	}
}

func TestPercentFormats(t *testing.T) {
	if got := Percent(1000); got != "Your system is now 1000/1000 femboy." {
		t.Fatal(got)
	}
}
