package tests

import (
	"testing"

	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/model"
	"webtyp.com/fmt"
	"webtyp.com/msgtype"
	"webtyp.com/notify"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
)

// wired is a rig with one enabled channel "mail", a rule that sends testCode through it and Ana assigned to testScope.
func wired(t *testing.T) *rig {
	t.Helper()
	r := newRig(t, nil)
	r.channel("mail", true)
	r.rule(testCode, "mail", true)
	r.person(testScope, "Ana", "ana@example.com", true)
	return r
}

func TestPipeline_AnAlertReachesThePersonAssignedToItsScope(t *testing.T) {
	r := wired(t)
	r.start()

	r.raise(testCode, testScope, msgtype.Warning)

	sent := r.driver.last("mail").Sent
	if len(sent) != 1 {
		t.Fatalf("the channel must send exactly one message, sent %d", len(sent))
	}
	if sent[0].To.Email != "ana@example.com" || sent[0].To.Name != "Ana" || sent[0].Alert.Code != testCode {
		t.Errorf("wrong message: %+v", sent[0])
	}
	d := r.deliveries(false)
	if len(d) != 1 || !d[0].Ok || d[0].Channel != "mail" || d[0].RecipientName != "Ana" {
		t.Errorf("one successful delivery recorded, got %+v", d)
	}
	if h := r.health(); h.OpenAlerts != 1 || h.FailedDeliveries != 0 || h.ConfigError != "" {
		t.Errorf("health: %+v", h)
	}
}

func TestPipeline_OnlyActivePeopleOfTheScopeAreNotified(t *testing.T) {
	r := wired(t)
	r.person(testScope, "Beto", "beto@example.com", false)   // inactive
	r.person("supplies", "Carla", "carla@example.com", true) // another scope
	r.start()

	r.raise(testCode, testScope, msgtype.Info)

	sent := r.driver.last("mail").Sent
	if len(sent) != 1 || sent[0].To.Name != "Ana" {
		t.Errorf("only Ana must be notified, got %+v", sent)
	}
}

func TestPipeline_AnAlertWithoutRuleStaysInTheInboxOnly(t *testing.T) {
	r := wired(t)
	r.start()

	r.raise("other.code", testScope, msgtype.Info)

	if sent := r.driver.last("mail").Sent; len(sent) != 0 {
		t.Errorf("no rule, nothing to send, got %+v", sent)
	}
	if d := r.deliveries(false); len(d) != 0 {
		t.Errorf("no rule, no delivery attempt, got %+v", d)
	}
	alerts, err := r.m.ListAlerts(alertmanager.ListAlertsArgs{TenantId: testTenant})
	if err != nil || len(alerts) != 1 || alerts[0].Code != "other.code" {
		t.Errorf("the alert must be in the inbox: %+v %v", alerts, err)
	}
}

func TestPipeline_ARuleWithNobodyAssignedLeavesAVisibleFailure(t *testing.T) {
	r := newRig(t, nil)
	r.channel("mail", true)
	r.rule(testCode, "mail", true)
	r.start()

	r.raise(testCode, testScope, msgtype.Error)

	failed := r.deliveries(true)
	if len(failed) != 1 || failed[0].Failure != string(alertmanager.ErrNoAssignee) {
		t.Fatalf("one failed delivery with ErrNoAssignee expected, got %+v", failed)
	}
	if h := r.health(); h.FailedDeliveries != 1 {
		t.Errorf("health must count it: %+v", h)
	}
}

func TestPipeline_AFailingChannelIsRecordedAndDoesNotStopTheOthers(t *testing.T) {
	r := newRig(t, nil)
	r.channel("a-mail", true)
	r.channel("b-sms", true)
	r.rule(testCode, "a-mail", true)
	r.rule(testCode, "b-sms", true)
	r.person(testScope, "Ana", "ana@example.com", true)
	r.driver.failing, r.driver.fail = "a-mail", notify.ErrNoAddress
	r.start()

	r.raise(testCode, testScope, msgtype.Warning)

	if d := r.deliveries(false); len(d) != 2 {
		t.Fatalf("one delivery per channel expected, got %+v", d)
	}
	failed := r.deliveries(true)
	if len(failed) != 1 || failed[0].Channel != "a-mail" || failed[0].Failure != string(notify.ErrNoAddress) {
		t.Errorf("only a-mail failed, with its cause recorded: %+v", failed)
	}
	if sent := r.driver.last("b-sms").Sent; len(sent) != 1 {
		t.Errorf("the working channel must still deliver, sent %d", len(sent))
	}
}

