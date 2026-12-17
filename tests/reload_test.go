package tests

import (
	"testing"

	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/crud"
	"webtyp.com/orm"
)

func reloadRows(t *testing.T, db *orm.DB) alertmanager.AlertChannelReloadList {
	t.Helper()
	var rows alertmanager.AlertChannelReloadList
	err := db.Query(&alertmanager.AlertChannelReload{}).ReadList(&rows)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// Pedir una recarga de canales la hace en el momento y deja la fila en done.
func TestReload_Call(t *testing.T) {
	mod, db := newModule(t)
	queue := &callQueue{}

	if err := create(crud.LoopbackActingAsWithQueue(nil, "u1", queue, mod), &alertmanager.AlertChannelReload{}, nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(queue.done) != 1 {
		t.Fatalf("done calls = %v, want 1", queue.done)
	}
	if rows := reloadRows(t, db); len(rows) != 1 || rows[0].Status != alertmanager.ReloadDone {
		t.Fatalf("reload rows = %+v, want one done", rows)
	}
}

// Una recarga que encuentra un canal sin controlador queda pendiente y la cola guarda el motivo.
func TestReload_FailureKeepsPending(t *testing.T) {
	mod, db := newModule(t)
	if err := db.Create(&alertmanager.AlertChannel{Id: "c1", TenantId: tenant, Name: "correo", Kind: "sin-controlador", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	queue := &callQueue{}

	_ = create(crud.LoopbackActingAsWithQueue(nil, "u1", queue, mod), &alertmanager.AlertChannelReload{}, nil)

	if len(queue.failed) != 1 || queue.failed[0] == "" {
		t.Fatalf("failed reasons = %v, want one", queue.failed)
	}
	if rows := reloadRows(t, db); len(rows) != 1 || rows[0].Status != alertmanager.ReloadPending {
		t.Fatalf("reload rows = %+v, want one pending", rows)
	}
}
