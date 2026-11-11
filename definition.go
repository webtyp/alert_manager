package alertmanager

import (
	"webtyp.com/input"
	"webtyp.com/model"
)

var AlertChannelModel = model.Definition{
	Name:  "alert_channel",
	Allow: model.Create | model.Read | model.Update | model.Delete,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.HaveNoBusinessRule,
		Update: model.AddMyBusinessRule,
		Delete: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "name", Type: input.Text(), Label: "Name", NotNull: true, Item: model.ItemLabel, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_'}, Minimum: 1, Maximum: 60}},
		{Name: "kind", Type: input.Text(), Label: "Kind", NotNull: true, Item: model.ItemDescription, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'_'}, Minimum: 1, Maximum: 30}},
		{Name: "enabled", Type: input.Checkbox(), Label: "Enabled"},
		{Name: "updated_at", Type: model.Int(), OmitEmpty: true, ServerOnly: true},
	},
}

var AlertChannelSettingModel = model.Definition{
	Name:  "alert_channel_setting",
	Allow: model.Create | model.Read | model.Update | model.Delete,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.HaveNoBusinessRule,
		Update: model.AddMyBusinessRule,
		Delete: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "channel_id", Type: model.Text(), Ref: &AlertChannelModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true},
		{Name: "key", Type: input.Text(), Label: "Key", NotNull: true, Item: model.ItemLabel, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'_', '.'}, Minimum: 1, Maximum: 60}},
		{Name: "value", Type: input.Text(), Label: "Value", NotNull: true, Item: model.ItemDescription, Permitted: model.Permitted{Letters: true, Numbers: true, Spaces: true, Extra: []rune{'_', '.', '-', '@', '+', ':', '/'}, Minimum: 1, Maximum: 255}},
		{Name: "is_secret", Type: input.Checkbox(), Label: "Secret name"},
		{Name: "updated_at", Type: model.Int(), OmitEmpty: true, ServerOnly: true},
	},
}

var AlertRuleModel = model.Definition{
	Name:  "alert_rule",
	Allow: model.Create | model.Read | model.Update | model.Delete,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.HaveNoBusinessRule,
		Update: model.AddMyBusinessRule,
		Delete: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "code", Type: input.Text(), Label: "Alert code", NotNull: true, Item: model.ItemLabel, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'_', '.'}, Minimum: 1, Maximum: 80}},
		{Name: "channel_name", Type: input.Text(), Label: "Channel", NotNull: true, Item: model.ItemDescription, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_'}, Minimum: 1, Maximum: 60}},
		{Name: "enabled", Type: input.Checkbox(), Label: "Enabled"},
		{Name: "updated_at", Type: model.Int(), OmitEmpty: true, ServerOnly: true},
	},
}

var AlertAssignmentModel = model.Definition{
	Name:  "alert_assignment",
	Allow: model.Create | model.Read | model.Update | model.Delete,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.HaveNoBusinessRule,
		Update: model.AddMyBusinessRule,
		Delete: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "scope", Type: input.Text(), Label: "Scope", NotNull: true, Item: model.ItemDescription, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'_', '.'}, Minimum: 1, Maximum: 60}},
		{Name: "recipient_id", Type: model.Text(), OmitEmpty: true},
		{Name: "name", Type: input.Text(), Label: "Name", NotNull: true, Item: model.ItemLabel, Permitted: model.Permitted{Letters: true, Tilde: true, Spaces: true, Extra: []rune{'.', '-'}, Minimum: 1, Maximum: 100}},
		{Name: "email", Type: input.Text(), Label: "Email", OmitEmpty: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'@', '.', '_', '-', '+'}, Minimum: 3, Maximum: 254}},
		{Name: "phone", Type: input.Text(), Label: "Phone", OmitEmpty: true, Permitted: model.Permitted{Numbers: true, Extra: []rune{'+'}, Minimum: 8, Maximum: 16}},
		{Name: "is_active", Type: input.Checkbox(), Label: "Active"},
		{Name: "updated_at", Type: model.Int(), OmitEmpty: true, ServerOnly: true},
	},
}

var AlertRecordModel = model.Definition{
	Name:  "alert_record",
	Allow: model.Create | model.Read | model.Update,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.HaveNoBusinessRule,
		Update: model.AddMyBusinessRule,
	},
	ExternalCalls: []model.ExternalCallDefinition{
		{Name: "Deliver", Mode: model.RetryInBackground, MaxAttempts: 3},
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "code", Type: model.Text(), NotNull: true},
		{Name: "scope", Type: model.Text(), OmitEmpty: true, Item: model.ItemDescription},
		{Name: "level", Type: model.Int()},
		{Name: "subject", Type: model.Text(), NotNull: true, Item: model.ItemLabel},
		{Name: "body", Type: model.Text(), NotNull: true},
		{Name: "source_module", Type: model.Text(), OmitEmpty: true, Item: model.ItemDescription},
		{Name: "source_id", Type: model.Text(), OmitEmpty: true},
		{Name: "created_by", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "created_at", Type: model.Int(), ServerOnly: true},
		{Name: "resolved_at", Type: model.Int(), OmitEmpty: true, ServerOnly: true},
	},
}