func TestPipeline_ARuleNamingAMissingChannelIsShownByStartAndHealth(t *testing.T) {
	r := newRig(t, nil)
	r.rule(testCode, "ghost", true)
	r.person(testScope, "Ana", "ana@example.com", true)

	err := r.m.Start()
	if err == nil || !fmt.Contains(err.Error(), "ghost") {
		t.Fatalf("Start must name the missing channel, got %v", err)
	}
	if h := r.health(); !fmt.Contains(h.ConfigError, "ghost") {
		t.Errorf("Health must keep showing it: %q", h.ConfigError)
	}
	r.raise(testCode, testScope, msgtype.Error) // the pipeline still works: the alert is stored
	if alerts, _ := r.m.ListAlerts(alertmanager.ListAlertsArgs{TenantId: testTenant}); len(alerts) != 1 {
		t.Errorf("the alert must be stored even when its channel is missing, got %d", len(alerts))
	}
	failed := r.deliveries(true)
	if len(failed) != 1 || failed[0].Failure != string(notify.ErrChannelMissing) {
		t.Errorf("the delivery must fail with ErrChannelMissing, got %+v", failed)
	}
}

func TestReload_PicksUpAChannelEnabledLater(t *testing.T) {
	r := newRig(t, nil)
	c := r.channel("mail", false)
	r.rule(testCode, "mail", true)
	r.person(testScope, "Ana", "ana@example.com", true)
	if err := r.m.Start(); err == nil {
		t.Fatal("a disabled channel is not built: Start must report the rule's missing channel")
	}

	c.Enabled = true
	if _, err := r.m.UpdateChannel(c); err != nil {
		t.Fatal(err)
	}
	if err := r.m.Reload(testTenant); err != nil {
		t.Fatalf("Reload after enabling: %v", err)
	}
	if h := r.health(); h.ConfigError != "" {
		t.Errorf("the problem must be gone: %q", h.ConfigError)
	}
	r.raise(testCode, testScope, msgtype.Info)
	if sent := r.driver.last("mail").Sent; len(sent) != 1 {
		t.Errorf("the reloaded channel must deliver, sent %d", len(sent))
	}
}

func TestReload_ResolvesSecretsByNameAndRefusesAMissingOne(t *testing.T) {
	r := newRig(t, secretStore{{Key: "mail-token", Value: "s3cr3t"}})
	c := r.channel("mail", true)
	if _, err := r.m.CreateSetting(alertmanager.AlertChannelSetting{TenantId: testTenant, ChannelId: c.Id, Key: "token", Value: "mail-token", IsSecret: true}); err != nil {
		t.Fatal(err)
	}
	if err := r.m.Reload(testTenant); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	if len(r.driver.secrets) != 1 || r.driver.secrets[0].Key != "token" || r.driver.secrets[0].Value != "s3cr3t" {
		t.Errorf("the driver must receive the value the store holds for the NAME in the setting, got %+v", r.driver.secrets)
	}

	if _, err := r.m.CreateSetting(alertmanager.AlertChannelSetting{TenantId: testTenant, ChannelId: c.Id, Key: "other", Value: "absent-secret", IsSecret: true}); err != nil {
		t.Fatal(err)
	}
	if err := r.m.Reload(testTenant); err == nil || !fmt.Contains(err.Error(), "mail") {
		t.Errorf("a secret missing from the store must be reported with the channel name, got %v", err)
	}
}

