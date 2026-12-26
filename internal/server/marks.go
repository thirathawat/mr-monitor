package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// maxBodyBytes is far above the longest link.
const maxBodyBytes = 16 << 10

type snoozeJSON struct {
	Revision string `json:"revision"`
}

type selfReviewJSON struct {
	HeadSHA string `json:"headSha"`
}

type followJSON struct {
	Link string `json:"link"`
}

func addMarkRoutes(mux *http.ServeMux, desk desk) {
	mux.Handle("PUT /api/snoozes/{id}", handleMark(func(r *http.Request, id int64) error {
		var snooze snoozeJSON
		if err := readJSON(r, &snooze); err != nil {
			return err
		}
		if snooze.Revision == "" {
			return fmt.Errorf("%w: no revision", errRequestInvalid)
		}
		return desk.Snooze(r.Context(), id, snooze.Revision)
	}))
	mux.Handle("DELETE /api/snoozes/{id}", handleUnmark(desk.Wake))
	mux.Handle("PUT /api/self-reviews/{id}", handleMark(func(r *http.Request, id int64) error {
		var selfReview selfReviewJSON
		if err := readJSON(r, &selfReview); err != nil {
			return err
		}
		if selfReview.HeadSHA == "" {
			return fmt.Errorf("%w: no commit", errRequestInvalid)
		}
		return desk.MarkSelfReviewed(r.Context(), id, selfReview.HeadSHA)
	}))
	mux.Handle("DELETE /api/self-reviews/{id}", handleUnmark(desk.UnmarkSelfReviewed))
	mux.Handle("POST /api/follows", handlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		var follow followJSON
		if err := readJSON(r, &follow); err != nil {
			return err
		}
		if err := desk.Follow(r.Context(), follow.Link); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	mux.Handle("DELETE /api/follows/{id}", handleUnmark(desk.Unfollow))
}

// handleMark calls change with the ID in the path and answers without a body.
func handleMark(change func(r *http.Request, id int64) error) handlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			return fmt.Errorf("%w: read the ID: %w", errRequestInvalid, err)
		}
		if err := change(r, id); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func handleUnmark(unmark func(ctx context.Context, id int64) error) handlerFunc {
	return handleMark(func(r *http.Request, id int64) error { return unmark(r.Context(), id) })
}

func readJSON(r *http.Request, target any) error {
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxBodyBytes)).Decode(target); err != nil {
		return fmt.Errorf("%w: %w", errRequestInvalid, err)
	}
	return nil
}
