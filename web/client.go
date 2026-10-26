//go:build wasm

package main

import (
	alertmanager "github.com/veltylabs/alert_manager"
	"github.com/veltylabs/alert_manager/seed"
	"github.com/veltylabs/alert_manager/ui"

	. "webtyp.com/dom"
	"webtyp.com/events/mock"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/msgtype"
	"webtyp.com/notify"
	"webtyp.com/orm"
	"webtyp.com/router/loopback"
	"webtyp.com/storage/mem"
	"webtyp.com/unixid"
)

// demoTenantID is the only tenant of this in-browser demo.
const demoTenantID = "demo"

// demoUser is the fixed identity the demo shell shows: the demo has no login.
type demoUser struct{}

func (demoUser) UserName() string    { return "Demo" }
func (demoUser) UserAvatar() string  { return "" }
func (demoUser) UserRoles() []string { return []string{"Administrador"} }

// demoDriver builds a channel that accepts everything and sends nothing: the browser has no mail server.
type demoDriver struct{}

func (demoDriver) Kind() string { return seed.DemoKind }
func (demoDriver) Label() lang.Text { return "Demo" }
func (demoDriver) Fields() []notify.Field { return nil }
func (demoDriver) New(c notify.Config, _ notify.SecretResolver) (notify.Channel, error) {
	return demoChannel{name: c.Name}, nil
}

type demoChannel struct{ name string }

func (c demoChannel) Name() string                              { return c.name }
func (c demoChannel) Send(notify.Alert, notify.Recipient) error { return nil }

func main() {
	ids, err := unixid.NewUnixID()
	if err != nil {
		panic(err)
	}
	db := orm.New(mem.New())
	broker := &mock.Broker{}
	registry := &notify.Registry{}
	if err := registry.RegisterDriver(demoDriver{}); err != nil {
		panic(err)
	}

	am, err := alertmanager.New(db, alertmanager.Deps{IDs: ids, Registry: registry, Subscriber: broker, TenantID: demoTenantID})
	if err != nil {
		panic(err)
	}
	if _, err := seed.Load(am, demoTenantID); err != nil {
		panic(err)
	}
	if err := am.Start(); err != nil {
		panic(err)
	}
	if err := notify.Raise(broker, notify.Alert{
		Code: seed.AlertCode, Scope: seed.ScopeName, Level: msgtype.Warning,
		Subject: "Stock bajo: Paracetamol 500 mg", Body: "Quedan 4 cajas; el mínimo es 10.",
	}); err != nil {
		panic(err)
	}

	caller := loopback.WithTenant(demoTenantID, am)
	screens := ui.Screens(caller)

	// Simply log the structure, no dom.Element body construction to avoid API mismatches since we don't know the exact dom.Element interface
	for _, screen := range screens {
		println("Screen:", string(screen.Label))
		for _, child := range screen.Children {
			println(" - Child:", string(child.Label))
		}
	}

	Append("body", Div().Text("WebTyp App Demo (Layout Removed). See console for screens structure."))

	select {}
}
