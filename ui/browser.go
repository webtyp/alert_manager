package ui

import (
	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/lang"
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
)

// Screens declara las pantallas que este módulo ofrece al menú de la app.
//
//	func main() {
//	    app.RegisterScreens(ui.Screens(caller)...)
//	}
func Screens(caller router.Caller) []view.Screen {
	return []view.Screen{{
		ID:    ID,
		Label: Label,
		Icon:  string(IconAlert),
		Help:  descAlertsGroup,
		Children: []view.Screen{
			{
				ID:         ID + ".alerts",
				Label:      "Alertas",
				Icon:       string(IconAlerts),
				Permission: "alert_record",
				Presenter:  alertmanager.NewAlertView(caller, view.WithDescription(descAlerts)),
			},
			{
				ID:         ID + ".channels",
				Label:      "Canales",
				Icon:       string(IconChannels),
				Permission: "alert_channel",
				Presenter:  alertmanager.NewChannelView(caller, view.WithDescription(descChannels)),
			},
			{
				ID:         ID + ".settings",
				Label:      "Ajustes de canal",
				Icon:       string(IconSettings),
				Permission: "alert_channel_setting",
				Presenter:  alertmanager.NewSettingView(caller, view.WithDescription(descSettings)),
			},
			{
				ID:         ID + ".rules",
				Label:      "Reglas",
				Icon:       string(IconRules),
				Permission: "alert_rule",
				Presenter:  alertmanager.NewRuleView(caller, view.WithDescription(descRules)),
			},
			{
				ID:         ID + ".assignments",
				Label:      "Responsables",
				Icon:       string(IconAssignments),
				Permission: "alert_assignment",
				Presenter:  alertmanager.NewAssignmentView(caller, view.WithDescription(descAssignments)),
			},
			{
				ID:         ID + ".deliveries",
				Label:      "Envíos",
				Icon:       string(IconDeliveries),
				Permission: "alert_delivery",
				Presenter:  alertmanager.NewDeliveryView(caller, view.WithDescription(descDeliveries)),
			},
		},
	}}
}
