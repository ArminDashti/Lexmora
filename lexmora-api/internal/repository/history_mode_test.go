package repository

import "testing"

func TestHistoryMode(t *testing.T) {
	cases := map[string]string{
		"translate-english-persian-general":                     "General",
		"translate-persian-english-movie":                       "Movie",
		"translate-english-persian-scientific-aerospace":        "Scientific · Aerospace",
		"translate-english-persian-scientific-computer-science": "Scientific · Computer Science",
		"refine-english-english-formal":                         "Formal",
		"term-english-english-slang":                            "Slang",
		"en-to-fa-general":                                      "General",
		"refine-to-everyday":                                    "Everyday",
		"simplify-english-english":                              "",
		"symptoms-english-english":                              "",
		"compare-persian-persian":                               "",
		"grammar-english-english":                               "",
		"":                                                      "",
	}
	for key, want := range cases {
		if got := historyMode(key); got != want {
			t.Errorf("historyMode(%q) = %q, want %q", key, got, want)
		}
	}
}
