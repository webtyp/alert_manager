package alertmanager

import (
	"webtyp.com/model"
)

const (
	ErrChannelNameExists model.Conflict = "another channel already uses this name"
	ErrSettingKeyExists  model.Conflict = "that key is already set on this channel"
	ErrRuleExists        model.Conflict = "a rule already sends this code through that channel"

	ErrOtherTenant  model.Invalid = "this alert module serves another tenant"
	ErrNoAddress    model.Invalid = "a person to notify needs an email or a phone"
	ErrUnknownField model.Invalid = "that field of the alert cannot be changed here"

	ErrNoAssignee model.Invalid = "nobody is assigned to the area of this alert"
	ErrNoSecrets  model.Invalid = "no secret store was given for the channels"

	ErrNeedIDs        model.Invalid = "an id generator is missing (Deps.IDs)"
	ErrNeedRegistry   model.Invalid = "the channel registry is missing (Deps.Registry)"
	ErrNeedTenant     model.Invalid = "say which tenant the alerts belong to (Deps.TenantID)"
	ErrNeedSubscriber model.Invalid = "starting needs a source of alerts (Deps.Subscriber)"
	ErrStarted        model.Invalid = "alerts are being handled already"
)
