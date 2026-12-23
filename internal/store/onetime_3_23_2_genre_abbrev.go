package store

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"tippani/internal/olog"
)

// 3.23.2: IGDB's bracketed abbreviations leave the genre names, once.
//
// IGDB names a genre "Role-playing (RPG)", and the app's title-casing stored it
// as "Role-playing (rpg)". From this release the abbreviation is dropped on the
// way in (httpapi's titleCaseGenre); this renames what is already stored. A
// reader who has both names keeps one row.
//
// RETIRING THIS FILE. Delete it and its test; nothing else mentions it.

func init() {
	RegisterOneTimePass(OneTimePass{
		Version: "3.23.2",
		Name:    "3.23.2-genre-abbrev",
		Why:     `drop IGDB's bracketed abbreviation from stored genre names ("Role-playing (rpg)")`,
		Run:     dropGenreAbbreviations,
	})
}

// Its own copy of the pattern, not httpapi's: a one-time pass is a statement
// about what one release did, and keeps doing that if the live rule changes.
var storedGenreAbbrev = regexp.MustCompile(`(?i)\s*\((?:rpg|rts|tbs)\)$`)

func dropGenreAbbreviations(tx *sql.Tx, env OneTimeEnv) error {
	if env.FreshInstall {
		return nil
	}
	type genre struct {
		id, user int64
		name     string
	}
	rows, err := tx.Query(`SELECT id, user_id, name FROM genres
		WHERE lower(name) LIKE '%(rpg)' OR lower(name) LIKE '%(rts)' OR lower(name) LIKE '%(tbs)'`)
	if err != nil {
		return err
	}
	var found []genre
	for rows.Next() {
		var g genre
		if err := rows.Scan(&g.id, &g.user, &g.name); err != nil {
			rows.Close()
			return err
		}
		found = append(found, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	renamed := 0
	for _, g := range found {
		name := strings.TrimSpace(storedGenreAbbrev.ReplaceAllString(g.name, ""))
		if name == "" || name == g.name {
			continue
		}
		// The works holding it, read before the links move.
		works := map[string][]int64{}
		for _, kind := range []string{"book", "movie"} {
			ids, err := genreLinkIDs(tx, `SELECT `+kind+`_id FROM `+kind+`_genres WHERE genre_id = ?`, g.id)
			if err != nil {
				return err
			}
			works[kind] = ids
		}
		var target int64
		err := tx.QueryRow(`SELECT id FROM genres WHERE user_id = ? AND lower(name) = lower(?) AND id <> ?
			ORDER BY id LIMIT 1`, g.user, name, g.id).Scan(&target)
		switch {
		case err == sql.ErrNoRows:
			if _, err := tx.Exec(`UPDATE genres SET name = ? WHERE id = ?`, name, g.id); err != nil {
				return fmt.Errorf("rename genre %d: %w", g.id, err)
			}
		case err != nil:
			return err
		default:
			// OR IGNORE: a work already carrying both keeps the one link, and the
			// delete below takes the other.
			for _, kind := range []string{"book", "movie"} {
				if _, err := tx.Exec(`UPDATE OR IGNORE `+kind+`_genres SET genre_id = ? WHERE genre_id = ?`, target, g.id); err != nil {
					return fmt.Errorf("merge genre %d: %w", g.id, err)
				}
				if _, err := tx.Exec(`DELETE FROM `+kind+`_genres WHERE genre_id = ?`, g.id); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(`DELETE FROM genres WHERE id = ?`, g.id); err != nil {
				return err
			}
		}
		// genre_text is the names space-joined, and is what search reads.
		for kind, ids := range works {
			for _, id := range ids {
				if _, err := tx.Exec(`UPDATE `+kind+`s SET genre_text = COALESCE((
					SELECT group_concat(name, ' ') FROM (
						SELECT g.name AS name FROM `+kind+`_genres l JOIN genres g ON g.id = l.genre_id
						 WHERE l.`+kind+`_id = ? ORDER BY l.rowid)), '') WHERE id = ?`, id, id); err != nil {
					return fmt.Errorf("genre text of %s %d: %w", kind, id, err)
				}
			}
		}
		renamed++
	}
	if renamed > 0 {
		olog.Printf("[store] genres: %d abbreviation(s) dropped from stored names", renamed)
	}
	return nil
}

// genreLinkIDs reads one integer column.
func genreLinkIDs(tx *sql.Tx, query string, args ...any) ([]int64, error) {
	rows, err := tx.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
