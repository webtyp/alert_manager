package alertmanager

import (
	"webtyp.com/model"
)

const (
	ErrNotFound           model.NotFound = "alert: not found"
	ErrChannelNotFound    model.NotFound = "alert: channel not found"
	ErrSettingNotFound    model.NotFound = "alert: setting not found"
	ErrRuleNotFound       model.NotFound = "alert: rule not found"
	ErrAssignmentNotFound model.NotFound = "alert: assignment not found"
	ErrAlertNotFound      model.NotFound = "alert: alert not found"

	ErrChannelNameExists model.Conflict = "alert: a channel with this name already exists"
	ErrSettingKeyExists  model.Conflict = "alert: the channel already has a setting with this key"
	ErrRuleExists        model.Conflict = "alert: a rule for this code and channel already exists"

	ErrOtherTenant  model.Invalid = "alert: this module instance serves another tenant"
	ErrNoAddress    model.Invalid = "alert: a person to notify needs an email or a phone"
	ErrNoRecords    model.Invalid = "alert: no records to save"
	ErrNoIds        model.Invalid = "alert: no ids given"
	ErrUnknownField model.Invalid = "alert: unknown field in the update"

	ErrCannotRead model.Invalid = "alert_manager: cannot read the request"

	ErrNoAssignee model.Invalid = "alert: nobody is assigned to the scope of this alert"
	ErrNoSecrets  model.Invalid = "alert: no secret store was given to the module"

	ErrNeedIDs        model.Invalid = "alert: Deps.IDs is required"
	ErrNeedRegistry   model.Invalid = "alert: Deps.Registry is required"
	ErrNeedTenant     model.Invalid = "alert: Deps.TenantID is required to start"
	ErrNeedSubscriber model.Invalid = "alert: Deps.Subscriber is required to start"
	ErrStarted        model.Invalid = "alert: the module is already started"
)
