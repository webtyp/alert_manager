package alertmanager

import (
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
)

const (
	titleChannels    = "Channels"
	titleSettings    = "Channel settings"
	titleRules       = "Rules"
	titleAssignments = "People to notify"
	titleAlerts      = "Alerts"
	titleDeliveries  = "Deliveries"
)

// NewChannelView construye el Presenter de los canales: el motor que envuelve un renderizador (crudview o cualquier otro). La app elige
// el renderizador; este módulo solo importa view, model y router.
//
//	Ejemplo: `vista := alertmanager.NewChannelView(caller)`
func NewChannelView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListChannels, Save: OpUpsertChannel, Update: OpUpdateChannel, Delete: OpDeleteChannel, Page: view.Page{First: view.All}},
		func() model.ModelSlice { return &AlertChannelList{} })
	allOpts := append([]view.Option{view.WithTitle(titleChannels)}, opts...)
	return view.New(b, &AlertChannel{}, allOpts...)
}

// NewSettingView construye el Presenter de las configuraciones de canal.
//
//	Ejemplo: `vista := alertmanager.NewSettingView(caller)`
func NewSettingView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListSettings, Save: OpUpsertSetting, Update: OpUpdateSetting, Delete: OpDeleteSetting, Page: view.Page{First: view.All}},
		func() model.ModelSlice { return &AlertChannelSettingList{} })
	allOpts := append([]view.Option{view.WithTitle(titleSettings)}, opts...)
	return view.New(b, &AlertChannelSetting{}, allOpts...)
}

// NewRuleView construye el Presenter de las reglas.
//
//	Ejemplo: `vista := alertmanager.NewRuleView(caller)`
func NewRuleView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListRules, Save: OpUpsertRule, Update: OpUpdateRule, Delete: OpDeleteRule, Page: view.Page{First: view.All}},
		func() model.ModelSlice { return &AlertRuleList{} })
	allOpts := append([]view.Option{view.WithTitle(titleRules)}, opts...)
	return view.New(b, &AlertRule{}, allOpts...)
}

// NewAssignmentView construye el Presenter de los responsables a notificar.
//
//	Ejemplo: `vista := alertmanager.NewAssignmentView(caller)`
func NewAssignmentView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListAssignments, Save: OpUpsertAssignment, Update: OpUpdateAssignment, Delete: OpDeleteAssignment, Page: view.Page{First: view.All}},
		func() model.ModelSlice { return &AlertAssignmentList{} })
	allOpts := append([]view.Option{view.WithTitle(titleAssignments)}, opts...)
	return view.New(b, &AlertAssignment{}, allOpts...)
}

// NewAlertView construye el Presenter de solo lectura de la bandeja. Resolver un aviso es la operación resolve_alert.
//
//	Ejemplo: `vista := alertmanager.NewAlertView(caller)`
func NewAlertView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{
			Module: ModelName,
			List: OpListAlerts,
			Actions: []view.Action{
				{Op: OpResolveAlert, Label: "Resolve"},
				{Op: OpMarkAlertSeen, Label: "Mark as seen"},
				{Op: OpRaiseManualAlert, Label: "Manual alert"},
			},
			Page: view.Page{First: 50, Size: 50, More: true},
		},
		func() model.ModelSlice { return &AlertRecordList{} })
	allOpts := append([]view.Option{view.WithTitle("Bandeja")}, opts...)
	return view.New(b, &AlertRecord{}, allOpts...)
}

// NewDeliveryView construye el Presenter de solo lectura del registro de envíos.
//
//	Ejemplo: `vista := alertmanager.NewDeliveryView(caller)`
func NewDeliveryView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListDeliveries, Page: view.Page{First: 50, Size: 50, More: true}},
		func() model.ModelSlice { return &AlertDeliveryList{} })
	allOpts := append([]view.Option{view.WithTitle(titleDeliveries)}, opts...)
	return view.New(b, &AlertDelivery{}, allOpts...)
}
