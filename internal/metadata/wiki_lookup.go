package metadata

// Wikipedia and Fandom as a READER'S lookup (ADR-0971), and Wikipedia as a keyless
// description supplier beside Fandom.
//
// ONE QUESTION, TWO WIKIS. Both are MediaWiki, so both answer the same single
// request: a search that hands back each hit's lead extract, image and address
// together (`generator=search` with `prop=extracts|pageimages|info`). One round
// trip per side is what lets a phone screen ask "what is this?" and show an answer
// from each without the second call per hit a search-then-summary pair would cost.
//
// THE TWO CALLERS WANT DIFFERENT THINGS FROM THE SAME ANSWER. A person typing a
// query (WikiLookup) takes the best-ranked article, because they can see what came
// back and the ranking is what they asked for. The fill (WikipediaWorkDetails) is
// guessing from a stored title and nobody is watching, so the ranking is not
// enough: the article has to BE the work — same title, and a qualifier that says
// so — or nothing is written. That asymmetry is the whole reason this file has two
// entry points over one fetch.

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// MaxWikiExtract is the longest extract either wiki's answer carries, in
// characters. A lead section is usually a paragraph or three; the cap is for the
// article whose "lead" is a page.
const MaxWikiExtract = 2000

// WikiPage is one article's lead: what a person asked about, in a screen's worth.
type WikiPage struct {
	Title   string
	Extract string
	URL     string
	Image   string
}

// wikiLangRe is a Wikipedia language subdomain: `en`, `bn`, `zh-min-nan`, `simple`.
// It is a whitelist by SHAPE because the value is spliced into a host name.
var wikiLangRe = regexp.MustCompile(`^[a-z]{2,12}(-[a-z0-9]{1,12}){0,2}$`)

// ValidWikiLang reports whether a language code is safe to make a host from.
func ValidWikiLang(lang string) bool { return wikiLangRe.MatchString(lang) }

// wikiSlugRe is a Fandom wiki's slug: one label of a host name.
var wikiSlugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// wikipediaHostFor is the API host for a language. A test that has pointed
// wikipediaBase at a stub gets the stub for every language, because a stub has no
// subdomains to tell apart.
func wikipediaHostFor(lang string) string {
	if wikipediaBase != defaultWikipediaBase {
		return wikipediaBase
	}
	return "https://" + lang + ".wikipedia.org"
}

type mwPage struct {
	Index    int            `json:"index"`
	Title    string         `json:"title"`
	Missing  bool           `json:"missing"`
	Extract  string         `json:"extract"`
	FullURL  string         `json:"fullurl"`
	Props    map[string]any `json:"pageprops"`
	Original struct {
		Source string `json:"source"`
	} `json:"original"`
}

// mediawikiSearch asks one wiki for its best pages for a query, best first, each
// with its lead extract and image. An error means the wiki was not reached or did
// not answer; "nothing found" is a nil slice and no error.
func mediawikiSearch(ctx context.Context, base, apiPath, query string, limit int) ([]mwPage, error) {
	q := url.Values{
		"action": {"query"}, "generator": {"search"}, "gsrsearch": {query},
		"gsrnamespace": {"0"}, "gsrlimit": {strconv.Itoa(limit)},
		"prop":    {"extracts|pageimages|pageprops|info"},
		"exintro": {"1"}, "explaintext": {"1"}, "exlimit": {"max"},
		"piprop": {"original"}, "pilimit": {"max"},
		"ppprop": {"disambiguation"}, "inprop": {"url"},
		"format": {"json"}, "formatversion": {"2"},
	}
	body, status, err := httpGet(ctx, base+apiPath+"?"+q.Encode(), "")
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, errors.New(base + ": status " + strconv.Itoa(status))
	}
	var r struct {
		Query struct {
			Pages []mwPage `json:"pages"`
		} `json:"query"`
	}
	if json.Unmarshal(body, &r) != nil {
		return nil, nil
	}
	pages := r.Query.Pages[:0:0]
	for _, p := range r.Query.Pages {
		if p.Missing || strings.TrimSpace(p.Title) == "" {
			continue
		}
		pages = append(pages, p)
	}
	sort.SliceStable(pages, func(i, j int) bool { return pages[i].Index < pages[j].Index })
	return pages, nil
}

// capExtract trims an extract and cuts it to MaxWikiExtract characters on a
// character boundary, marking the cut.
func capExtract(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= MaxWikiExtract {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:MaxWikiExtract-1])) + "…"
}

func (p mwPage) disambiguation() bool {
	_, ok := p.Props["disambiguation"]
	return ok
}

// page turns a hit into the shape the callers share. base builds the address when
// the wiki did not hand one back.
func (p mwPage) page(base, articlePath string) WikiPage {
	u := strings.TrimSpace(p.FullURL)
	if u == "" {
		u = base + articlePath + url.PathEscape(strings.ReplaceAll(strings.TrimSpace(p.Title), " ", "_"))
	}
	return WikiPage{
		Title:   strings.TrimSpace(p.Title),
		Extract: capExtract(p.Extract),
		URL:     u,
		Image:   strings.TrimSpace(p.Original.Source),
	}
}

