package ui

import (
	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/crud"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
)

const (
	descAlertsGroup lang.Text = "Alert system: inbox, notification channels, routing rules and deliveries."
	descAlerts      lang.Text = "Inbox of generated system alerts and notifications."
	descChannels    lang.Text = "Configured notification channels (e.g., email, SMS, push, webhook)."
	descSettings    lang.Text = "Specific configuration values and credentials for each channel."
	descRules       lang.Text = "Rules that trigger notifications based on system events."
	descAssignments lang.Text = "Recipients and staff members assigned to receive alerts."
	descDeliveries  lang.Text = "Audit log of dispatched notifications and delivery statuses."

	textResolve  lang.Text = "Resolve"
	textMarkSeen lang.Text = "Mark seen"
)

var (
	resolveAlertButton = view.ChosenButton{
		Operation: router.Operation{Module: alertmanager.ModelName, Entity: alertmanager.AlertRecordModel.Name, Action: model.Update},
		Label:     textResolve,
		Args: func(chosen model.Model) model.Encodable {
			rec := chosen.(*alertmanager.AlertRecord)
			return &crud.UpdateArgs{
				IDs:    []string{rec.Id},
				Fields: []string{alertmanager.AlertRecord_.ResolvedAt},
				Record: &alertmanager.AlertRecord{},
			}
		},
	}
	markSeenButton = view.ChosenButton{
		Operation: router.Operation{Module: alertmanager.ModelName, Entity: alertmanager.AlertDeliveryModel.Name, Action: model.Update},
		Label:     textMarkSeen,
		Args: func(chosen model.Model) model.Encodable {
			rec := chosen.(*alertmanager.AlertDelivery)
			return &crud.UpdateArgs{
				IDs:    []string{rec.Id},
				Fields: []string{alertmanager.AlertDelivery_.SeenAt},
				Record: &alertmanager.AlertDelivery{},
			}
		},
	}
)

// Screens declara las pantallas que este módulo ofrece al menú de la app.
//
//	Ejemplo: `app.RegisterScreens(ui.Screens(caller)...)`
func Screens(caller router.Caller) []view.Screen {
	return []view.Screen{{
		ID:    ID,
		Label: Label,
		Icon:  string(IconAlert),
		Help:  descAlertsGroup,
		Children: []view.Screen{
			{
				ID:         ID + ".alerts",
				Label:      "Alerts",
				Icon:       string(IconAlerts),
				Permission: model.ResourceOf(&alertmanager.AlertRecordModel),
				Presenter: alertmanager.NewAlertView(caller,
					view.WithDescription(descAlerts),
					view.PeopleDoNotCreate(),
					view.WithButtonForChosen(resolveAlertButton),
				),
			},
			{
				ID:         ID + ".channels",
				Label:      "Channels",
				Icon:       string(IconChannels),
				Permission: model.ResourceOf(&alertmanager.AlertChannelModel),
				Presenter:  alertmanager.NewChannelView(caller, view.WithDescription(descChannels)),
			},
			{
				ID:         ID + ".settings",
				Label:      "Channel settings",
				Icon:       string(IconSettings),
				Permission: model.ResourceOf(&alertmanager.AlertChannelSettingModel),
				Presenter:  alertmanager.NewSettingView(caller, view.WithDescription(descSettings)),
			},
			{
				ID:         ID + ".rules",
				Label:      "Rules",
				Icon:       string(IconRules),
				Permission: model.ResourceOf(&alertmanager.AlertRuleModel),
				Presenter:  alertmanager.NewRuleView(caller, view.WithDescription(descRules)),
			},
			{
				ID:         ID + ".assignments",
				Label:      "Assignments",
				Icon:       string(IconAssignments),
				Permission: model.ResourceOf(&alertmanager.AlertAssignmentModel),
				Presenter:  alertmanager.NewAssignmentView(caller, view.WithDescription(descAssignments)),
			},
			{
				ID:         ID + ".deliveries",
				Label:      "Deliveries",
				Icon:       string(IconDeliveries),
				Permission: model.ResourceOf(&alertmanager.AlertDeliveryModel),
				Presenter: alertmanager.NewDeliveryView(caller,
					view.WithDescription(descDeliveries),
					view.PeopleDoNotCreate(),
					view.WithButtonForChosen(markSeenButton),
				),
			},
		},
	}}
}
