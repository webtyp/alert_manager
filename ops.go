package alertmanager

import (
	"webtyp.com/model"
	"webtyp.com/router"
)

// Operation names, as the transport and the view see them: "<ModelName>.<name>".
const (
	OpListChannels  = "list_channels"
	OpUpsertChannel = "upsert_channel"
	OpUpdateChannel = "update_channel"
	OpDeleteChannel = "delete_channel"

	OpListSettings  = "list_settings"
	OpUpsertSetting = "upsert_setting"
	OpUpdateSetting = "update_setting"
	OpDeleteSetting = "delete_setting"

	OpListRules  = "list_rules"
	OpUpsertRule = "upsert_rule"
	OpUpdateRule = "update_rule"
	OpDeleteRule = "delete_rule"

	OpListAssignments  = "list_assignments"
	OpUpsertAssignment = "upsert_assignment"
	OpUpdateAssignment = "update_assignment"
	OpDeleteAssignment = "delete_assignment"

	OpListAlerts     = "list_alerts"
	OpResolveAlert   = "resolve_alert"
	OpListDeliveries = "list_deliveries"
	OpSummary        = "summary"
	OpHealth         = "health"
	OpReload         = "reload"

	OpRaiseManualAlert = "raise_manual_alert"
	OpMarkAlertSeen    = "mark_alert_seen"
	OpUnseenCount      = "unseen_count"
)

// Resources of the RBAC. One per table, so that a role can be granted exactly one. The two last are not tables:
// resSummary is the administrator's counts without text, resHealth the state of the automations.
const (
	resChannel    = "alert_channel"
	resSetting    = "alert_channel_setting"
	resRule       = "alert_rule"
	resAssignment = "alert_assignment"
	resRecord     = "alert_record"
	resDelivery   = "alert_delivery"
	resSummary    = "alert_summary"
	resHealth     = "alert_health"
)

// MountOperations registers every operation with the RBAC resource and action it needs and the type of its arguments.
// The detail of the alerts (alert_record) and the summary (alert_summary) are different resources on purpose: whoever is in
// charge of an area reads the first, the administrator only the second.
func (m *Module) MountOperations(reg router.OperationRegistry) {
	reg.Operation(OpListChannels, m.opListChannels).Requires(resChannel, model.Read).Accepts(&ListChannelsArgs{})
	reg.Operation(OpUpsertChannel, m.opUpsertChannel).Requires(resChannel, model.Create|model.Update).Accepts(&UpsertChannelArgs{})
	reg.Operation(OpUpdateChannel, m.opUpdateChannel).Requires(resChannel, model.Update).Accepts(&UpdateChannelArgs{})
	reg.Operation(OpDeleteChannel, m.opDeleteChannel).Requires(resChannel, model.Delete).Accepts(&DeleteIdsArgs{})

	reg.Operation(OpListSettings, m.opListSettings).Requires(resSetting, model.Read).Accepts(&ListSettingsArgs{})
	reg.Operation(OpUpsertSetting, m.opUpsertSetting).Requires(resSetting, model.Create|model.Update).Accepts(&UpsertSettingArgs{})
	reg.Operation(OpUpdateSetting, m.opUpdateSetting).Requires(resSetting, model.Update).Accepts(&UpdateSettingArgs{})
	reg.Operation(OpDeleteSetting, m.opDeleteSetting).Requires(resSetting, model.Delete).Accepts(&DeleteIdsArgs{})

	reg.Operation(OpListRules, m.opListRules).Requires(resRule, model.Read).Accepts(&ListRulesArgs{})
	reg.Operation(OpUpsertRule, m.opUpsertRule).Requires(resRule, model.Create|model.Update).Accepts(&UpsertRuleArgs{})
	reg.Operation(OpUpdateRule, m.opUpdateRule).Requires(resRule, model.Update).Accepts(&UpdateRuleArgs{})
	reg.Operation(OpDeleteRule, m.opDeleteRule).Requires(resRule, model.Delete).Accepts(&DeleteIdsArgs{})

	reg.Operation(OpListAssignments, m.opListAssignments).Requires(resAssignment, model.Read).Accepts(&ListAssignmentsArgs{})
	reg.Operation(OpUpsertAssignment, m.opUpsertAssignment).Requires(resAssignment, model.Create|model.Update).Accepts(&UpsertAssignmentArgs{})
	reg.Operation(OpUpdateAssignment, m.opUpdateAssignment).Requires(resAssignment, model.Update).Accepts(&UpdateAssignmentArgs{})
	reg.Operation(OpDeleteAssignment, m.opDeleteAssignment).Requires(resAssignment, model.Delete).Accepts(&DeleteIdsArgs{})

	reg.Operation(OpListAlerts, m.opListAlerts).Requires(resRecord, model.Read).Accepts(&ListAlertsArgs{})
	reg.Operation(OpResolveAlert, m.opResolveAlert).Requires(resRecord, model.Update).Accepts(&IdArgs{})
	reg.Operation(OpListDeliveries, m.opListDeliveries).Requires(resDelivery, model.Read).Accepts(&ListDeliveriesArgs{})
	reg.Operation(OpSummary, m.opSummary).Requires(resSummary, model.Read).Accepts(&TenantArgs{})
	reg.Operation(OpHealth, m.opHealth).Requires(resHealth, model.Read).Accepts(&TenantArgs{})
	reg.Operation(OpReload, m.opReload).Requires(resChannel, model.Update).Accepts(&TenantArgs{})

	reg.Operation(OpRaiseManualAlert, m.opRaiseManualAlert).Requires(resRecord, model.Create).Accepts(&RaiseManualAlertArgs{})
	reg.Operation(OpMarkAlertSeen, m.opMarkAlertSeen).Requires(resRecord, model.Update).Accepts(&MarkAlertSeenArgs{})
	reg.Operation(OpUnseenCount, m.opUnseenCount).Requires(resRecord, model.Read).Accepts(&UnseenCountArgs{})
}

