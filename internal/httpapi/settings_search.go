package httpapi

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"tippani/internal/i18n"
	"tippani/internal/search"
	"tippani/internal/store"
)

// Settings search: a reader types the problem, in either of the app's languages
// whatever language the screen is in, and gets back the ids of the settings that
// answer it, best first. Which of those this reader can see, and what each is
// called on their screen, is the client's to know: the ids name settings of the
// whole product, and the web app draws only some of them.

//go:embed settings_synonyms.json
var settingsSynonyms []byte

// settingsTitles names the strings each setting is titled with on the web, so the
// words on the screen are searchable in both languages without being typed twice.
var settingsTitles = map[string][]string{
	"app_language":    {"settings.language.title"},
	"theme":           {"settings.appearance.theme.title"},
	"material":        {"settings.appearance.group.material.title"},
	"app_colours":     {"settings.appearance.colours.title", "settings.appearance.colours.accent.label"},
	"fonts":           {"settings.fonts.title"},
	"saved_words":     {"settings.savedwords.title"},
	"missing_details": {"settings.row.missing.label"},
	"duplicates":      {"settings.row.duplicates.label"},
	"checks":          {"checks.title"},
	"people":          {"settings.row.people.label"},
	"source_files":    {"metadata.section.files.label"},
	"audiobookshelf":  {"settings.abs.title"},
	"grimmory":        {"settings.grimmory.title"},
	"ereaders":        {"settings.koreader.title"},
	"lookups":         {"settings.group.lookups.title"},
	"credit_names":    {"settings.credits.title"},
	"profile":         {"account.name.label"},
	"password":        {"account.password.label"},
	"logout":          {"account.logout.title", "account.switch.title"},
	"updates":         {"settings.updates.title"},
	"logs":            {"settings.logs.title"},
	"speech":          {"settings.speech.title"},
	"search_index":    {"account.reindex.title"},
}

// settingsSections are the web's sections, so a section typed by its own name
// is found too. They are not in synonyms.json: a section has no words but its name.
var settingsSections = []string{"library", "reading", "look", "connections", "account", "updates", "admin"}

// settingsConcerns are the settings the "start from the problem" chips answer, in
// the order synonyms.json lists the chips. Each chip's own sentence is indexed
// with its setting, so pressing it (or typing it) lands there.
var settingsConcerns = []string{"sync", "text_size", "car", "password", "backup", "lookups", "theme", "bin"}

// settingsDocs is what the index holds: every id synonyms.json names, with its
// titles in every built-in language.
func settingsDocs() ([]store.SettingsDoc, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(settingsSynonyms, &raw); err != nil {
		return nil, err
	}
	var concerns map[string][]string
	if err := json.Unmarshal(raw["concerns"], &concerns); err != nil {
		return nil, err
	}
	extra := map[string][]string{}
	for lang, said := range concerns {
		if len(said) != len(settingsConcerns) {
			return nil, fmt.Errorf("settings synonyms: %d %s concerns, want %d", len(said), lang, len(settingsConcerns))
		}
		for i, s := range said {
			extra[settingsConcerns[i]] = append(extra[settingsConcerns[i]], s)
		}
	}
	tables := map[string]i18n.File{}
	for _, lang := range i18n.Builtins {
		text, _ := i18n.Builtin(lang)
		tables[lang] = i18n.Parse(text)
	}
	ids := make([]string, 0, len(raw))
	for id := range raw {
		if id != "concerns" && !strings.HasPrefix(id, "_") {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	titled := func(keys ...string) string {
		var titles []string
		for _, key := range keys {
			for _, lang := range i18n.Builtins {
				titles = append(titles, tables[lang].Keys[key])
			}
		}
		return search.Fold(strings.Join(titles, " "))
	}
	docs := make([]store.SettingsDoc, 0, len(ids)+len(settingsSections))
	for _, id := range ids {
		var words map[string]string
		if err := json.Unmarshal(raw[id], &words); err != nil {
			return nil, fmt.Errorf("settings synonyms: %s: %w", id, err)
		}
		all := []string{words["en"], words["bn"]}
		all = append(all, extra[id]...)
		docs = append(docs, store.SettingsDoc{
			ID:    id,
			Title: titled(settingsTitles[id]...),
			Words: search.Fold(strings.Join(all, " ")),
		})
	}
	for _, section := range settingsSections {
		docs = append(docs, store.SettingsDoc{ID: "section_" + section, Title: titled("settings.section." + section + ".label")})
	}
	return docs, nil
}

// settingsSearch is the index, built the first time anybody searches.
type settingsSearch struct {
	once  sync.Once
	index *store.SettingsIndex
	err   error
}

func (x *settingsSearch) get(ctx context.Context) (*store.SettingsIndex, error) {
	x.once.Do(func() {
		docs, err := settingsDocs()
		if err != nil {
			x.err = err
			return
		}
		// Not the caller's context: a first search given up on must not leave
		// every later one failing.
		x.index, x.err = store.OpenSettingsIndex(context.WithoutCancel(ctx), docs)
	})
	return x.index, x.err
}

// find returns the ids that answer the words, those holding them whole before
// those a word only begins.
func (x *settingsSearch) find(ctx context.Context, q string) ([]string, error) {
	out := []string{}
	terms := search.SettingsTerms(q)
	if terms == "" {
		return out, nil
	}
	index, err := x.get(ctx)
	if err != nil {
		return nil, err
	}
	for _, expr := range []string{search.Query(terms), search.PrefixQuery(terms)} {
		ids, err := index.Match(ctx, expr)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			if !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
	}
	return out, nil
}

// The longest query read: longer than any sentence about a setting.
const maxSettingsQuery = 200

func (s *Server) handleSettingsSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if len(q) > maxSettingsQuery {
		end := maxSettingsQuery
		for end > 0 && !utf8.RuneStart(q[end]) {
			end--
		}
		q = q[:end]
	}
	ids, err := s.settingsSearch.find(r.Context(), q)
	if err != nil {
		internalError(w, r, "search settings", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": ids})
}
