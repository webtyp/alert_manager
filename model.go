package alertmanager

import (
	"webtyp.com/input"
	"webtyp.com/model"
)

// ModelName is the wire and RBAC prefix of the module: operations are called "<ModelName>.<op>".
const ModelName = "alert"

// AlertChannelModel is one channel instance the application configured (webtyp.com/notify.Config without its settings).
// kind names the driver that builds it ("email", "whatsapp"); name is what the rules refer to. A disabled channel is never built.
var AlertChannelModel = model.Definition{
	Name: "alert_channel",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "name", Type: input.Text(), Label: "Name", NotNull: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_'}, Minimum: 1, Maximum: 60}},
		{Name: "kind", Type: input.Text(), Label: "Kind", NotNull: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'_'}, Minimum: 1, Maximum: 30}},
		{Name: "enabled", Type: input.Checkbox(), Label: "Enabled"},
		{Name: "updated_at", Type: model.Int(), OmitEmpty: true},
	},
}

// AlertChannelSettingModel is one setting of a channel. A public setting keeps its value; a secret keeps only the NAME of
// the secret in the destination's secret store (is_secret), never the secret itself.
var AlertChannelSettingModel = model.Definition{
	Name: "alert_channel_setting",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "channel_id", Type: model.Text(), Ref: &AlertChannelModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true},
		{Name: "key", Type: input.Text(), Label: "Key", NotNull: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'_', '.'}, Minimum: 1, Maximum: 60}},
		{Name: "value", Type: input.Text(), Label: "Value", NotNull: true, Permitted: model.Permitted{Letters: true, Numbers: true, Spaces: true, Extra: []rune{'_', '.', '-', '@', '+', ':', '/'}, Minimum: 1, Maximum: 255}},
		{Name: "is_secret", Type: input.Checkbox(), Label: "Secret name"},
		{Name: "updated_at", Type: model.Int(), OmitEmpty: true},
	},
}

// AlertRuleModel turns one alert code on for one channel. The set of enabled rows with the same code is the
// notify.Automation of that code. channel_name is a soft reference: a name that no enabled channel carries is reported by
// Health, not refused, so that a rule can be written before its channel.
var AlertRuleModel = model.Definition{
	Name: "alert_rule",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "code", Type: input.Text(), Label: "Alert code", NotNull: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'_', '.'}, Minimum: 1, Maximum: 80}},
		{Name: "channel_name", Type: input.Text(), Label: "Channel", NotNull: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_'}, Minimum: 1, Maximum: 60}},
		{Name: "enabled", Type: input.Checkbox(), Label: "Enabled"},
		{Name: "updated_at", Type: model.Int(), OmitEmpty: true},
	},
}

// AlertAssignmentModel says who receives the alerts of one scope (an area of the business: "pharmacy", "supplies").
// recipient_id is the id of the person in its own module (optional); email and phone are the addresses the channels use.
var AlertAssignmentModel = model.Definition{
	Name: "alert_assignment",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "scope", Type: input.Text(), Label: "Scope", NotNull: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'_', '.'}, Minimum: 1, Maximum: 60}},
		{Name: "recipient_id", Type: model.Text(), OmitEmpty: true},
		{Name: "name", Type: input.Text(), Label: "Name", NotNull: true, Permitted: model.Permitted{Letters: true, Tilde: true, Spaces: true, Extra: []rune{'.', '-'}, Minimum: 1, Maximum: 100}},
		{Name: "email", Type: input.Text(), Label: "Email", OmitEmpty: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'@', '.', '_', '-', '+'}, Minimum: 3, Maximum: 254}},
		{Name: "phone", Type: input.Text(), Label: "Phone", OmitEmpty: true, Permitted: model.Permitted{Numbers: true, Extra: []rune{'+'}, Minimum: 8, Maximum: 16}},
		{Name: "is_active", Type: input.Checkbox(), Label: "Active"},
		{Name: "updated_at", Type: model.Int(), OmitEmpty: true},
	},
}

// AlertRecordModel is an alert that was raised: the in-app inbox. level is a msgtype.Type (Info, Warning, Error);
// resolved_at is 0 while the alert is open. Append-only except for resolved_at.
var AlertRecordModel = model.Definition{
	Name: "alert_record",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "code", Type: model.Text(), NotNull: true},
		{Name: "scope", Type: model.Text(), OmitEmpty: true},
		{Name: "level", Type: model.Int()},
		{Name: "subject", Type: model.Text(), NotNull: true},
		{Name: "body", Type: model.Text(), NotNull: true},
		{Name: "source_module", Type: model.Text(), OmitEmpty: true}, // origin module name (e.g. "supply_manager")
		{Name: "source_id", Type: model.Text(), OmitEmpty: true},     // origin entity id (e.g. "item-123")
		{Name: "created_by", Type: model.Text(), OmitEmpty: true},    // user id who raised a manual alert, or "" for system
		{Name: "created_at", Type: model.Int()},
		{Name: "resolved_at", Type: model.Int(), OmitEmpty: true},
	},
}

