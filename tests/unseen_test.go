package tests

import (
	"testing"

	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/notify"
	"webtyp.com/orm"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
)

type fixedIDs struct{}

func (fixedIDs) NewID() string { return "id" }

// unseenModule guarda dos avisos para u1 (uno de agenda, otro de farmacia, este último ya visto) y uno de agenda para u2.
func unseenModule(t *testing.T) *alertmanager.Module {
	t.Helper()
	db := orm.New(mem.New())
	rows := []model.Model{
		&alertmanager.AlertRecord{Id: "a1", TenantId: "t", Code: "c", Subject: "s", Body: "b", SourceModule: "agenda"},
		&alertmanager.AlertRecord{Id: "a2", TenantId: "t", Code: "c", Subject: "s", Body: "b", SourceModule: "farmacia"},
		&alertmanager.AlertDelivery{Id: "d1", TenantId: "t", AlertId: "a1", RecipientId: "u1"},
		&alertmanager.AlertDelivery{Id: "d2", TenantId: "t", AlertId: "a2", RecipientId: "u1"},
		&alertmanager.AlertDelivery{Id: "d3", TenantId: "t", AlertId: "a1", RecipientId: "u2"},
		&alertmanager.AlertDelivery{Id: "d4", TenantId: "t", AlertId: "a2", RecipientId: "u1", SeenAt: 5},
	}
	for _, r := range rows {
		if err := db.Create(r); err != nil {
			t.Fatalf("create %s: %v", r.ModelName(), err)
		}
	}
	mod, err := alertmanager.New(db, alertmanager.Deps{IDs: fixedIDs{}, Registry: &notify.Registry{}, TenantID: "t"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return mod
}

func readUnseen(t *testing.T, mod *alertmanager.Module, user, sourceModule string) int64 {
	t.Helper()
	var out alertmanager.UnseenCountResultList
	var callErr error
	crud.LoopbackActingAs(nil, user, mod).Call(
		router.Operation{Module: "alert_manager", Entity: "unseen_count_result", Action: model.Read},
		&crud.ReadArgs{Filter: &alertmanager.UnseenCountResult{SourceModule: sourceModule}}, &out,
		func(err error) { callErr = err })
	if callErr != nil {
		t.Fatalf("read: %v", callErr)
	}
	if len(out) != 1 {
		t.Fatalf("got %d rows, want 1", len(out))
	}
	return out[0].Count
}

func TestUnseen_CountsOnlyTheCallersUnseenAlerts(t *testing.T) {
	if got := readUnseen(t, unseenModule(t), "u1", ""); got != 2 {
		t.Errorf("u1 has 2 unseen deliveries (d1, d2), got %d", got)
	}
}

func TestUnseen_FilterCountsOnlyThatModule(t *testing.T) {
	if got := readUnseen(t, unseenModule(t), "u1", "agenda"); got != 1 {
		t.Errorf("u1 has 1 unseen alert from agenda (d1), got %d", got)
	}
}
