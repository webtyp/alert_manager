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

// Item projects a record as a view.Item: the label of a row and its secondary text.
func (m *AlertChannel) Item() view.Item {
	return view.Item{ID: m.Id, Label: m.Name, Description: m.Kind}
}
func (m *AlertChannelSetting) Item() view.Item {
	return view.Item{ID: m.Id, Label: m.Key, Description: m.Value}
}
func (m *AlertRule) Item() view.Item {
	return view.Item{ID: m.Id, Label: m.Code, Description: m.ChannelName}
}
func (m *AlertAssignment) Item() view.Item {
	return view.Item{ID: m.Id, Label: m.Name, Description: m.Scope}
}
func (m *AlertRecord) Item() view.Item {
	desc := m.Scope
	if m.SourceModule != "" {
		if desc != "" {
			desc += " — " + m.SourceModule
		} else {
			desc = m.SourceModule
		}
	}
	return view.Item{ID: m.Id, Label: m.Subject, Description: desc}
}
func (m *AlertDelivery) Item() view.Item {
	return view.Item{ID: m.Id, Label: m.RecipientName, Description: m.Channel}
}

// NewChannelView builds the Presenter of the channels: the engine a renderer (crudview or any other) wraps. The app picks
// the renderer; this module imports only view, model and router.
func NewChannelView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListChannels, Save: OpUpsertChannel, Update: OpUpdateChannel, Delete: OpDeleteChannel},
		func() model.ModelSlice { return &AlertChannelList{} })
	allOpts := append([]view.Option{view.WithTitle(titleChannels)}, opts...)
	return view.New(b, &AlertChannel{}, allOpts...)
}

// NewSettingView builds the Presenter of the channel settings.
func NewSettingView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListSettings, Save: OpUpsertSetting, Update: OpUpdateSetting, Delete: OpDeleteSetting},
		func() model.ModelSlice { return &AlertChannelSettingList{} })
	allOpts := append([]view.Option{view.WithTitle(titleSettings)}, opts...)
	return view.New(b, &AlertChannelSetting{}, allOpts...)
}

// NewRuleView builds the Presenter of the rules.
func NewRuleView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListRules, Save: OpUpsertRule, Update: OpUpdateRule, Delete: OpDeleteRule},
		func() model.ModelSlice { return &AlertRuleList{} })
	allOpts := append([]view.Option{view.WithTitle(titleRules)}, opts...)
	return view.New(b, &AlertRule{}, allOpts...)
}

// NewAssignmentView builds the Presenter of the people to notify.
func NewAssignmentView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListAssignments, Save: OpUpsertAssignment, Update: OpUpdateAssignment, Delete: OpDeleteAssignment},
		func() model.ModelSlice { return &AlertAssignmentList{} })
	allOpts := append([]view.Option{view.WithTitle(titleAssignments)}, opts...)
	return view.New(b, &AlertAssignment{}, allOpts...)
}

// NewAlertView builds the read-only Presenter of the inbox. Resolving an alert is the operation resolve_alert.
func NewAlertView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{
			Module: ModelName,
			List: OpListAlerts,
			Actions: []view.Action{
				{Op: OpResolveAlert, Label: "Resolver"},
				{Op: OpMarkAlertSeen, Label: "Marcar como visto"},
				{Op: OpRaiseManualAlert, Label: "Aviso manual"},
			},
		},
		func() model.ModelSlice { return &AlertRecordList{} })
	allOpts := append([]view.Option{view.WithTitle("Bandeja")}, opts...)
	return view.New(b, &AlertRecord{}, allOpts...)
}

// NewDeliveryView builds the read-only Presenter of the delivery log.
func NewDeliveryView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListDeliveries},
		func() model.ModelSlice { return &AlertDeliveryList{} })
	allOpts := append([]view.Option{view.WithTitle(titleDeliveries)}, opts...)
	return view.New(b, &AlertDelivery{}, allOpts...)
}
