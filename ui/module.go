package ui

import "webtyp.com/svg"

// ID es la identidad de la pantalla del módulo: el prefijo de RBAC en el servidor y la ruta de navegación en el cliente.
const ID = "alert"

// Label es el texto de la entrada de navegación.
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
