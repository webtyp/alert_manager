package tests

import (
	"testing"

	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/model"
)

func TestChannel_NameIsUniquePerTenant(t *testing.T) {
	r := newRig(t, nil)
	r.channel("mail", true)

	_, err := r.m.CreateChannel(alertmanager.AlertChannel{TenantId: testTenant, Name: "mail", Kind: testKind})
	if err != alertmanager.ErrChannelNameExists {
		t.Errorf("same name, same tenant: got %v, want ErrChannelNameExists", err)
	}
	if _, err := r.m.CreateChannel(alertmanager.AlertChannel{TenantId: otherTenant, Name: "mail", Kind: testKind}); err != nil {
		t.Errorf("same name, other tenant must be allowed: %v", err)
	}
}

func TestChannel_UpdateKeepingItsOwnNameIsNotAConflict(t *testing.T) {
	r := newRig(t, nil)
	c := r.channel("mail", true)

	c.Enabled = false
	if _, err := r.m.UpdateChannel(c); err != nil {
		t.Errorf("updating a channel without renaming it: %v", err)
	}
	other := r.channel("sms", true)
	other.Name = "mail"
	if _, err := r.m.UpdateChannel(other); err != alertmanager.ErrChannelNameExists {
		t.Errorf("renaming onto an existing name: got %v, want ErrChannelNameExists", err)
	}
}

func TestChannel_InvalidNameIsAValidationError(t *testing.T) {
	r := newRig(t, nil)
	_, err := r.m.CreateChannel(alertmanager.AlertChannel{TenantId: testTenant, Name: "bad name!", Kind: testKind})
	if _, ok := err.(alertmanager.ValidationError); !ok {
		t.Errorf("got %T %v, want a ValidationError", err, err)
	}
}

func TestSetting_NeedsItsChannelAndAUniqueKey(t *testing.T) {
	r := newRig(t, nil)
	c := r.channel("mail", true)

	if _, err := r.m.CreateSetting(alertmanager.AlertChannelSetting{TenantId: testTenant, ChannelId: "missing", Key: "sender", Value: "a@b.cl"}); err != alertmanager.ErrChannelNotFound {
		t.Errorf("unknown channel: got %v, want ErrChannelNotFound", err)
	}
	if _, err := r.m.CreateSetting(alertmanager.AlertChannelSetting{TenantId: testTenant, ChannelId: c.Id, Key: "sender", Value: "a@b.cl"}); err != nil {
		t.Fatalf("first setting: %v", err)
	}
	if _, err := r.m.CreateSetting(alertmanager.AlertChannelSetting{TenantId: testTenant, ChannelId: c.Id, Key: "sender", Value: "x@y.cl"}); err != alertmanager.ErrSettingKeyExists {
		t.Errorf("same key twice: got %v, want ErrSettingKeyExists", err)
	}
}

func TestChannel_DeletingItDeletesItsSettings(t *testing.T) {
	r := newRig(t, nil)
	c := r.channel("mail", true)
	other := r.channel("sms", true)
	for _, ch := range []string{c.Id, other.Id} {
		if _, err := r.m.CreateSetting(alertmanager.AlertChannelSetting{TenantId: testTenant, ChannelId: ch, Key: "sender", Value: "a@b.cl"}); err != nil {
			t.Fatal(err)
		}
	}

	if err := r.m.DeleteChannels([]string{c.Id}); err != nil {
		t.Fatalf("DeleteChannels: %v", err)
	}
	left, err := r.m.ListSettings(alertmanager.ListSettingsArgs{TenantId: testTenant})
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 1 || left[0].ChannelId != other.Id {
		t.Errorf("only the settings of the surviving channel must remain, got %+v", left)
	}
}

func TestRule_OnePerCodeAndChannel(t *testing.T) {
	r := newRig(t, nil)
	r.rule(testCode, "mail", true)

	_, err := r.m.CreateRule(alertmanager.AlertRule{TenantId: testTenant, Code: testCode, ChannelName: "mail", Enabled: true})
	if err != alertmanager.ErrRuleExists {
		t.Errorf("duplicate rule: got %v, want ErrRuleExists", err)
	}
	if _, err := r.m.CreateRule(alertmanager.AlertRule{TenantId: testTenant, Code: testCode, ChannelName: "sms", Enabled: true}); err != nil {
		t.Errorf("same code on another channel: %v", err)
	}
}