func TestReload_WithoutASecretStoreEveryChannelWithASecretFails(t *testing.T) {
	r := newRig(t, nil)
	c := r.channel("mail", true)
	if _, err := r.m.CreateSetting(alertmanager.AlertChannelSetting{TenantId: testTenant, ChannelId: c.Id, Key: "token", Value: "mail-token", IsSecret: true}); err != nil {
		t.Fatal(err)
	}
	if err := r.m.Reload(testTenant); err == nil {
		t.Error("no secret store was given: the channel cannot be built and the error must be shown")
	}
}

func TestStart_RefusesWhatItCannotServe(t *testing.T) {
	r := wired(t)
	if err := r.m.Reload("another-tenant"); model.KindOf(err) != model.ErrorInvalid {
		t.Errorf("Reload for a tenant the instance does not serve: got %v, want ErrOtherTenant", err)
	}
	r.start()
	if err := r.m.Start(); model.KindOf(err) != model.ErrorInvalid {
		t.Errorf("second Start: got %v, want ErrStarted", err)
	}
}

func TestStop_EndsTheHandlingOfAlerts(t *testing.T) {
	r := wired(t)
	r.start()
	r.m.Stop()

	r.raise(testCode, testScope, msgtype.Info)

	if alerts, _ := r.m.ListAlerts(alertmanager.ListAlertsArgs{TenantId: testTenant}); len(alerts) != 0 {
		t.Errorf("a stopped module must not store alerts, got %d", len(alerts))
	}
	if err := r.m.Start(); err != nil {
		t.Errorf("a stopped module can start again: %v", err)
	}
}

func TestPipeline_OnlyTheTenantOfTheInstanceIsServed(t *testing.T) {
	r := wired(t)
	if _, err := r.m.CreateAssignment(alertmanager.AlertAssignment{TenantId: otherTenant, Scope: testScope, Name: "Intruder", Email: "x@example.com", IsActive: true}); err != nil {
		t.Fatal(err)
	}
	r.start()

	r.raise(testCode, testScope, msgtype.Info)

	sent := r.driver.last("mail").Sent
	if len(sent) != 1 || sent[0].To.Name != "Ana" {
		t.Errorf("a person of another tenant must never be notified, got %+v", sent)
	}
}

func TestHandle_WorksWithoutEvents(t *testing.T) {
	driver := &recorderDriver{}
	registry := &notify.Registry{}
	if err := registry.RegisterDriver(driver); err != nil {
		t.Fatal(err)
	}
	m, err := alertmanager.New(orm.New(mem.New()), alertmanager.Deps{IDs: &testIDGen{}, Registry: registry, TenantID: testTenant})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Start(); model.KindOf(err) != model.ErrorInvalid {
		t.Errorf("Start without a Subscriber: got %v, want ErrNeedSubscriber", err)
	}
	if _, err := m.CreateChannel(alertmanager.AlertChannel{TenantId: testTenant, Name: "mail", Kind: testKind, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.CreateRule(alertmanager.AlertRule{TenantId: testTenant, Code: testCode, ChannelName: "mail", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.CreateAssignment(alertmanager.AlertAssignment{TenantId: testTenant, Scope: testScope, Name: "Ana", Email: "ana@example.com", IsActive: true}); err != nil {
		t.Fatal(err)
	}
	if err := m.Reload(testTenant); err != nil {
		t.Fatal(err)
	}

	m.Handle(notify.Alert{Code: testCode, Scope: testScope, Level: msgtype.Info, Subject: "S", Body: "B"})

	if sent := driver.last("mail").Sent; len(sent) != 1 {
		t.Errorf("Handle must deliver without any event bus, sent %d", len(sent))
	}
}

func TestNew_RefusesWhatItCannotWorkWithout(t *testing.T) {
	if _, err := alertmanager.New(orm.New(mem.New()), alertmanager.Deps{Registry: &notify.Registry{}}); model.KindOf(err) != model.ErrorInvalid {
		t.Errorf("no IDs: got %v, want ErrNeedIDs", err)
	}
	if _, err := alertmanager.New(orm.New(mem.New()), alertmanager.Deps{IDs: &testIDGen{}}); model.KindOf(err) != model.ErrorInvalid {
		t.Errorf("no Registry: got %v, want ErrNeedRegistry", err)
	}
}
