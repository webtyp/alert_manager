package seed

import (
	alertmanager "github.com/veltylabs/alert_manager"
	"github.com/veltylabs/alert_manager/migrate"
	"github.com/veltylabs/alert_manager/ui"
	"webtyp.com/crud"
	"webtyp.com/ddl"
	"webtyp.com/lang"
	"webtyp.com/notify"
	"webtyp.com/notify/notifytest"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

const (
	demoTenantID              = "tenant-demo"
	demoDriverLabel lang.Text = "Demo channel"
	demoSenderLabel lang.Text = "Sender"
)

// demoDriver construye canales de tipo DemoKind que guardan cada envío en memoria: la demostración no sale a la red.
type demoDriver struct{}

func (demoDriver) Kind() string     { return DemoKind }
func (demoDriver) Label() lang.Text { return "Demo channel" }
func (demoDriver) Fields() []notify.Field {
	return []notify.Field{{Key: senderKey, Label: demoSenderLabel}}
}
func (demoDriver) New(c notify.Config, _ notify.SecretResolver) (notify.Channel, error) {
	return &notifytest.Recorder{ChannelName: c.Name}, nil
}

// Demo crea una demostración ejecutable de alert_manager sobre una base en memoria: el canal, la regla y la persona de Load,
// vistos por el usuario u1.
//
// Ejemplo: demo, err := seed.Demo()
func Demo() (view.Demo, error) {
	ids, err := unixid.NewUnixID()
	if err != nil {
		return view.Demo{}, err
	}
	reg := &notify.Registry{}
	if err := reg.RegisterDriver(demoDriver{}); err != nil {
		return view.Demo{}, err
	}
	mod, err := alertmanager.New(orm.New(mem.New()), alertmanager.Deps{IDs: ids, Registry: reg, TenantID: demoTenantID})
	if err != nil {
		return view.Demo{}, err
	}
	if _, err := Load(mod, demoTenantID); err != nil {
		return view.Demo{}, err
	}
	return view.Demo{
		Label:      string(ui.Label),
		Timezone:   "America/Santiago",
		Cases:      []view.DemoCase{{ActingAs: "u1"}},
		Modules:    []crud.Module{mod},
		Migrations: []ddl.Step{{Name: alertmanager.ModelName, Run: migrate.Migrate}},
		Screens:    func(d view.BrowserDeps) []view.Screen { return ui.Screens(d.Caller) },
	}, nil
}
