package httpapi

import (
	"net/http"

	"tippani/internal/olog"
)

// pictureOwnedBy reports whether the stored picture `name` is one of reader uid's
// own: a cover, a poster, a person's or character's portrait or signature, a picture
// offered in one of their questions about a person, a board's
// or anthology's picture, a sticker, or their avatar (ADR-0952). The names are random
// and unguessable, which was the whole protection before; this makes the rule the
// same as every other read here, where another reader's row is a 404. An admin also
// sees every avatar, because the user list shows them.
//
// A failed lookup answers false: a gate that fails open is not a gate.
func (s *Server) pictureOwnedBy(uid int64, admin bool, name string) bool {
	var owned bool
	err := s.Store.DB.QueryRow(`SELECT
		EXISTS(SELECT 1 FROM books       WHERE cover_path = ?1 AND user_id = ?2)
	 OR EXISTS(SELECT 1 FROM movies      WHERE poster_path = ?1 AND user_id = ?2)
	 OR EXISTS(SELECT 1 FROM people      WHERE (image_path = ?1 OR signature_path = ?1) AND user_id = ?2)
	 OR EXISTS(SELECT 1 FROM person_choice_options WHERE image_path = ?1 AND image_path <> '' AND user_id = ?2)
	 OR EXISTS(SELECT 1 FROM person_choice_options WHERE signature_path = ?1 AND signature_path <> '' AND user_id = ?2)
	 OR EXISTS(SELECT 1 FROM characters  WHERE image_path = ?1 AND user_id = ?2)
	 OR EXISTS(SELECT 1 FROM work_cast   WHERE character_image_path = ?1 AND user_id = ?2)
	 OR EXISTS(SELECT 1 FROM boards      WHERE image_path = ?1 AND user_id = ?2)
	 OR EXISTS(SELECT 1 FROM anthologies WHERE (cover_path = ?1 OR poster_path = ?1) AND user_id = ?2)
	 OR EXISTS(SELECT 1 FROM stickers    WHERE path = ?1 AND user_id = ?2)
	 OR EXISTS(SELECT 1 FROM users       WHERE avatar_path = ?1 AND (id = ?2 OR ?3))`,
		name, uid, admin).Scan(&owned)
	if err != nil {
		olog.Warnf(olog.CodeCoverOwner, "[cover] ownership lookup for %s failed: %v", name, err)
		return false
	}
	return owned
}

// requirePictureOwner writes the 404 and returns false when the signed-in reader does
// not own `name`. The body is the one a missing file gets, so a stranger cannot tell
// a file that exists from one that does not.
func (s *Server) requirePictureOwner(w http.ResponseWriter, r *http.Request, name string) bool {
	if s.pictureOwnedBy(userID(r), isAdmin(r), name) {
		return true
	}
	writeErr(w, http.StatusNotFound, "not found")
	return false
}
