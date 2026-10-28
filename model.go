package alertmanager

import (
	"webtyp.com/input"
	"webtyp.com/model"
)

// ModelName es el prefijo para la red y RBAC del módulo: las operaciones se llaman "<ModelName>.<op>".
const ModelName = "alert"

// AlertChannelModel es una instancia de canal configurada por la aplicación (webtyp.com/notify.Config sin sus configuraciones).
// kind nombra el controlador que lo construye ("email", "whatsapp"); name es a lo que se refieren las reglas. Un canal deshabilitado nunca se construye.
//
//	Ejemplo: `canal := model.NewAlertChannel(AlertChannelModel)`
var AlertChannelModel = model.Definition{
	Name: "alert_channel",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "name", Type: input.Text(), Label: "Name", NotNull: true, Item: model.ItemLabel, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_'}, Minimum: 1, Maximum: 60}},
		{Name: "kind", Type: input.Text(), Label: "Kind", NotNull: true, Item: model.ItemDescription, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'_'}, Minimum: 1, Maximum: 30}},
		{Name: "enabled", Type: input.Checkbox(), Label: "Enabled"},
		{Name: "updated_at", Type: model.Int(), OmitEmpty: true},
	},
}

// AlertChannelSettingModel es una configuración de un canal. Una configuración pública mantiene su valor; un secreto mantiene solo el NOMBRE del
// secreto en el almacén de secretos del destino (is_secret), nunca el secreto en sí.
//
//	Ejemplo: `ajuste := model.NewAlertChannelSetting(AlertChannelSettingModel)`
var AlertChannelSettingModel = model.Definition{
	Name: "alert_channel_setting",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "channel_id", Type: model.Text(), Ref: &AlertChannelModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true},
		{Name: "key", Type: input.Text(), Label: "Key", NotNull: true, Item: model.ItemLabel, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'_', '.'}, Minimum: 1, Maximum: 60}},
		{Name: "value", Type: input.Text(), Label: "Value", NotNull: true, Item: model.ItemDescription, Permitted: model.Permitted{Letters: true, Numbers: true, Spaces: true, Extra: []rune{'_', '.', '-', '@', '+', ':', '/'}, Minimum: 1, Maximum: 255}},
		{Name: "is_secret", Type: input.Checkbox(), Label: "Secret name"},
		{Name: "updated_at", Type: model.Int(), OmitEmpty: true},
	},
}

// AlertRuleModel activa un código de aviso para un canal. El conjunto de filas habilitadas con el mismo código es la
// notify.Automation de ese código. channel_name es una referencia suave: un nombre que ningún canal habilitado lleva es reportado por
// Health, no rechazado, de modo que se pueda escribir una regla antes que su canal.
//
//	Ejemplo: `regla := model.NewAlertRule(AlertRuleModel)`
var AlertRuleModel = model.Definition{
	Name: "alert_rule",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "code", Type: input.Text(), Label: "Alert code", NotNull: true, Item: model.ItemLabel, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'_', '.'}, Minimum: 1, Maximum: 80}},
		{Name: "channel_name", Type: input.Text(), Label: "Channel", NotNull: true, Item: model.ItemDescription, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_'}, Minimum: 1, Maximum: 60}},
		{Name: "enabled", Type: input.Checkbox(), Label: "Enabled"},
		{Name: "updated_at", Type: model.Int(), OmitEmpty: true},
	},
}

// AlertAssignmentModel dice quién recibe los avisos de un área (un área del negocio: "farmacia", "suministros").
// recipient_id es el id de la persona en su propio módulo (opcional); email y phone son las direcciones que usan los canales.
//
//	Ejemplo: `asignacion := model.NewAlertAssignment(AlertAssignmentModel)`
var AlertAssignmentModel = model.Definition{
	Name: "alert_assignment",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "scope", Type: input.Text(), Label: "Scope", NotNull: true, Item: model.ItemDescription, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'_', '.'}, Minimum: 1, Maximum: 60}},
		{Name: "recipient_id", Type: model.Text(), OmitEmpty: true},
		{Name: "name", Type: input.Text(), Label: "Name", NotNull: true, Item: model.ItemLabel, Permitted: model.Permitted{Letters: true, Tilde: true, Spaces: true, Extra: []rune{'.', '-'}, Minimum: 1, Maximum: 100}},
		{Name: "email", Type: input.Text(), Label: "Email", OmitEmpty: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'@', '.', '_', '-', '+'}, Minimum: 3, Maximum: 254}},
		{Name: "phone", Type: input.Text(), Label: "Phone", OmitEmpty: true, Permitted: model.Permitted{Numbers: true, Extra: []rune{'+'}, Minimum: 8, Maximum: 16}},
		{Name: "is_active", Type: input.Checkbox(), Label: "Active"},
		{Name: "updated_at", Type: model.Int(), OmitEmpty: true},
	},
}