var _ router.OperationModule = (*Module)(nil)

// answer encodes v, or answers the failure.
func answer(ctx router.Context, v model.Encodable, err error) {
	if err != nil {
		writeError(ctx, err)
		return
	}
	if err := ctx.Encode(v); err != nil {
		writeError(ctx, err)
	}
}

func (m *Module) opListAlerts(ctx router.Context) {
	var args ListAlertsArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	items, err := m.ListAlerts(args)
	list := make(AlertRecordList, len(items))
	for i := range items {
		list[i] = &items[i]
	}
	answer(ctx, &list, err)
}

func (m *Module) opResolveAlert(ctx router.Context) {
	var args IdArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	rec, err := m.ResolveAlert(args.TenantId, args.Id)
	answer(ctx, &rec, err)
}

func (m *Module) opListDeliveries(ctx router.Context) {
	var args ListDeliveriesArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	items, err := m.ListDeliveries(args)
	list := make(AlertDeliveryList, len(items))
	for i := range items {
		list[i] = &items[i]
	}
	answer(ctx, &list, err)
}

func (m *Module) opSummary(ctx router.Context) {
	var args TenantArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	items, err := m.Summary(args)
	list := make(ScopeSummaryList, len(items))
	for i := range items {
		list[i] = &items[i]
	}
	answer(ctx, &list, err)
}

func (m *Module) opHealth(ctx router.Context) {
	var args TenantArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	h, err := m.Health(args)
	answer(ctx, &h, err)
}

func (m *Module) opRaiseManualAlert(ctx router.Context) {
	var args RaiseManualAlertArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	rec, err := m.RaiseManual(args)
	answer(ctx, &rec, err)
}

func (m *Module) opMarkAlertSeen(ctx router.Context) {
	var args MarkAlertSeenArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	err := m.MarkSeen(args.TenantId, args.AlertId, args.RecipientId)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}

func (m *Module) opUnseenCount(ctx router.Context) {
	var args UnseenCountArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	count, err := m.UnseenCount(args.TenantId, args.RecipientId, args.SourceModule)
	res := UnseenCountResult{Count: int64(count)}
	answer(ctx, &res, err)
}

// opReload reloads the channels and answers the health that results, so that the caller sees at once what is still wrong.
func (m *Module) opReload(ctx router.Context) {
	var args TenantArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	m.Reload(args.TenantId) // the problems it finds are part of the answer below, not a failure of the operation
	h, err := m.Health(args)
	answer(ctx, &h, err)
}
