package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"l0/internal/cache"
	"l0/internal/model"
)

// fakePool is nil in tests because handler path for GET uses only cache when hit
// and on miss would call DB; we avoid miss by pre-populating cache.

func TestOrderHandler_CacheHit(t *testing.T) {
	orderCache := cache.NewOrderCache(nil)
	order := &model.Order{OrderUID: "uid-123", TrackNumber: "TN-1"}
	orderCache.SetOrder(order)

	h := OrderHandler(nil, orderCache)
	req := httptest.NewRequest(http.MethodGet, "/order/uid-123", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var got model.Order
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if got.OrderUID != "uid-123" || got.TrackNumber != "TN-1" {
		t.Fatalf("unexpected payload: %+v", got)
	}
}
