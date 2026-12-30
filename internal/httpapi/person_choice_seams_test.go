package httpapi

import (
	"context"

	"tippani/internal/metadata"
)

func findNobody(context.Context, string, string, metadata.PersonSources) ([]metadata.PersonOption, error) {
	return nil, nil
}

func refNobody(context.Context, string, metadata.PersonRef, metadata.PersonSources) (*metadata.PersonOption, error) {
	return nil, nil
}
