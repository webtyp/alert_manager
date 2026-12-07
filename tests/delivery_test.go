package tests

import (
	"testing"

	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Solo el destinatario de un envío lo marca como visto.
func TestDelivery_OnlyRecipientMarksSeen(t *testing.T) {
	mod, db := newModule(t)
	if err := db.Create(&alertmanager.AlertDelivery{Id: "d1", TenantId: tenant, AlertId: "a1", RecipientId: "u1"}); err != nil {
		t.Fatal(err)
	}
	args := &crud.UpdateArgs{IDs: []string{"d1"}, Fields: []string{"seen_at"}, Record: &alertmanager.AlertDelivery{SeenAt: 5}}

	if err := call(crud.LoopbackActingAs(nil, "u2", mod), "alert_delivery", model.Update, args, nil); err == nil {
		t.Fatal("u2 marked u1's delivery as seen")
	}
	if err := call(crud.LoopbackActingAs(nil, "u1", mod), "alert_delivery", model.Update, args, nil); err != nil {
		t.Fatalf("u1 marks its own delivery: %v", err)
	}
}
