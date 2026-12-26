package server

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/thirathawat/mr-monitor/internal/review"
)

// desk is what the routes of the queue and its marks need.
type desk interface {
	Load(ctx context.Context) (review.Queue, error)
	Snooze(ctx context.Context, mergeRequestID int64, revision string) error
	Wake(ctx context.Context, mergeRequestID int64) error
	MarkSelfReviewed(ctx context.Context, mergeRequestID int64, headSHA string) error
	UnmarkSelfReviewed(ctx context.Context, mergeRequestID int64) error
	Follow(ctx context.Context, link string) error
	Unfollow(ctx context.Context, mergeRequestID int64) error
}

type queueJSON struct {
	Yours    []itemJSON `json:"yours"`
	Waiting  []itemJSON `json:"waiting"`
	Drafts   []itemJSON `json:"drafts"`
	Snoozed  []itemJSON `json:"snoozed"`
	Finished []itemJSON `json:"finished"`
}

type itemJSON struct {
	ID        string      `json:"id"`
	Project   string      `json:"project"`
	Reference string      `json:"reference"`
	Title     string      `json:"title"`
	URL       string      `json:"url"`
	Author    string      `json:"author"`
	Role      review.Role `json:"role"`
	// StackedOn is the reference of the merge request below in the same project.
	StackedOn      *string      `json:"stackedOn"`
	Step           review.Step  `json:"step"`
	State          review.State `json:"state"`
	Revision       string       `json:"revision"`
	HeadSHA        string       `json:"headSha"`
	IsSnoozed      bool         `json:"isSnoozed"`
	IsSelfReviewed bool         `json:"isSelfReviewed"`
	IsFollowed     bool         `json:"isFollowed"`
	CreatedAt      time.Time    `json:"createdAt"`
}

func addQueueRoutes(mux *http.ServeMux, desk desk) {
	mux.Handle("GET /api/queue", handlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		queue, err := desk.Load(r.Context())
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusOK, queueJSON{
			Yours:    newItemsJSON(queue.Yours),
			Waiting:  newItemsJSON(queue.Waiting),
			Drafts:   newItemsJSON(queue.Drafts),
			Snoozed:  newItemsJSON(queue.Snoozed),
			Finished: newItemsJSON(queue.Finished),
		})
	}))
}

func newItemJSON(item review.Item) itemJSON {
	var stackedOn *string
	if item.Base != nil {
		stackedOn = new(fmt.Sprintf("!%d", item.Base.IID))
	}
	return itemJSON{
		ID:             strconv.FormatInt(item.ID, 10),
		Project:        item.Project,
		Reference:      fmt.Sprintf("%s!%d", item.Project, item.IID),
		Title:          item.Title,
		URL:            item.URL,
		Author:         item.Author,
		Role:           item.Role,
		StackedOn:      stackedOn,
		Step:           item.Step,
		State:          item.State,
		Revision:       item.Revision,
		HeadSHA:        item.HeadSHA,
		IsSnoozed:      item.IsSnoozed,
		IsSelfReviewed: item.IsSelfReviewed,
		IsFollowed:     item.IsFollowed,
		CreatedAt:      item.CreatedAt,
	}
}

// newItemsJSON returns a list that is never null in JSON.
func newItemsJSON(items []review.Item) []itemJSON {
	list := make([]itemJSON, 0, len(items))
	for _, item := range items {
		list = append(list, newItemJSON(item))
	}
	return list
}