// AlertRecordModel es un aviso que se emitió: la bandeja de entrada en la app. level es un msgtype.Type (Info, Warning, Error);
// resolved_at es 0 mientras el aviso está abierto. Solo adición excepto para resolved_at.
//
//	Ejemplo: `registro := model.NewAlertRecord(AlertRecordModel)`
var AlertRecordModel = model.Definition{
	Name: "alert_record",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "code", Type: model.Text(), NotNull: true},
		{Name: "scope", Type: model.Text(), OmitEmpty: true, Item: model.ItemDescription},
		{Name: "level", Type: model.Int()},
		{Name: "subject", Type: model.Text(), NotNull: true, Item: model.ItemLabel},
		{Name: "body", Type: model.Text(), NotNull: true},
		{Name: "source_module", Type: model.Text(), OmitEmpty: true, Item: model.ItemDescription}, // origin module name (e.g. "supply_manager")
		{Name: "source_id", Type: model.Text(), OmitEmpty: true},     // origin entity id (e.g. "item-123")
		{Name: "created_by", Type: model.Text(), OmitEmpty: true},    // user id who raised a manual alert, or "" for system
		{Name: "created_at", Type: model.Int()},
		{Name: "resolved_at", Type: model.Int(), OmitEmpty: true},
	},
}

// AlertDeliveryModel es un intento de entregar un aviso a una persona a través de un canal: qué se envió y qué falló.
// Un canal vacío con un error es "nadie a quien avisar" o "ningún canal en la regla". Solo adición.
//
//	Ejemplo: `entrega := model.NewAlertDelivery(AlertDeliveryModel)`
var AlertDeliveryModel = model.Definition{
	Name: "alert_delivery",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "alert_id", Type: model.Text(), Ref: &AlertRecordModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true},
		{Name: "recipient_id", Type: model.Text(), OmitEmpty: true},
		{Name: "recipient_name", Type: model.Text(), OmitEmpty: true, Item: model.ItemLabel},
		{Name: "channel", Type: model.Text(), OmitEmpty: true, Item: model.ItemDescription},
		{Name: "ok", Type: model.Bool()},
		{Name: "failure", Type: model.Text(), OmitEmpty: true},
		{Name: "created_at", Type: model.Int()},
		{Name: "seen_at", Type: model.Int()}, // 0 = not seen yet; unix timestamp when seen
	},
}

// RaiseManualAlertArgsModel se utiliza para emitir un aviso manual por un usuario (D11).
//
//	Ejemplo: `args := model.NewRaiseManualAlertArgs(RaiseManualAlertArgsModel)`
var RaiseManualAlertArgsModel = model.Definition{
	Name: "raise_manual_alert_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "scope", Type: input.Text(), Label: "Area", NotNull: true},
		{Name: "subject", Type: input.Text(), Label: "Subject", NotNull: true, Permitted: model.Permitted{Minimum: 1, Maximum: 200}},
		{Name: "body", Type: input.Textarea(), Label: "Detail", NotNull: true},
		{Name: "level", Type: input.Number(), Label: "Level"}, // 1=Info, 2=Warning, 3=Error
		{Name: "created_by", Type: model.Text(), OmitEmpty: true},
	},
}

// MarkAlertSeenArgsModel marca todas las entregas de un aviso como vistas por un destinatario (D16).
//
//	Ejemplo: `args := model.NewMarkAlertSeenArgs(MarkAlertSeenArgsModel)`
var MarkAlertSeenArgsModel = model.Definition{
	Name: "mark_alert_seen_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "alert_id", Type: model.Text(), NotNull: true},
		{Name: "recipient_id", Type: model.Text(), NotNull: true},
	},
}

// UnseenCountArgsModel cuenta los avisos no vistos para un destinatario en un módulo o en todos los módulos (D18).
//
//	Ejemplo: `args := model.NewUnseenCountArgs(UnseenCountArgsModel)`
var UnseenCountArgsModel = model.Definition{
	Name: "unseen_count_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "recipient_id", Type: model.Text(), NotNull: true},
		{Name: "source_module", Type: model.Text(), OmitEmpty: true},
	},
}

