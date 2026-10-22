package ui

import "webtyp.com/svg"

// ID is the identity of the module's screen: the RBAC prefix on the server and the route of the navigation on the client.
const ID = "alert"

// Label is the text of the navigation entry.
const Label = "Avisos"

const (
	IconAlert       = svg.Icon("alert")
	IconAlerts      = svg.Icon("alert_inbox")
	IconChannels    = svg.Icon("alert_channels")
	IconSettings    = svg.Icon("alert_settings")
	IconRules       = svg.Icon("alert_rules")
	IconAssignments = svg.Icon("alert_assignments")
	IconDeliveries  = svg.Icon("alert_deliveries")
)
