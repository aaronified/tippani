package grimmory

// ProviderRatingsOf reads the ratings of the sites Grimmory looks a book up on out of a metadata object keyed the way its API
// names them (goodreadsRating, goodreadsReviewCount, hardcoverRating, ...), with the same scales, order and forgiveness as
// the API path (ADR-0963). internal/grimmory/gdb builds that object from the database's columns so both ways give the same
// ratings for the same book.
func ProviderRatingsOf(meta map[string]any) []ProviderRating { return providerRatings(meta) }
