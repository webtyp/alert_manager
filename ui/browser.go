package ui

import (
	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/layout/crudview"
	"webtyp.com/layout/platformd"
	"webtyp.com/model"
	"webtyp.com/router"
)

// Browser builds the screen of the module for the app's modules/browser.go: the group "Avisos" with its six children.
// Alertas and Envios are read-only; the other four are edited.
func Browser(caller router.Caller, ids model.IDGenerator, tenantID string) (platformd.UIModule, error) {
	alertsView, err := crudview.New(crudview.Config{ParentID: ID + ".alerts", Presenter: alertmanager.NewAlertView(caller), IDs: ids})
	if err != nil {
		return nil, err
	}
	channelsView, err := crudview.New(crudview.Config{
		ParentID:  ID + ".channels",
		Presenter: alertmanager.NewChannelView(caller),
		IDs:       ids,
		NewRecord: func() model.Model { return &alertmanager.AlertChannel{TenantId: tenantID, Enabled: true} },
	})
	if err != nil {
		return nil, err
	}
	settingsView, err := crudview.New(crudview.Config{
		ParentID:  ID + ".settings",
		Presenter: alertmanager.NewSettingView(caller),
		IDs:       ids,
		NewRecord: func() model.Model { return &alertmanager.AlertChannelSetting{TenantId: tenantID} },
	})
	if err != nil {
		return nil, err
	}
	rulesView, err := crudview.New(crudview.Config{
		ParentID:  ID + ".rules",
		Presenter: alertmanager.NewRuleView(caller),
		IDs:       ids,
		NewRecord: func() model.Model { return &alertmanager.AlertRule{TenantId: tenantID, Enabled: true} },
	})
	if err != nil {
		return nil, err
	}
	assignmentsView, err := crudview.New(crudview.Config{
		ParentID:  ID + ".assignments",
		Presenter: alertmanager.NewAssignmentView(caller),
		IDs:       ids,
		NewRecord: func() model.Model { return &alertmanager.AlertAssignment{TenantId: tenantID, IsActive: true} },
	})
	if err != nil {
		return nil, err
	}
	deliveriesView, err := crudview.New(crudview.Config{ParentID: ID + ".deliveries", Presenter: alertmanager.NewDeliveryView(caller), IDs: ids})
	if err != nil {
		return nil, err
	}

	return platformd.NewGroupUIModule(ID, Label, IconAlert, []platformd.UIModule{
		platformd.NewUIModule(ID+".alerts", "Alertas", IconAlerts, alertsView),
		platformd.NewUIModule(ID+".channels", "Canales", IconChannels, channelsView),
		platformd.NewUIModule(ID+".settings", "Ajustes de canal", IconSettings, settingsView),
		platformd.NewUIModule(ID+".rules", "Reglas", IconRules, rulesView),
		platformd.NewUIModule(ID+".assignments", "Responsables", IconAssignments, assignmentsView),
		platformd.NewUIModule(ID+".deliveries", "Envíos", IconDeliveries, deliveriesView),
	}), nil
}
