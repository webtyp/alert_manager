package alertmanager

import (
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/rpc"
	"webtyp.com/view"
)

// Nombres de operación, como los ven el transporte y la vista: "<ModelName>.<name>".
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

var (
	ResourceSummary = model.FeatureResource("alert_summary")
	ResourceHealth  = model.FeatureResource("alert_health")
)

// MountOperations registra cada operación con el recurso RBAC y la acción que necesita y el tipo de sus argumentos.
// El detalle de los avisos (alert_record) y el resumen (alert_summary) son recursos diferentes a propósito: quien está a
// cargo de un área lee el primero, el administrador solo el segundo.
//
//	Ejemplo: `modulo.MountOperations(registro)`
func (m *Module) MountOperations(reg router.OperationRegistry) {
	reg.Operation(OpListChannels, m.opListChannels).Requires(model.ResourceOf(&AlertChannelModel), model.Read).Accepts(&ListChannelsArgs{})
	view.MountSave(reg, OpUpsertChannel, func(x *AlertChannel) error {
		if x.TenantId == "" {
			x.TenantId = m.tenant
		}
		out, err := m.UpsertChannel(*x)
		*x = out
		return err
	}).Requires(model.ResourceOf(&AlertChannelModel), model.Create|model.Update)
	reg.Operation(OpUpdateChannel, m.opUpdateChannel).Requires(model.ResourceOf(&AlertChannelModel), model.Update).Accepts(&UpdateChannelArgs{})
	view.MountDelete(reg, OpDeleteChannel, func(ids []string) error {
		return m.DeleteChannels(ids)
	}).Requires(model.ResourceOf(&AlertChannelModel), model.Delete)

	reg.Operation(OpListSettings, m.opListSettings).Requires(model.ResourceOf(&AlertChannelSettingModel), model.Read).Accepts(&ListSettingsArgs{})
	view.MountSave(reg, OpUpsertSetting, func(x *AlertChannelSetting) error {
		if x.TenantId == "" {
			x.TenantId = m.tenant
		}
		out, err := m.UpsertSetting(*x)
		*x = out
		return err
	}).Requires(model.ResourceOf(&AlertChannelSettingModel), model.Create|model.Update)
	reg.Operation(OpUpdateSetting, m.opUpdateSetting).Requires(model.ResourceOf(&AlertChannelSettingModel), model.Update).Accepts(&UpdateSettingArgs{})
	view.MountDelete(reg, OpDeleteSetting, func(ids []string) error {
		return m.DeleteSettings(ids)
	}).Requires(model.ResourceOf(&AlertChannelSettingModel), model.Delete)

	reg.Operation(OpListRules, m.opListRules).Requires(model.ResourceOf(&AlertRuleModel), model.Read).Accepts(&ListRulesArgs{})
	view.MountSave(reg, OpUpsertRule, func(x *AlertRule) error {
		if x.TenantId == "" {
			x.TenantId = m.tenant
		}
		out, err := m.UpsertRule(*x)
		*x = out
		return err
	}).Requires(model.ResourceOf(&AlertRuleModel), model.Create|model.Update)
	reg.Operation(OpUpdateRule, m.opUpdateRule).Requires(model.ResourceOf(&AlertRuleModel), model.Update).Accepts(&UpdateRuleArgs{})
	view.MountDelete(reg, OpDeleteRule, func(ids []string) error {
		return m.DeleteRules(ids)
	}).Requires(model.ResourceOf(&AlertRuleModel), model.Delete)

	reg.Operation(OpListAssignments, m.opListAssignments).Requires(model.ResourceOf(&AlertAssignmentModel), model.Read).Accepts(&ListAssignmentsArgs{})
	view.MountSave(reg, OpUpsertAssignment, func(x *AlertAssignment) error {
		if x.TenantId == "" {
			x.TenantId = m.tenant
		}
		out, err := m.UpsertAssignment(*x)
		*x = out
		return err
	}).Requires(model.ResourceOf(&AlertAssignmentModel), model.Create|model.Update)
	reg.Operation(OpUpdateAssignment, m.opUpdateAssignment).Requires(model.ResourceOf(&AlertAssignmentModel), model.Update).Accepts(&UpdateAssignmentArgs{})
	view.MountDelete(reg, OpDeleteAssignment, func(ids []string) error {
		return m.DeleteAssignments(ids)
	}).Requires(model.ResourceOf(&AlertAssignmentModel), model.Delete)

	reg.Operation(OpListAlerts, m.opListAlerts).Requires(model.ResourceOf(&AlertRecordModel), model.Read).Accepts(&ListAlertsArgs{})
	reg.Operation(OpResolveAlert, m.opResolveAlert).Requires(model.ResourceOf(&AlertRecordModel), model.Update).Accepts(&IdArgs{})
	reg.Operation(OpListDeliveries, m.opListDeliveries).Requires(model.ResourceOf(&AlertDeliveryModel), model.Read).Accepts(&ListDeliveriesArgs{})
	reg.Operation(OpSummary, m.opSummary).Requires(ResourceSummary, model.Read).Accepts(&TenantArgs{})
	reg.Operation(OpHealth, m.opHealth).Requires(ResourceHealth, model.Read).Accepts(&TenantArgs{})
	reg.Operation(OpReload, m.opReload).Requires(model.ResourceOf(&AlertChannelModel), model.Update).Accepts(&TenantArgs{})

	reg.Operation(OpRaiseManualAlert, m.opRaiseManualAlert).Requires(model.ResourceOf(&AlertRecordModel), model.Create).Accepts(&RaiseManualAlertArgs{})
	reg.Operation(OpMarkAlertSeen, m.opMarkAlertSeen).Requires(model.ResourceOf(&AlertRecordModel), model.Update).Accepts(&MarkAlertSeenArgs{})
	reg.Operation(OpUnseenCount, m.opUnseenCount).Requires(model.ResourceOf(&AlertRecordModel), model.Read).Accepts(&UnseenCountArgs{})
}