// WikipediaLookup answers what a reader's words most likely mean on a language's
// Wikipedia: the best article that is not a disambiguation page and has something
// to say. Nil with no error is "nothing there".
func WikipediaLookup(ctx context.Context, lang, query string) (*WikiPage, error) {
	query = strings.TrimSpace(query)
	if query == "" || !ValidWikiLang(lang) {
		return nil, nil
	}
	base := wikipediaHostFor(lang)
	pages, err := mediawikiSearch(ctx, base, "/w/api.php", query, 5)
	if err != nil {
		return nil, err
	}
	for _, p := range pages {
		if p.disambiguation() || strings.TrimSpace(p.Extract) == "" {
			continue
		}
		w := p.page(base, "/wiki/")
		return &w, nil
	}
	return nil, nil
}

// FandomLookup is WikipediaLookup for one Fandom wiki: the best page of that wiki
// for the query, with its intro and image. A page that exists and says nothing is
// not an answer, as in FandomWorkDetails.
func FandomLookup(ctx context.Context, wiki, query string) (*WikiPage, error) {
	wiki, query = strings.ToLower(strings.TrimSpace(wiki)), strings.TrimSpace(query)
	// A stored wiki is a value a reader once typed, and it becomes a host name here.
	if query == "" || !wikiSlugRe.MatchString(wiki) {
		return nil, nil
	}
	base := strings.Replace(fandomHostFmt, "%s", wiki, 1)
	pages, err := mediawikiSearch(ctx, base, "/api.php", query, 5)
	if err != nil {
		return nil, err
	}
	for _, p := range pages {
		if strings.TrimSpace(p.Extract) == "" {
			continue
		}
		w := p.page(base, "/wiki/")
		return &w, nil
	}
	return nil, nil
}

// wikipediaMediumWords are the words a Wikipedia title's qualifier uses for each
// kind of work: "Dune (2021 film)", "Dune (TV series)", "Tetris (video game)".
var wikipediaMediumWords = map[string][]string{
	"movie": {"film", "movie", "anime"},
	"show":  {"series", "tv", "television", "miniseries", "anime", "show"},
	"game":  {"game", "video"},
}

var wikipediaMediumHint = map[string]string{"movie": "film", "show": "TV series", "game": "video game"}

// wikipediaWorkFits judges whether an article IS the work a row stores, which is
// a stricter question than whether it ranked first. The title has to match whole
// (every word, no extras: "Dune" is not "Dune Messiah"), and a qualifier has to
// say it is this kind of work, or this year of it. A bare title is accepted:
// Wikipedia gives the notable one the plain name and qualifies the rest.
func wikipediaWorkFits(articleTitle, workTitle, mediaType string, year int) bool {
	main, qual := splitTitleQualifier(articleTitle)
	want, _ := splitTitleQualifier(workTitle)
	if foldRole(main) == "" || foldRole(main) != foldRole(want) {
		return false
	}
	if qual == "" {
		return true
	}
	q := foldRole(qual)
	if year != 0 && strings.Contains(q, strconv.Itoa(year)) {
		return true
	}
	for _, w := range strings.Fields(q) {
		for _, m := range wikipediaMediumWords[mediaType] {
			if w == m {
				// A qualifier naming another year ("1984 film") is a remake or a
				// namesake when this work has a year to compare.
				return year == 0 || !hasOtherYear(q, year)
			}
		}
	}
	return false
}

var yearWordRe = regexp.MustCompile(`\b(1[0-9]{3}|20[0-9]{2})\b`)

func hasOtherYear(q string, year int) bool {
	for _, m := range yearWordRe.FindAllString(q, -1) {
		if m != strconv.Itoa(year) {
			return true
		}
	}
	return false
}

// WikipediaWorkDetails asks English Wikipedia for the article that is a stored
// work, as a record carrying a description and an image and nothing else.
//
// KEYLESS, AND THEREFORE A GUESS: the caller gates it on the work being pinned to
// a catalogue (fetchAllMovieSources), which is what makes a wrong match visible
// beside a right one. wikipediaWorkFits is the second line, for the unattended
// fill. Silent on every miss.
func WikipediaWorkDetails(ctx context.Context, title, mediaType string, year int) (*MovieDetails, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, nil
	}
	query := title
	if hint := wikipediaMediumHint[mediaType]; hint != "" {
		query += " " + hint
	}
	base := wikipediaHostFor("en")
	pages, err := mediawikiSearch(ctx, base, "/w/api.php", query, 5)
	if err != nil {
		return nil, err
	}
	for _, p := range pages {
		if p.disambiguation() || !wikipediaWorkFits(p.Title, title, mediaType, year) {
			continue
		}
		w := p.page(base, "/wiki/")
		if w.Extract == "" && w.Image == "" {
			continue
		}
		main, _ := splitTitleQualifier(w.Title)
		return &MovieDetails{
			Source: "wikipedia", SourceID: w.Title, MediaType: mediaType,
			Title: main, Overview: w.Extract, PosterURL: w.Image, PosterThumbURL: w.Image,
		}, nil
	}
	return nil, nil
}
