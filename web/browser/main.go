package main

import (
	"github.com/veltylabs/alert_manager/ui"
	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/router/loopback"
	"webtyp.com/view"
	"webtyp.com/storage/mem"
	"webtyp.com/orm"
)

func main() {
	db := orm.New(mem.New())
	m, _ := alertmanager.New(db, alertmanager.Deps{})
	caller := loopback.WithTenant("tenant-1", m)
	caller = view.NewRecords().Caller(caller)

	_ = ui.Screens(caller)
}
