//go:build integration

package store

import (
	"testing"
)

// TestRecordDeliveryIdempotent proves the X-GitHub-Delivery idempotency gate:
// the first record is new, a replay of the same id is not.
func TestRecordDeliveryIdempotent(t *testing.T) {
	ctx := t.Context()
	const id = "delivery-abc-123"

	isNew, err := testStore.RecordDelivery(ctx, id, "push")
	if err != nil {
		t.Fatalf("first RecordDelivery: %v", err)
	}
	if !isNew {
		t.Error("first RecordDelivery isNew = false, want true")
	}

	isNew, err = testStore.RecordDelivery(ctx, id, "push")
	if err != nil {
		t.Fatalf("replayed RecordDelivery: %v", err)
	}
	if isNew {
		t.Error("replayed RecordDelivery isNew = true, want false (already recorded)")
	}
}