// AlertDeliveryModel is one attempt to deliver one alert to one person through one channel: what was sent and what failed.
// An empty channel with an error is "nobody to tell" or "no channel on the rule". Append-only.
var AlertDeliveryModel = model.Definition{
	Name: "alert_delivery",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "alert_id", Type: model.Text(), Ref: &AlertRecordModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true},
		{Name: "recipient_id", Type: model.Text(), OmitEmpty: true},
		{Name: "recipient_name", Type: model.Text(), OmitEmpty: true},
		{Name: "channel", Type: model.Text(), OmitEmpty: true},
		{Name: "ok", Type: model.Bool()},
		{Name: "failure", Type: model.Text(), OmitEmpty: true},
		{Name: "created_at", Type: model.Int()},
		{Name: "seen_at", Type: model.Int()}, // 0 = not seen yet; unix timestamp when seen
	},
}

// RaiseManualAlertArgsModel is used to raise a manual alert by a user (D11).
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

// MarkAlertSeenArgsModel marks all deliveries of an alert seen by a recipient (D16).
var MarkAlertSeenArgsModel = model.Definition{
	Name: "mark_alert_seen_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "alert_id", Type: model.Text(), NotNull: true},
		{Name: "recipient_id", Type: model.Text(), NotNull: true},
	},
}

// UnseenCountArgsModel counts unseen alerts for a recipient in a module or across all modules (D18).
var UnseenCountArgsModel = model.Definition{
	Name: "unseen_count_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "recipient_id", Type: model.Text(), NotNull: true},
		{Name: "source_module", Type: model.Text(), OmitEmpty: true},
	},
}

// UnseenCountResultModel returns the count of unseen alerts.
var UnseenCountResultModel = model.Definition{
	Name: "unseen_count_result",
	Fields: model.Fields{
		{Name: "count", Type: model.Int()},
	},
}

// Arguments of the operations. Each has tenant_id first.

var ListChannelsArgsModel = model.Definition{
	Name: "list_channels_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
	},
}

var ListSettingsArgsModel = model.Definition{
	Name: "list_settings_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "channel_id", Type: model.Text()},
	},
}

var ListRulesArgsModel = model.Definition{
	Name: "list_rules_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
	},
}

var ListAssignmentsArgsModel = model.Definition{
	Name: "list_assignments_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "scope", Type: model.Text()},
	},
}

var ListAlertsArgsModel = model.Definition{
	Name: "list_alerts_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "scope", Type: model.Text()},
		{Name: "open_only", Type: model.Bool()},
		{Name: "limit", Type: model.Int()},
	},
}

var ListDeliveriesArgsModel = model.Definition{
	Name: "list_deliveries_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "alert_id", Type: model.Text()},
		{Name: "failed_only", Type: model.Bool()},
		{Name: "limit", Type: model.Int()},
	},
}

// TenantArgsModel is the argument of the operations that need only the tenant: summary, health, reload.
var TenantArgsModel = model.Definition{
	Name: "tenant_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
	},
}

// IdArgsModel is the argument of the operations that name one record: resolve_alert.
var IdArgsModel = model.Definition{
	Name: "id_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "id", Type: model.Text()},
	},
}

// Results that are not a table.

// ScopeSummaryModel is one row of summary: the open alerts of one scope counted by level. It carries no text on purpose:
// it is what the administrator sees ("pharmacy: 3 problems"), the detail belongs to whoever is in charge of the scope.
var ScopeSummaryModel = model.Definition{
	Name: "scope_summary",
	Fields: model.Fields{
		{Name: "scope", Type: model.Text()},
		{Name: "infos", Type: model.Int()},
		{Name: "warnings", Type: model.Int()},
		{Name: "errors", Type: model.Int()},
	},
}

// HealthModel is the answer of health: why the automations may not reach anyone, shown instead of failing silently.
var HealthModel = model.Definition{
	Name: "health",
	Fields: model.Fields{
		{Name: "config_error", Type: model.Text()},
		{Name: "runtime_error", Type: model.Text()},
		{Name: "open_alerts", Type: model.Int()},
		{Name: "failed_deliveries", Type: model.Int()},
	},
}
