package server

import (
	"context"
	"net/http"
	"strconv"

	"github.com/thirathawat/mr-monitor/internal/delivery"
)

// deliveryReporter is what the route of the deliveries needs.
type deliveryReporter interface {
	Report(ctx context.Context) ([]delivery.Delivery, error)
}

type deliveriesJSON struct {
	MergeRequests []deliveryJSON `json:"mergeRequests"`
}

type deliveryJSON struct {
	ID       string       `json:"id"`
	Branches []branchJSON `json:"branches"`
}

type branchJSON struct {
	Name  string         `json:"name"`
	State delivery.State `json:"state"`
}

func addDeliveryRoute(mux *http.ServeMux, reporter deliveryReporter) {
	mux.Handle("GET /api/deliveries", handlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		deliveries, err := reporter.Report(r.Context())
		if err != nil {
			return err
		}
		answer := deliveriesJSON{MergeRequests: make([]deliveryJSON, 0, len(deliveries))}
		for _, delivery := range deliveries {
			answer.MergeRequests = append(answer.MergeRequests, newDeliveryJSON(delivery))
		}
		return writeJSON(w, http.StatusOK, answer)
	}))
}

func newDeliveryJSON(delivery delivery.Delivery) deliveryJSON {
	branches := make([]branchJSON, 0, len(delivery.Branches))
	for _, branch := range delivery.Branches {
		branches = append(branches, branchJSON{
			Name:  branch.Name,
			State: branch.State,
		})
	}
	return deliveryJSON{
		ID:       strconv.FormatInt(delivery.MergeRequestID, 10),
		Branches: branches,
	}
}
