package tests

import (
	"testing"

	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Un aviso solo se resuelve: cambiar su asunto se rechaza.
func TestRecord_ResolveOnlyStatus(t *testing.T) {
	mod, db := newModule(t)
	if err := db.Create(&alertmanager.AlertRecord{Id: "a1", TenantId: tenant, Code: "c", Subject: "s", Body: "b"}); err != nil {
		t.Fatal(err)
	}
	args := &crud.UpdateArgs{IDs: []string{"a1"}, Fields: []string{"subject"}, Record: &alertmanager.AlertRecord{Subject: "otro"}}

	if err := call(crud.LoopbackActingAs(nil, "u1", mod), "alert_record", model.Update, args, nil); err == nil {
		t.Fatal("the subject of an alert was changed")
	}
}

// Un aviso manual pide su entrega en segundo plano, y la entrega deja una fila por persona activa del área.
func TestRecord_ManualDelivers(t *testing.T) {
	mod, db := newModule(t)
	if err := db.Create(&alertmanager.AlertAssignment{Id: "p1", TenantId: tenant, Scope: "farmacia", RecipientId: "u2", Name: "Ana", IsActive: true}); err != nil {
		t.Fatal(err)
	}
	queue := &callQueue{}
	caller := crud.LoopbackActingAsWithQueue(nil, "u1", queue, mod)

	var saved alertmanager.AlertRecord
	if err := create(caller, &alertmanager.AlertRecord{Scope: "farmacia", Subject: "Falta stock", Body: "b"}, &saved); err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(queue.added) != 1 || queue.added[0].Call != "Deliver" {
		t.Fatalf("queued calls = %+v, want one Deliver", queue.added)
	}
	if _, err := saved.Deliver(crud.CurrentUser{}, mod, "k"); err != nil {
		t.Fatalf("Deliver: %v", err)
	}
	var rows alertmanager.AlertDeliveryList
	err := db.Query(&alertmanager.AlertDelivery{}).ReadList(&rows)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].RecipientId != "u2" || rows[0].AlertId != saved.Id {
		t.Fatalf("deliveries = %+v, want one for u2", rows)
	}
}