var _ router.OperationModule = (*Module)(nil)

// answer codifica v, o responde con el fallo.
func answer(ctx router.Context, v model.Encodable, err error) {
	if err != nil {
		rpc.WriteError(ctx, err)
		return
	}
	if err := ctx.Encode(v); err != nil {
		rpc.WriteError(ctx, err)
	}
}

func (m *Module) opListAlerts(ctx router.Context) {
	var args view.ListArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	items, err := m.listAlertsView(args.Search, args.After, view.Cap(args.Limit))
	list := make(AlertRecordList, len(items))
	for i := range items {
		list[i] = &items[i]
	}
	answer(ctx, &list, err)
}

func (m *Module) opResolveAlert(ctx router.Context) {
	var args IdArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	rec, err := m.ResolveAlert(args.TenantId, args.Id)
	answer(ctx, &rec, err)
}

func (m *Module) opListDeliveries(ctx router.Context) {
	var args view.ListArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	items, err := m.listDeliveriesView(args.Search, args.After, view.Cap(args.Limit))
	list := make(AlertDeliveryList, len(items))
	for i := range items {
		list[i] = &items[i]
	}
	answer(ctx, &list, err)
}

func (m *Module) opSummary(ctx router.Context) {
	var args TenantArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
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
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	h, err := m.Health(args)
	answer(ctx, &h, err)
}

func (m *Module) opRaiseManualAlert(ctx router.Context) {
	var args RaiseManualAlertArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	rec, err := m.RaiseManual(args)
	answer(ctx, &rec, err)
}

func (m *Module) opMarkAlertSeen(ctx router.Context) {
	var args MarkAlertSeenArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	err := m.MarkSeen(args.TenantId, args.AlertId, args.RecipientId)
	if err != nil {
		rpc.WriteError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}

func (m *Module) opUnseenCount(ctx router.Context) {
	var args UnseenCountArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	count, err := m.UnseenCount(args.TenantId, args.RecipientId, args.SourceModule)
	res := UnseenCountResult{Count: int64(count)}
	answer(ctx, &res, err)
}

// opReload recarga los canales y responde con la salud que resulta, para que el invocador vea al instante qué sigue mal.
func (m *Module) opReload(ctx router.Context) {
	var args TenantArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	m.Reload(args.TenantId) // the problems it finds are part of the answer below, not a failure of the operation
	h, err := m.Health(args)
	answer(ctx, &h, err)
}
