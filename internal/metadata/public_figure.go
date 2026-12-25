package metadata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// A SPEAKER IS LOOKED UP BY NAME, AND A NAME IS NOT A PERSON (ADR-0990).
//
// An author is told from a namesake by the books the reader has; a speaker has
// no book. So a by-name answer is taken only where the name has one clear human
// behind it, which is all of:
//
//   - English Wikipedia has an article at exactly that name (redirects followed),
//     and it is not a disambiguation page. Where a name is shared and nobody
//     owns it ("John Smith") the page at it lists them, and nothing is taken.
//   - the article's Wikidata item is a human (P31 = Q5). "Mom" and "Grandma"
//     redirect to the articles on mothers and grandparents.
//   - the name is what that person is called: the article's title, or the item's
//     English or all-language label or one of its aliases. A redirect from a
//     name to somebody else's article (a spouse, a parent) is not them.

// wdHuman is Wikidata's "human".
const wdHuman = "Q5"

// ResolvePublicFigure answers who name is, from Wikipedia and Wikidata: Key is
// the Wikidata id. A zero value with no error is "no one clear person"; an error
// is that one of the two did not answer.
func ResolvePublicFigure(ctx context.Context, name string) (AuthorResolution, error) {
	name = strings.TrimSpace(name)
	// The characters no article title holds, one of which would make the query
	// ask about two pages.
	if name == "" || strings.ContainsAny(name, "|#<>[]{}") {
		return AuthorResolution{}, nil
	}
	base := wikipediaHostFor("en")
	q := url.Values{
		"action": {"query"}, "titles": {name}, "redirects": {"1"},
		"prop": {"extracts|pageimages|pageprops|info"}, "exintro": {"1"}, "explaintext": {"1"},
		"piprop": {"original"}, "ppprop": {"disambiguation|wikibase_item"}, "inprop": {"url"},
		"format": {"json"}, "formatversion": {"2"},
	}
	var wp struct {
		Query struct {
			Pages []mwPage `json:"pages"`
		} `json:"query"`
	}
	if err := getJSON(ctx, "wikipedia", base+"/w/api.php?"+q.Encode(), &wp); err != nil {
		return AuthorResolution{}, err
	}
	if len(wp.Query.Pages) != 1 {
		return AuthorResolution{}, nil
	}
	page := wp.Query.Pages[0]
	qid, _ := page.Props["wikibase_item"].(string)
	if page.Missing || page.disambiguation() || qid == "" {
		return AuthorResolution{}, nil
	}

	q = url.Values{"action": {"wbgetentities"}, "ids": {qid}, "props": {"claims|labels|aliases"}, "languages": {"en|mul"}, "format": {"json"}}
	var wd struct {
		Entities map[string]struct {
			Labels map[string]struct {
				Value string `json:"value"`
			} `json:"labels"`
			Aliases map[string][]struct {
				Value string `json:"value"`
			} `json:"aliases"`
			Claims map[string][]wdStatement `json:"claims"`
		} `json:"entities"`
	}
	if err := getJSON(ctx, "wikidata", wikidataBase+"/w/api.php?"+q.Encode(), &wd); err != nil {
		return AuthorResolution{}, err
	}
	item, ok := wd.Entities[qid]
	if !ok {
		return AuthorResolution{}, errors.New("wikidata: no entity in the answer")
	}
	human := false
	for _, st := range item.Claims["P31"] {
		human = human || st.entityID() == wdHuman
	}
	// "mul" is where Wikidata keeps what a person is called in every language:
	// "Gandhi" and "Atatürk" are there and not under "en".
	called := foldRole(name) == foldRole(page.Title)
	for _, lang := range []string{"en", "mul"} {
		called = called || foldRole(name) == foldRole(item.Labels[lang].Value)
		for _, a := range item.Aliases[lang] {
			called = called || foldRole(name) == foldRole(a.Value)
		}
	}
	if !human || !called || foldRole(name) == "" {
		return AuthorResolution{}, nil
	}

	bio, _, _ := strings.Cut(strings.TrimSpace(page.Extract), "\n")
	res := AuthorResolution{
		Key:         qid,
		Name:        strings.TrimSpace(page.Title),
		WikidataQID: qid,
		Bio:         capExtract(bio),
		Born:        wikidataLifeYear(item.Claims["P569"]),
		Died:        wikidataLifeYear(item.Claims["P570"]),
		ImageURL:    commonsFileURL(item.Claims["P18"]),
		// The signature of the same item, so it costs no further question.
		SignatureURL: commonsFileURL(item.Claims["P109"]),
		Links: map[string]string{
			"wikipedia": page.page(base, "/wiki/").URL,
			"wikidata":  "https://www.wikidata.org/wiki/" + qid,
		},
	}
	if res.ImageURL == "" {
		res.ImageURL = strings.TrimSpace(page.Original.Source)
	}
	return res, nil
}

// getJSON asks who for one JSON answer; anything but a 200 holding JSON is an
// error naming who.
func getJSON(ctx context.Context, who, address string, into any) error {
	body, status, err := httpGet(ctx, address, "")
	if err != nil {
		return fmt.Errorf("%s: %w", who, err)
	}
	if status != 200 {
		return fmt.Errorf("%s: status %d", who, status)
	}
	if err := json.Unmarshal(body, into); err != nil {
		return fmt.Errorf("%s: %w", who, err)
	}
	return nil
}

// ranked is the statements of one property that stand, the preferred first.
func ranked(sts []wdStatement) []wdStatement {
	var first, rest []wdStatement
	for _, st := range sts {
		switch st.Rank {
		case "preferred":
			first = append(first, st)
		case "deprecated":
		default:
			rest = append(rest, st)
		}
	}
	return append(first, rest...)
}

// commonsFileURL is the Commons address of the file a P18 or P109 names, "" for
// none.
func commonsFileURL(sts []wdStatement) string {
	for _, st := range ranked(sts) {
		var file string
		if json.Unmarshal(st.Mainsnak.DataValue.Value, &file) == nil && strings.TrimSpace(file) != "" {
			return "https://commons.wikimedia.org/wiki/Special:FilePath/" + url.PathEscape(strings.TrimSpace(file)) + "?width=600"
		}
	}
	return ""
}

// wikidataLifeYear is the year of a birth or death as a record writes it: "1881",
// "384 BCE", or "" where Wikidata knows only the decade or less.
func wikidataLifeYear(sts []wdStatement) string {
	for _, st := range ranked(sts) {
		var v struct {
			Time      string `json:"time"` // "+1881-00-00T00:00:00Z"
			Precision int    `json:"precision"`
		}
		if json.Unmarshal(st.Mainsnak.DataValue.Value, &v) != nil || v.Precision < 9 || len(v.Time) < 2 {
			continue
		}
		digits, _, _ := strings.Cut(v.Time[1:], "-")
		year, err := strconv.Atoi(digits)
		if err != nil || year == 0 {
			continue
		}
		if v.Time[0] == '-' {
			return strconv.Itoa(year) + " BCE"
		}
		return fmt.Sprintf("%04d", year)
	}
	return ""
}
