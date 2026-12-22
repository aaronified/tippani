package grimmory

import (
	"encoding/json"
	"testing"
)

// The answers below have the shape the owner's Grimmory v3.5.1 gave on 9 December 2026 (values changed, no private
// text). They are what the code was wrong about: the books are in `content` with the paging in a `page` object, and a
// book carries no top-level `rating`, `personalRating`, `readStatus` or `thumbnailUrl` until the reader sets one, with
// the public ratings in the metadata.
const realPage = `{
  "content": [
    {"id": 1, "libraryId": 2, "libraryName": "Comics and Graphic Novels", "isPhysical": false, "metadataMatchScore": 0.9,
     "addedOn": "2026-05-01T10:00:00",
     "primaryFile": {"id": 11, "bookId": 1, "bookType": "CBX", "extension": "cbz", "fileName": "Batman.cbz", "fileSizeKb": 1200},
     "alternativeFormats": [],
     "metadata": {"title": "Batman", "authors": ["Alan Moore", "Brian Bolland"], "publishedDate": "2008-03-04",
                  "goodreadsRating": 4.41, "goodreadsReviewCount": 1234, "hardcoverRating": 4.2, "hardcoverReviewCount": 87,
                  "amazonRating": 4.5, "amazonReviewCount": 3021}},
    {"id": 2, "libraryId": 1, "libraryName": "Fiction", "isPhysical": false, "readStatus": "READ",
     "primaryFile": {"id": 12, "bookId": 2, "bookType": "EPUB", "extension": "epub"},
     "epubProgress": {"cfi": "epubcfi(/6/104!/4/2/2:10)", "href": null, "percentage": 99.9, "ttsPositionCfi": null},
     "koreaderProgress": {"percentage": 99.9},
     "metadata": {"title": "Dune", "authors": ["Frank Herbert"], "hardcoverRating": 4.3, "doubanRating": 8.9}},
    {"id": 3, "libraryId": 3, "libraryName": "Non Fiction", "isPhysical": false,
     "primaryFile": {"id": 13, "bookId": 3, "bookType": "PDF", "extension": "pdf"},
     "metadata": {"title": "Only a rating out of ten", "authors": ["Someone"], "doubanRating": 8.9, "doubanReviewCount": 40}},
    {"id": 4, "libraryId": 3, "libraryName": "Non Fiction", "isPhysical": false,
     "primaryFile": {"id": 14, "bookId": 4, "bookType": "AZW3", "extension": "azw3"},
     "metadata": {"title": "Nothing rated", "authors": ["Nobody"], "goodreadsRating": 0, "hardcoverRating": null, "amazonRating": 7.5}}
  ],
  "page": {"number": 0, "size": 20, "totalElements": 522, "totalPages": 27, "cursor": "eyJ"},
  "links": []
}`

func realPageItems(t *testing.T, doc string) (items []any, total int, last bool) {
	t.Helper()
	var j any
	if err := json.Unmarshal([]byte(doc), &j); err != nil {
		t.Fatal(err)
	}
	items, total, last, ok := itemsOf(j)
	if !ok {
		t.Fatal("no list of books in a real answer")
	}
	return items, total, last
}

func TestARealPageReadsItsPagingFromThePageObject(t *testing.T) {
	items, total, last := realPageItems(t, realPage)
	if len(items) != 4 || total != 522 || last {
		t.Fatalf("items=%d total=%d last=%v, want 4, 522, false (page 0 of 27)", len(items), total, last)
	}
	end := `{"content": [], "page": {"number": 26, "size": 20, "totalElements": 522, "totalPages": 27}}`
	if _, _, last := realPageItems(t, end); !last {
		t.Fatal("the 27th of 27 pages was not read as the last")
	}
}

func TestProviderRatingsAreReadFromTheMetadataWithTheirScalesAndCounts(t *testing.T) {
	items, _, _ := realPageItems(t, realPage)
	want := map[int][]ProviderRating{
		0: {{"goodreads", 4.41, 5, 1234}, {"hardcover", 4.2, 5, 87}, {"amazon", 4.5, 5, 3021}},
		1: {{"hardcover", 4.3, 5, 0}, {"douban", 8.9, 10, 0}},
		2: {{"douban", 8.9, 10, 40}},
		// 0, null and a mark above its scale are no rating
		3: nil,
	}
	for i, w := range want {
		got := bookFrom(items[i]).ProviderRatings
		if len(got) != len(w) {
			t.Fatalf("book %d: got %+v, want %+v", i, got, w)
		}
		for j := range w {
			if got[j] != w[j] {
				t.Fatalf("book %d rating %d: got %+v, want %+v", i, j, got[j], w[j])
			}
		}
	}
}

func TestAnUnratedGrimmoryBookInheritsNothingFromItsProviderRatings(t *testing.T) {
	items, _, _ := realPageItems(t, realPage)
	for i := range items {
		b := bookFrom(items[i])
		if b.HasPersonalRating || b.PersonalRating != 0 || b.Rating != 0 {
			t.Fatalf("book %d: personal=%v/%d rating=%v; the provider ratings are not the reader's (ADR-0963)", i, b.HasPersonalRating, b.PersonalRating, b.Rating)
		}
	}
}

func TestARealBookKeepsItsFormatStatusAndProgress(t *testing.T) {
	items, _, _ := realPageItems(t, realPage)
	b := bookFrom(items[1])
	if b.ReadStatus != "READ" || !b.HasTextPercent || b.TextPercent != 99.9 {
		t.Fatalf("status=%q percent=%v/%v", b.ReadStatus, b.HasTextPercent, b.TextPercent)
	}
	if len(b.Files) != 1 || b.Files[0].Format != "epub" || b.Files[0].Extension != "epub" {
		t.Fatalf("files = %+v", b.Files)
	}
	c := bookFrom(items[0])
	if len(c.Files) != 1 || c.Files[0].Format != "cbx" || c.Files[0].Extension != "cbz" || c.ReadStatus != "" {
		t.Fatalf("comic: files=%+v status=%q", c.Files, c.ReadStatus)
	}
}
