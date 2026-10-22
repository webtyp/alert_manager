package tests

import (
	"testing"

	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/events/mock"
	"webtyp.com/fmt"
	"webtyp.com/lang"
	"webtyp.com/msgtype"
	"webtyp.com/notify"
	"webtyp.com/notify/notifytest"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
)

const (
	testTenant  = "tenant-1"
	otherTenant = "tenant-2"
	testKind    = "test"
	testCode    = "stock.below_minimum"
	testScope   = "pharmacy"
)

// testIDGen is the test double of model.IDGenerator: a module never builds its own generator.
type testIDGen struct{ n int }

func (g *testIDGen) NewID() string {
	g.n++
	return "id-" + fmt.Convert(g.n).String()
}

// recorderDriver is a notify.Driver of kind testKind: every channel it builds is a notifytest.Recorder, kept so a test can
// read what was sent. It resolves every secret the config names, like a real driver, and fails if one is missing.
type recorderDriver struct {
	built   []*notifytest.Recorder
	secrets []notify.Setting // the secrets the last built channel resolved: Key = what the driver asked, Value = what the store answered
	failing string           // the name of the channel whose Send fails with fail; "" = none
	fail    error
}

func (d *recorderDriver) Kind() string { return testKind }

func (d *recorderDriver) Label() lang.Text { return "Recorder" }

func (d *recorderDriver) Fields() []notify.Field { return nil }

func (d *recorderDriver) New(c notify.Config, s notify.SecretResolver) (notify.Channel, error) {
	d.secrets = nil
	for _, want := range c.Secrets {
		value, err := s.Secret(want.Value)
		if err != nil {
			return nil, err
		}
		d.secrets = append(d.secrets, notify.Setting{Key: want.Key, Value: value})
	}
	r := &notifytest.Recorder{ChannelName: c.Name}
	if c.Name == d.failing {
		r.Fail = d.fail
	}
	d.built = append(d.built, r)
	return r, nil
}

// last returns the newest channel built with that name, or nil.
func (d *recorderDriver) last(name string) *notifytest.Recorder {
	for i := len(d.built) - 1; i >= 0; i-- {
		if d.built[i].ChannelName == name {
			return d.built[i]
		}
	}
	return nil
}

// secretStore is a notify.SecretResolver over a slice: Key = secret name, Value = its value.
type secretStore []notify.Setting

func (s secretStore) Secret(name string) (string, error) {
	for _, e := range s {
		if e.Key == name {
			return e.Value, nil
		}
	}
	return "", notify.ErrConfig
}

// rig is a Module over an in-memory database with a broker and a registry that knows the test driver.
type rig struct {
	t      *testing.T
	m      *alertmanager.Module
	broker *mock.Broker
	driver *recorderDriver
}

func newRig(t *testing.T, secrets notify.SecretResolver) *rig {
	t.Helper()
	broker := &mock.Broker{}
	driver := &recorderDriver{}
	registry := &notify.Registry{}
	if err := registry.RegisterDriver(driver); err != nil {
		t.Fatalf("RegisterDriver: %v", err)
	}
	m, err := alertmanager.New(orm.New(mem.New()), alertmanager.Deps{
		IDs: &testIDGen{}, Registry: registry, Secrets: secrets, Subscriber: broker, TenantID: testTenant,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return &rig{t: t, m: m, broker: broker, driver: driver}
}

func (r *rig) channel(name string, enabled bool) alertmanager.AlertChannel {
	r.t.Helper()
	c, err := r.m.CreateChannel(alertmanager.AlertChannel{TenantId: testTenant, Name: name, Kind: testKind, Enabled: enabled})
	if err != nil {
		r.t.Fatalf("CreateChannel(%s): %v", name, err)
	}
	return c
}

func (r *rig) rule(code, channel string, enabled bool) alertmanager.AlertRule {
	r.t.Helper()
	rule, err := r.m.CreateRule(alertmanager.AlertRule{TenantId: testTenant, Code: code, ChannelName: channel, Enabled: enabled})
	if err != nil {
		r.t.Fatalf("CreateRule(%s, %s): %v", code, channel, err)
	}
	return rule
}

func (r *rig) person(scope, name, email string, active bool) alertmanager.AlertAssignment {
	r.t.Helper()
	p, err := r.m.CreateAssignment(alertmanager.AlertAssignment{TenantId: testTenant, Scope: scope, Name: name, Email: email, IsActive: active})
	if err != nil {
		r.t.Fatalf("CreateAssignment(%s): %v", name, err)
	}
	return p
}

// raise publishes an alert on the broker, the way a stock module does.
func (r *rig) raise(code, scope string, level msgtype.Type) {
	r.t.Helper()
	err := notify.Raise(r.broker, notify.Alert{Code: code, Scope: scope, Level: level, Subject: "Subject " + code, Body: "Body of " + code})
	if err != nil {
		r.t.Fatalf("Raise: %v", err)
	}
}

func (r *rig) start() {
	r.t.Helper()
	if err := r.m.Start(); err != nil {
		r.t.Fatalf("Start: %v", err)
	}
}

func (r *rig) deliveries(failedOnly bool) []alertmanager.AlertDelivery {
	r.t.Helper()
	d, err := r.m.ListDeliveries(alertmanager.ListDeliveriesArgs{TenantId: testTenant, FailedOnly: failedOnly})
	if err != nil {
		r.t.Fatalf("ListDeliveries: %v", err)
	}
	return d
}

func (r *rig) health() alertmanager.Health {
	r.t.Helper()
	h, err := r.m.Health(alertmanager.TenantArgs{TenantId: testTenant})
	if err != nil {
		r.t.Fatalf("Health: %v", err)
	}
	return h
}