func TestAssignment_NeedsAnAddress(t *testing.T) {
	r := newRig(t, nil)
	_, err := r.m.CreateAssignment(alertmanager.AlertAssignment{TenantId: testTenant, Scope: testScope, Name: "Ana", IsActive: true})
	if err != alertmanager.ErrNoAddress {
		t.Errorf("no email and no phone: got %v, want ErrNoAddress", err)
	}
	if _, err := r.m.CreateAssignment(alertmanager.AlertAssignment{TenantId: testTenant, Scope: testScope, Name: "Ana", Phone: "+56912345678", IsActive: true}); err != nil {
		t.Errorf("a phone alone is an address: %v", err)
	}
}

func TestPatch_ChangesOnlyTheNamedFields(t *testing.T) {
	r := newRig(t, nil)
	p := r.person(testScope, "Ana", "ana@example.com", true)

	err := r.m.PatchAssignments([]string{p.Id}, []string{"is_active"}, alertmanager.AlertAssignment{IsActive: false, Name: "Ignored"})
	if err != nil {
		t.Fatalf("PatchAssignments: %v", err)
	}
	got, err := r.m.ListAssignments(alertmanager.ListAssignmentsArgs{TenantId: testTenant})
	if err != nil || len(got) != 1 {
		t.Fatalf("ListAssignments: %v %v", got, err)
	}
	if got[0].IsActive || got[0].Name != "Ana" {
		t.Errorf("only is_active must change: %+v", got[0])
	}
	if err := r.m.PatchAssignments([]string{p.Id}, []string{"nope"}, alertmanager.AlertAssignment{}); err == nil {
		t.Error("an unknown field must be refused")
	}
}

func TestLists_AreScopedToTheTenant(t *testing.T) {
	r := newRig(t, nil)
	r.channel("mail", true)
	if _, err := r.m.CreateChannel(alertmanager.AlertChannel{TenantId: otherTenant, Name: "theirs", Kind: testKind}); err != nil {
		t.Fatal(err)
	}
	mine, err := r.m.ListChannels(alertmanager.ListChannelsArgs{TenantId: testTenant})
	if err != nil || len(mine) != 1 || mine[0].Name != "mail" {
		t.Errorf("a tenant sees only its channels, got %+v %v", mine, err)
	}
}

func TestRowsDeclaredOnFields(t *testing.T) {
	c := alertmanager.AlertChannel{Id: "1", Name: "Email", Kind: "smtp"}
	if row := model.RowOf(&c); row.Title != "Email" || row.Detail != "smtp" {
		t.Errorf("channel row: %v", row)
	}
	s := alertmanager.AlertChannelSetting{Id: "2", Key: "host", Value: "localhost"}
	if row := model.RowOf(&s); row.Title != "host" || row.Detail != "localhost" {
		t.Errorf("setting row: %v", row)
	}
	rl := alertmanager.AlertRule{Id: "3", Code: "err", ChannelName: "Email"}
	if row := model.RowOf(&rl); row.Title != "err" || row.Detail != "Email" {
		t.Errorf("rule row: %v", row)
	}
	a := alertmanager.AlertAssignment{Id: "4", Name: "John", Scope: "sys"}
	if row := model.RowOf(&a); row.Title != "John" || row.Detail != "sys" {
		t.Errorf("assignment row: %v", row)
	}
	rec := alertmanager.AlertRecord{Id: "5", Subject: "Oops", Scope: "sys", SourceModule: "auth"}
	if row := model.RowOf(&rec); row.Title != "Oops" || row.Detail != "sys · auth" {
		t.Errorf("record row: %v", row)
	}
	d := alertmanager.AlertDelivery{Id: "6", RecipientName: "John", Channel: "Email"}
	if row := model.RowOf(&d); row.Title != "John" || row.Detail != "Email" {
		t.Errorf("delivery row: %v", row)
	}
}
