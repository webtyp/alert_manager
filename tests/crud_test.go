package tests

import (
	"testing"

	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/model"
	"webtyp.com/router/loopback"
	"webtyp.com/view"
)

func TestChannel_NameIsUniquePerTenant(t *testing.T) {
	r := newRig(t, nil)
	r.channel("mail", true)

	_, err := r.m.CreateChannel(alertmanager.AlertChannel{TenantId: testTenant, Name: "mail", Kind: testKind})
	if model.KindOf(err) != model.ErrorConflict {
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
	if _, err := r.m.UpdateChannel(other); model.KindOf(err) != model.ErrorConflict {
		t.Errorf("renaming onto an existing name: got %v, want ErrChannelNameExists", err)
	}
}

func TestChannel_InvalidNameIsAValidationError(t *testing.T) {
	r := newRig(t, nil)
	_, err := r.m.CreateChannel(alertmanager.AlertChannel{TenantId: testTenant, Name: "bad name!", Kind: testKind})
	if model.KindOf(err) != model.ErrorInvalid {
		t.Errorf("got %v (%v), want model.ErrorInvalid", err, model.KindOf(err))
	}
}

func TestSetting_NeedsItsChannelAndAUniqueKey(t *testing.T) {
	r := newRig(t, nil)
	c := r.channel("mail", true)

	if _, err := r.m.CreateSetting(alertmanager.AlertChannelSetting{TenantId: testTenant, ChannelId: "missing", Key: "sender", Value: "a@b.cl"}); model.KindOf(err) != model.ErrorNotFound {
		t.Errorf("unknown channel: got %v, want ErrChannelNotFound", err)
	}
	if _, err := r.m.CreateSetting(alertmanager.AlertChannelSetting{TenantId: testTenant, ChannelId: c.Id, Key: "sender", Value: "a@b.cl"}); err != nil {
		t.Fatalf("first setting: %v", err)
	}
	if _, err := r.m.CreateSetting(alertmanager.AlertChannelSetting{TenantId: testTenant, ChannelId: c.Id, Key: "sender", Value: "x@y.cl"}); model.KindOf(err) != model.ErrorConflict {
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
	if model.KindOf(err) != model.ErrorConflict {
		t.Errorf("duplicate rule: got %v, want ErrRuleExists", err)
	}
	if _, err := r.m.CreateRule(alertmanager.AlertRule{TenantId: testTenant, Code: testCode, ChannelName: "sms", Enabled: true}); err != nil {
		t.Errorf("same code on another channel: %v", err)
	}
}

func TestAssignment_NeedsAnAddress(t *testing.T) {
	r := newRig(t, nil)
	_, err := r.m.CreateAssignment(alertmanager.AlertAssignment{TenantId: testTenant, Scope: testScope, Name: "Ana", IsActive: true})
	if model.KindOf(err) != model.ErrorInvalid {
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

func TestItemsDeclaredOnFields(t *testing.T) {
	c := alertmanager.AlertChannel{Id: "1", Name: "Email", Kind: "smtp"}
	if row := c.Item(); row.Label != "Email" || row.Description != "smtp" {
		t.Errorf("channel row: %v", row)
	}
	s := alertmanager.AlertChannelSetting{Id: "2", Key: "host", Value: "localhost"}
	if row := s.Item(); row.Label != "host" || row.Description != "localhost" {
		t.Errorf("setting row: %v", row)
	}
	rl := alertmanager.AlertRule{Id: "3", Code: "err", ChannelName: "Email"}
	if row := rl.Item(); row.Label != "err" || row.Description != "Email" {
		t.Errorf("rule row: %v", row)
	}
	a := alertmanager.AlertAssignment{Id: "4", Name: "John", Scope: "sys"}
	if row := a.Item(); row.Label != "John" || row.Description != "sys" {
		t.Errorf("assignment row: %v", row)
	}
	rec := alertmanager.AlertRecord{Id: "5", Subject: "Oops", Scope: "sys", SourceModule: "auth"}
	if row := rec.Item(); row.Label != "Oops" || row.Description != "sys · auth" {
		t.Errorf("record row: %v", row)
	}
	d := alertmanager.AlertDelivery{Id: "6", RecipientName: "John", Channel: "Email"}
	if row := d.Item(); row.Label != "John" || row.Description != "Email" {
		t.Errorf("delivery row: %v", row)
	}
}

func TestChannels_ListAcceptsListArgs(t *testing.T) {
	r := newRig(t, nil)
	r.channel("A_mail", true)
	r.channel("B_sms", true)
	r.channel("C_push", true)

	ops := alertmanager.ModelName + "." + alertmanager.OpListChannels
	caller := view.NewRecords().Caller(loopback.WithTenant(testTenant, r.m))

	// test limit
	var req view.ListArgs
	req.Limit = 2
	var list alertmanager.AlertChannelList

	var err error
	caller.Call(ops, &req, &list, func(e error) { err = e })
	if err != nil || len(list) != 2 {
		t.Fatalf("expected 2 channels, got %d. err: %v", len(list), err)
	}

	// test search
	req = view.ListArgs{Search: "sms", Limit: 10}
	list = nil
	caller.Call(ops, &req, &list, func(e error) { err = e })
	if err != nil || len(list) != 1 || list[0].Name != "B_sms" {
		t.Fatalf("search failed, got %+v", list)
	}

	// test after
	req = view.ListArgs{After: list[0].Id, Limit: 10}
	var afterList alertmanager.AlertChannelList
	caller.Call(ops, &req, &afterList, func(e error) { err = e })
	if err != nil {
		t.Fatalf("after failed, err: %v", err)
	}
	if len(afterList) == 0 {
		// depending on ids, we might get 0 or more, but we shouldn't get the same id
	} else if afterList[0].Id == list[0].Id {
		t.Fatalf("after failed, first element should be excluded")
	}
}
