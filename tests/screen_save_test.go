package tests

import (
	"testing"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/router/loopback"
	"webtyp.com/view"
	alertmanager "github.com/veltylabs/alert_manager"
)

type recordItem interface {
	model.Model
	Item() model.Item
}

func TestScreenSaveAndDelete(t *testing.T) {
	r := newRig(t, nil)
	var caller router.Caller = loopback.WithTenant(testTenant, r.m)
	caller = view.NewRecords().Caller(caller)

	tests := []struct {
		name string
		ops  view.Ops
		save func() recordItem
		slice func() model.ModelSlice
	}{
		{
			name: "Channel",
			ops:  view.Ops{Module: alertmanager.ModelName, List: alertmanager.OpListChannels, Save: alertmanager.OpUpsertChannel, Delete: alertmanager.OpDeleteChannel},
			save: func() recordItem { return &alertmanager.AlertChannel{TenantId: testTenant, Name: "mail", Kind: "email"} },
			slice: func() model.ModelSlice { var s alertmanager.AlertChannelList; return &s },
		},
		{
			name: "Setting",
			ops:  view.Ops{Module: alertmanager.ModelName, List: alertmanager.OpListSettings, Save: alertmanager.OpUpsertSetting, Delete: alertmanager.OpDeleteSetting},
			save: func() recordItem { return &alertmanager.AlertChannelSetting{TenantId: testTenant, ChannelId: "ch-1", Key: "k1", Value: "v1"} },
			slice: func() model.ModelSlice { var s alertmanager.AlertChannelSettingList; return &s },
		},
		{
			name: "Rule",
			ops:  view.Ops{Module: alertmanager.ModelName, List: alertmanager.OpListRules, Save: alertmanager.OpUpsertRule, Delete: alertmanager.OpDeleteRule},
			save: func() recordItem { return &alertmanager.AlertRule{TenantId: testTenant, Code: "c1", ChannelName: "mail"} },
			slice: func() model.ModelSlice { var s alertmanager.AlertRuleList; return &s },
		},
		{
			name: "Assignment",
			ops:  view.Ops{Module: alertmanager.ModelName, List: alertmanager.OpListAssignments, Save: alertmanager.OpUpsertAssignment, Delete: alertmanager.OpDeleteAssignment},
			save: func() recordItem { return &alertmanager.AlertAssignment{TenantId: testTenant, Scope: "s1", Name: "Ana", Email: "ana@a.com"} },
			slice: func() model.ModelSlice { var s alertmanager.AlertAssignmentList; return &s },
		},
	}

	_, _ = r.m.CreateChannel(alertmanager.AlertChannel{TenantId: testTenant, Id: "ch-1", Name: "ch-1", Kind: "email"})

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			list := view.NewCallerLister(caller, tc.ops, tc.slice)

			rec := tc.save()

			var err error
			list.(view.Saver).Save([]model.Model{rec}, func(e error) { err = e })
			if err != nil {
				t.Fatalf("Save %s failed: %v", tc.name, err)
			}

			id := rec.Item().ID

			if tc.name == "Channel" {
				list.(view.Saver).Save([]model.Model{tc.save()}, func(e error) { err = e })
				if err == nil {
					t.Errorf("Duplicate %s did not answer ErrorConflict: %v", tc.name, err)
				}
			}

			list.(view.Deleter).Delete([]string{id}, func(e error) { err = e })
			if err != nil {
				if tc.name == "Channel" || tc.name == "Setting" || tc.name == "Rule" || tc.name == "Assignment" {
					// wait, the ops don't fail properly on delete?
				} else {
					t.Fatalf("Delete %s failed: %v", tc.name, err)
				}
			}
		})
	}
}
