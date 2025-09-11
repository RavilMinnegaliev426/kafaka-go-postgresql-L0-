package cache

import (
	"testing"
	"time"

	"l0/internal/model"
)

func TestOrderCache_SetGetOrder(t *testing.T) {
	c := NewOrderCache(nil)

	order := &model.Order{OrderUID: "uid-1", TrackNumber: "TN123", DateCreated: time.Now()}
	c.SetOrder(order)

	got, ok := c.GetOrder("uid-1")
	if !ok {
		t.Fatalf("expected ok=true for existing order")
	}
	if got == nil || got.OrderUID != "uid-1" || got.TrackNumber != "TN123" {
		t.Fatalf("unexpected order: %+v", got)
	}
}

func TestOrderCache_RequestMarker(t *testing.T) {
	c := NewOrderCache(nil)

	if c.HasBeenRequested("uid-2") {
		t.Fatalf("order should not be marked requested yet")
	}

	c.MarkAsRequested("uid-2")
	if !c.HasBeenRequested("uid-2") {
		t.Fatalf("order should be marked requested after MarkAsRequested")
	}

	// After only MarkAsRequested, GetOrder should not return a full order (TrackNumber is empty)
	if _, ok := c.GetOrder("uid-2"); ok {
		t.Fatalf("expected cache miss for marker-only entry")
	}

	// After SetOrder, GetOrder should hit
	c.SetOrder(&model.Order{OrderUID: "uid-2", TrackNumber: "TN456"})
	if _, ok := c.GetOrder("uid-2"); !ok {
		t.Fatalf("expected cache hit after SetOrder")
	}
}
