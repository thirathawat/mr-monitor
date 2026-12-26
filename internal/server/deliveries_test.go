package server

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/thirathawat/mr-monitor/internal/delivery"
)

type deliveriesStub []delivery.Delivery

func (s deliveriesStub) Report(context.Context) ([]delivery.Delivery, error) { return s, nil }

func TestDeliveriesAnswersWithTheBranchesOfEachMergeRequest(t *testing.T) {
	handler := New(Config{
		Desk: &deskStub{},
		Deliveries: deliveriesStub{
			{
				MergeRequestID: 42,
				Branches: []delivery.Branch{
					{Name: "beta", State: delivery.StateCurrent},
					{Name: "dev", State: delivery.StateOutdated},
				},
			},
			{MergeRequestID: 43},
		},
	})

	response := send(handler, newRequest(http.MethodGet, "/api/deliveries"))

	if got, want := parseJSON(t, response.Body.Bytes()), readSample(t, "responses/deliveries.json"); response.Code != http.StatusOK || !reflect.DeepEqual(got, want) {
		t.Errorf("GET /api/deliveries = %d %v, want 200 %v", response.Code, got, want)
	}
}