var AlertChannelReloadModel = model.Definition{
	Name:  "alert_channel_reload",
	Allow: model.Create | model.Read,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.HaveNoBusinessRule,
	},
	ExternalCalls: []model.ExternalCallDefinition{
		{Name: "Reload", Mode: model.WaitForReply, MaxWaitSeconds: 5},
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "status", Type: model.Text(), ServerOnly: true},
		{Name: "failure", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "actor_id", Type: model.Text(), ServerOnly: true},
		{Name: "created_at", Type: model.Int(), ServerOnly: true},
	},
}

var AlertDeliveryModel = model.Definition{
	Name:  "alert_delivery",
	Allow: model.Read | model.Update,
	Rules: model.Rules{
		Read:   model.HaveNoBusinessRule,
		Update: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "alert_id", Type: model.Text(), Ref: &AlertRecordModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true},
		{Name: "recipient_id", Type: model.Text(), OmitEmpty: true},
		{Name: "recipient_name", Type: model.Text(), OmitEmpty: true, Item: model.ItemLabel},
		{Name: "channel", Type: model.Text(), OmitEmpty: true, Item: model.ItemDescription},
		{Name: "ok", Type: model.Bool()},
		{Name: "failure", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "created_at", Type: model.Int(), ServerOnly: true},
		{Name: "seen_at", Type: model.Int(), ServerOnly: true},
	},
}

var RaiseManualAlertArgsModel = model.Definition{
	Name: "raise_manual_alert_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "scope", Type: input.Text(), Label: "Area", NotNull: true},
		{Name: "subject", Type: input.Text(), Label: "Subject", NotNull: true, Permitted: model.Permitted{Minimum: 1, Maximum: 200}},
		{Name: "body", Type: input.Textarea(), Label: "Detail", NotNull: true},
		{Name: "level", Type: input.Number(), Label: "Level"},
		{Name: "created_by", Type: model.Text(), OmitEmpty: true},
	},
}

var MarkAlertSeenArgsModel = model.Definition{
	Name: "mark_alert_seen_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "alert_id", Type: model.Text(), NotNull: true},
		{Name: "recipient_id", Type: model.Text(), NotNull: true},
	},
}

var UnseenCountArgsModel = model.Definition{
	Name: "unseen_count_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "recipient_id", Type: model.Text(), NotNull: true},
		{Name: "source_module", Type: model.Text(), OmitEmpty: true},
	},
}

var UnseenCountResultModel = model.Definition{
	Name:  "unseen_count_result",
	Allow: model.Read,
	Rules: model.Rules{
		Read: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "count", Type: model.Int()},
	},
}

var ListChannelsArgsModel = model.Definition{
	Name: "list_channels_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
	},
}

var ListSettingsArgsModel = model.Definition{
	Name: "list_settings_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "channel_id", Type: model.Text()},
	},
}

var ListRulesArgsModel = model.Definition{
	Name: "list_rules_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
	},
}

var ListAssignmentsArgsModel = model.Definition{
	Name: "list_assignments_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "scope", Type: model.Text()},
	},
}

var ListAlertsArgsModel = model.Definition{
	Name: "list_alerts_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "scope", Type: model.Text()},
		{Name: "open_only", Type: model.Bool()},
		{Name: "limit", Type: model.Int()},
	},
}

var ListDeliveriesArgsModel = model.Definition{
	Name: "list_deliveries_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "alert_id", Type: model.Text()},
		{Name: "failed_only", Type: model.Bool()},
		{Name: "limit", Type: model.Int()},
	},
}

var TenantArgsModel = model.Definition{
	Name: "tenant_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
	},
}

var IdArgsModel = model.Definition{
	Name: "id_args",
	Wire: true,
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text()},
		{Name: "id", Type: model.Text()},
	},
}


var ScopeSummaryModel = model.Definition{
	Name:  "alert_summary",
	Allow: model.Read,
	Rules: model.Rules{
		Read: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "scope", Type: model.Text()},
		{Name: "infos", Type: model.Int()},
		{Name: "warnings", Type: model.Int()},
		{Name: "errors", Type: model.Int()},
	},
}

var HealthModel = model.Definition{
	Name:  "alert_health",
	Allow: model.Read,
	Rules: model.Rules{
		Read: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "config_error", Type: model.Text()},
		{Name: "runtime_error", Type: model.Text()},
		{Name: "open_alerts", Type: model.Int()},
		{Name: "failed_deliveries", Type: model.Int()},
	},
}

var Definition = model.ModuleDefinition{
	Name: "alert_manager",
	Entities: []model.Definition{
		AlertChannelModel,
		AlertChannelSettingModel,
		AlertRuleModel,
		AlertAssignmentModel,
		AlertRecordModel,
		AlertChannelReloadModel,
		AlertDeliveryModel,
		ScopeSummaryModel,
		HealthModel,
		UnseenCountResultModel,
	},
}
