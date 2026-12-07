package tests

import (
	"testing"

	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/notify"
	"webtyp.com/orm"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
)

const tenant = "t"

// seqIDs entrega ids distintos: id-1, id-2…
type seqIDs struct{ n int }

func (g *seqIDs) NewID() string {
	g.n++
	return fmt.Sprintf("id-%d", g.n)
}

// newModule arma el módulo sobre una base en memoria, con un registro de canales vacío.
func newModule(t *testing.T) (*alertmanager.Module, *orm.DB) {
	t.Helper()
	db := orm.New(mem.New())
	mod, err := alertmanager.New(db, alertmanager.Deps{IDs: &seqIDs{}, Registry: &notify.Registry{}, TenantID: tenant})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return mod, db
}

// call ejecuta una operación del módulo como userID y devuelve su error.
func call(caller router.Caller, entity string, action model.Action, args model.Encodable, out model.Decodable) error {
	var err error
	caller.Call(router.Operation{Module: alertmanager.ModelName, Entity: entity, Action: action}, args, out, func(e error) { err = e })
	return err
}

func create(caller router.Caller, rec model.Model, out model.Decodable) error {
	return call(caller, rec.ModelName(), model.Create, &crud.CreateArgs{Records: []model.Model{rec}}, out)
}