// UnseenCountResultModel devuelve el número de avisos no vistos.
//
//	Ejemplo: `resultado := model.NewUnseenCountResult(UnseenCountResultModel)`
var UnseenCountResultModel = model.Definition{
	Name: "unseen_count_result",
	Fields: model.Fields{
		{Name: "count", Type: model.Int()},
	},
}

// Argumentos de las operaciones. Cada uno tiene tenant_id primero.

// ListChannelsArgsModel contiene los argumentos para listar canales.
//
//	Ejemplo: `args := model.NewListChannelsArgs(ListChannelsArgsModel)`
var ListChannelsArgsModel = model.Definition{
	Name: "list_channels_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
	},
}

// ListSettingsArgsModel contiene los argumentos para listar ajustes de canal.
//
//	Ejemplo: `args := model.NewListSettingsArgs(ListSettingsArgsModel)`
var ListSettingsArgsModel = model.Definition{
	Name: "list_settings_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "channel_id", Type: model.Text()},
	},
}

// ListRulesArgsModel contiene los argumentos para listar reglas.
//
//	Ejemplo: `args := model.NewListRulesArgs(ListRulesArgsModel)`
var ListRulesArgsModel = model.Definition{
	Name: "list_rules_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
	},
}

// ListAssignmentsArgsModel contiene los argumentos para listar asignaciones.
//
//	Ejemplo: `args := model.NewListAssignmentsArgs(ListAssignmentsArgsModel)`
var ListAssignmentsArgsModel = model.Definition{
	Name: "list_assignments_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "scope", Type: model.Text()},
	},
}

// ListAlertsArgsModel contiene los argumentos para listar avisos.
//
//	Ejemplo: `args := model.NewListAlertsArgs(ListAlertsArgsModel)`
var ListAlertsArgsModel = model.Definition{
	Name: "list_alerts_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "scope", Type: model.Text()},
		{Name: "open_only", Type: model.Bool()},
		{Name: "limit", Type: model.Int()},
	},
}

// ListDeliveriesArgsModel contiene los argumentos para listar entregas.
//
//	Ejemplo: `args := model.NewListDeliveriesArgs(ListDeliveriesArgsModel)`
var ListDeliveriesArgsModel = model.Definition{
	Name: "list_deliveries_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "alert_id", Type: model.Text()},
		{Name: "failed_only", Type: model.Bool()},
		{Name: "limit", Type: model.Int()},
	},
}

// TenantArgsModel es el argumento de las operaciones que necesitan solo el inquilino: summary, health, reload.
//
//	Ejemplo: `args := model.NewTenantArgs(TenantArgsModel)`
var TenantArgsModel = model.Definition{
	Name: "tenant_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
	},
}

// IdArgsModel es el argumento de las operaciones que nombran un registro: resolve_alert.
//
//	Ejemplo: `args := model.NewIdArgs(IdArgsModel)`
var IdArgsModel = model.Definition{
	Name: "id_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "id", Type: model.Text()},
	},
}

// Resultados que no son una tabla.

// ScopeSummaryModel es una fila de resumen: los avisos abiertos de un área contados por nivel. No lleva texto a propósito:
// es lo que ve el administrador ("farmacia: 3 problemas"), el detalle pertenece a quien esté a cargo del área.
//
//	Ejemplo: `resumen := model.NewScopeSummary(ScopeSummaryModel)`
var ScopeSummaryModel = model.Definition{
	Name: "scope_summary",
	Fields: model.Fields{
		{Name: "scope", Type: model.Text()},
		{Name: "infos", Type: model.Int()},
		{Name: "warnings", Type: model.Int()},
		{Name: "errors", Type: model.Int()},
	},
}

// HealthModel es la respuesta de salud: por qué las automatizaciones pueden no llegar a nadie, mostrado en lugar de fallar silenciosamente.
//
//	Ejemplo: `salud := model.NewHealth(HealthModel)`
var HealthModel = model.Definition{
	Name: "health",
	Fields: model.Fields{
		{Name: "config_error", Type: model.Text()},
		{Name: "runtime_error", Type: model.Text()},
		{Name: "open_alerts", Type: model.Int()},
		{Name: "failed_deliveries", Type: model.Int()},
	},
}
