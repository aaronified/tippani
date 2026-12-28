package httpapi

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"tippani/internal/i18n"
)

func settingsFound(t *testing.T, c *testClient, q string) []string {
	t.Helper()
	rec := c.do(http.MethodGet, "/api/settings/search?q="+url.QueryEscape(q), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("search %q: %d %s", q, rec.Code, rec.Body.String())
	}
	return decode[struct {
		Results []string `json:"results"`
	}](t, rec).Results
}

// Every chip under "start from the problem", in both languages, lands on its
// setting first. The sentences are the catalogue's, so a reworded chip that no
// longer finds its setting fails here.
func TestSettingsSearchConcerns(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	var raw struct {
		Concerns map[string][]string `json:"concerns"`
	}
	if err := json.Unmarshal(settingsSynonyms, &raw); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"en", "bn"} {
		if len(raw.Concerns[lang]) != len(settingsConcerns) {
			t.Fatalf("%s: %d concerns", lang, len(raw.Concerns[lang]))
		}
		for i, said := range raw.Concerns[lang] {
			got := settingsFound(t, c, said)
			if len(got) == 0 || got[0] != settingsConcerns[i] {
				t.Errorf("%s %q: got %v, want %s first", lang, said, got, settingsConcerns[i])
			}
		}
	}
	// The chips the web draws are the same sentences.
	web := map[string]string{"sync": "sync", "password": "password", "fetch": "lookups", "dark": "theme"}
	for _, lang := range i18n.Builtins {
		text, _ := i18n.Builtin(lang)
		keys := i18n.Parse(text).Keys
		for chip, want := range web {
			said := keys["settings.concern."+chip+".label"]
			if got := settingsFound(t, c, said); len(got) == 0 || got[0] != want {
				t.Errorf("%s chip %s %q: got %v, want %s first", lang, chip, said, got, want)
			}
		}
	}
}

// Words a reader might type, either language, whole or part-typed, reach the
// setting they mean.
func TestSettingsSearchWords(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	for q, want := range map[string]string{
		"wallpaper":       "app_colours",
		"রং":              "app_colours",
		"ওয়ালপেপার":      "app_colours", // ় spelled as its own code point
		"kindle":          "ereaders",
		"Kindle":          "ereaders",
		"পাস":             "password",
		"pass":            "password",
		"তথ্য":            "lookups",
		"ফন্ট":            "fonts",
		"হরফ":             "fonts",
		"ফন\u09cd\u200dট": "fonts", // a zero-width joiner is not a word break
		"api key":         "lookups",
		"rebuild":         "search_index",
		"অনুসন্ধান সূচি": "search_index",
		"crash":      "logs",
		"ক্র্যাশ":    "logs",
		"হালনাগাদ":   "updates",
		"upgrade":    "updates",
		"অনুবাদ":     "translation",
		"koreader":   "ereaders",
		"অডিওবুক":    "audiobookshelf",
		"whisper":    "speech",
		"mount path": "library_folders",
		"avatar":     "profile",
		"log out":    "logout",
		// The titles on the web's own rows, in both languages.
		"Missing details":  "missing_details",
		"অসম্পূর্ণ":        "missing_details",
		"Light or dark":    "theme",
		"হালকা না গাঢ়":    "theme",
		"Server log":       "logs",
		"Multi-author":     "credit_names",
		"প্রতিলিপি":        "duplicates",
		"People and chara": "people",
		// A section typed by its own name.
		"Connections":   "section_connections",
		"Library tools": "section_library",
		"Look":          "section_look",
	} {
		if got := settingsFound(t, c, q); !slices.Contains(got, want) {
			t.Errorf("%q: got %v, want %s", q, got, want)
		}
	}
	if got := settingsFound(t, c, "pass"); len(got) == 0 || got[0] != "password" {
		t.Errorf("part-typed: got %v", got)
	}
}

// The two spellings of য় ড় ঢ় find each other.
func TestSettingsSearchNukta(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	for _, pair := range [][2]string{
		{"\u0993\u09df\u09be\u09b2", "\u0993\u09af\u09bc\u09be\u09b2"}, // ওয়াল
		{"\u09aa\u09dc\u09be", "\u09aa\u09a1\u09bc\u09be"},             // পড়া
		{"\u0997\u09be\u09a2\u09bc", "\u0997\u09be\u09dd"},             // গাঢ়
	} {
		a, b := settingsFound(t, c, pair[0]), settingsFound(t, c, pair[1])
		if len(a) == 0 || !slices.Equal(a, b) {
			t.Errorf("%q found %v, %q found %v", pair[0], a, pair[1], b)
		}
	}
}

// Anything can be typed: query syntax is words, punctuation alone finds nothing,
// and a signed-out caller is refused.
func TestSettingsSearchTypedInput(t *testing.T) {
	h := newTestServer(t).Handler()
	c := signupAdmin(t, h)
	for _, q := range []string{"", "   ", "&", "\"", "*", "col:", "NEAR(", "a OR b", "title:password", "\"unclosed", "zzqx"} {
		if got := settingsFound(t, c, q); q == "" || q == "&" || q == "zzqx" {
			if len(got) != 0 {
				t.Errorf("%q found %v", q, got)
			}
		}
	}
	if got := settingsFound(t, c, "password &"); len(got) == 0 || got[0] != "password" {
		t.Errorf("a stray mark took the matches with it: %v", got)
	}
	anon := &testClient{t: t, h: h}
	if rec := anon.do(http.MethodGet, "/api/settings/search?q=password", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d", rec.Code)
	}
}

// Every title the index asks the catalogue for is there in both languages, and
// names a setting synonyms.json has.
func TestSettingsSearchTitlesExist(t *testing.T) {
	docs, err := settingsDocs()
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, d := range docs {
		ids[d.ID] = true
	}
	for id, keys := range settingsTitles {
		if !ids[id] {
			t.Errorf("%s is titled and has no synonyms", id)
		}
		for _, lang := range i18n.Builtins {
			text, _ := i18n.Builtin(lang)
			table := i18n.Parse(text).Keys
			for _, key := range keys {
				if table[key] == "" {
					t.Errorf("%s: %s has no %s", id, lang, key)
				}
			}
		}
	}
}

// A Bengali word is one word. Split at its vowel signs, as FTS5's default
// tokenizer splits it, রং is the bare letter র and finds everything holding one.
func TestSettingsSearchBengaliWordsStayWhole(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	got := settingsFound(t, c, "রং")
	slices.Sort(got)
	if want := []string{"app_colours", "quote_colours"}; !slices.Equal(got, want) {
		t.Errorf("রং found %v, want %v", got, want)
	}
}
