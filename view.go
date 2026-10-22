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
func NewChannelView(caller router.Caller) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListChannels, Save: OpUpsertChannel, Update: OpUpdateChannel, Delete: OpDeleteChannel},
		func() model.ModelSlice { return &AlertChannelList{} })
	return view.New(b, &AlertChannel{}, view.WithTitle(titleChannels))
}

// NewSettingView builds the Presenter of the channel settings.
func NewSettingView(caller router.Caller) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListSettings, Save: OpUpsertSetting, Update: OpUpdateSetting, Delete: OpDeleteSetting},
		func() model.ModelSlice { return &AlertChannelSettingList{} })
	return view.New(b, &AlertChannelSetting{}, view.WithTitle(titleSettings))
}

// NewRuleView builds the Presenter of the rules.
func NewRuleView(caller router.Caller) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListRules, Save: OpUpsertRule, Update: OpUpdateRule, Delete: OpDeleteRule},
		func() model.ModelSlice { return &AlertRuleList{} })
	return view.New(b, &AlertRule{}, view.WithTitle(titleRules))
}

// NewAssignmentView builds the Presenter of the people to notify.
func NewAssignmentView(caller router.Caller) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListAssignments, Save: OpUpsertAssignment, Update: OpUpdateAssignment, Delete: OpDeleteAssignment},
		func() model.ModelSlice { return &AlertAssignmentList{} })
	return view.New(b, &AlertAssignment{}, view.WithTitle(titleAssignments))
}

// NewAlertView builds the read-only Presenter of the inbox. Resolving an alert is the operation resolve_alert.
func NewAlertView(caller router.Caller) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{
			Module: ModelName,
			List: OpListAlerts,
			Actions: []view.Action{
				{Op: OpResolveAlert},
				{Op: OpMarkAlertSeen},
				{Op: OpRaiseManualAlert},
			},
		},
		func() model.ModelSlice { return &AlertRecordList{} })
	return view.New(b, &AlertRecord{}, view.WithTitle("Bandeja"))
}

// NewDeliveryView builds the read-only Presenter of the delivery log.
func NewDeliveryView(caller router.Caller) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListDeliveries},
		func() model.ModelSlice { return &AlertDeliveryList{} })
	return view.New(b, &AlertDelivery{}, view.WithTitle(titleDeliveries))
}
