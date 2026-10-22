package alertmanager

import (
	"webtyp.com/orm"
	"webtyp.com/router"
)

// domainError is a rule of the module that was not met; every message starts with "alert: ".
type domainError string

func (e domainError) Error() string { return string(e) }

const (
	// 404
	ErrNotFound           domainError = "alert: not found"
	ErrChannelNotFound    domainError = "alert: channel not found"
	ErrSettingNotFound    domainError = "alert: setting not found"
	ErrRuleNotFound       domainError = "alert: rule not found"
	ErrAssignmentNotFound domainError = "alert: assignment not found"
	ErrAlertNotFound      domainError = "alert: alert not found"

	// 409
	ErrChannelNameExists domainError = "alert: a channel with this name already exists"
	ErrSettingKeyExists  domainError = "alert: the channel already has a setting with this key"
	ErrRuleExists        domainError = "alert: a rule for this code and channel already exists"

	// 400
	ErrOtherTenant  domainError = "alert: this module instance serves another tenant"
	ErrNoAddress    domainError = "alert: a person to notify needs an email or a phone"
	ErrNoRecords    domainError = "alert: no records to save"
	ErrNoIds        domainError = "alert: no ids given"
	ErrUnknownField domainError = "alert: unknown field in the update"

	// The reasons recorded in a delivery or reported by Health. Never returned by an operation.
	ErrNoAssignee domainError = "alert: nobody is assigned to the scope of this alert"
	ErrNoSecrets  domainError = "alert: no secret store was given to the module"

	// Composition errors of New and Start.
	ErrNeedIDs        domainError = "alert: Deps.IDs is required"
	ErrNeedRegistry   domainError = "alert: Deps.Registry is required"
	ErrNeedTenant     domainError = "alert: Deps.TenantID is required to start"
	ErrNeedSubscriber domainError = "alert: Deps.Subscriber is required to start"
	ErrStarted        domainError = "alert: the module is already started"
)

// ValidationError wraps a model validation failure: 400.
type ValidationError struct{ Err error }

func (v ValidationError) Error() string { return v.Err.Error() }

// decodeError is a request body that could not be read: always 400.
type decodeError struct{ err error }

const msgDecode = "alert: cannot read the request: "

func (d decodeError) Error() string { return msgDecode + d.err.Error() }

// writeError answers err with its status and, always, its text. 400 = invalid input · 404 = not found ·
// 409 = conflict · 500 = anything else.
func writeError(ctx router.Context, err error) {
	ctx.WriteStatus(statusOf(err))
	ctx.Write([]byte(err.Error()))
}

func statusOf(err error) int {
	switch e := err.(type) {
	case decodeError, ValidationError:
		return 400
	case domainError:
		switch e {
		case ErrNotFound, ErrChannelNotFound, ErrSettingNotFound, ErrRuleNotFound, ErrAssignmentNotFound, ErrAlertNotFound:
			return 404
		case ErrChannelNameExists, ErrSettingKeyExists, ErrRuleExists:
			return 409
		default:
			return 400
		}
	}
	if orm.IsNotFound(err) {
		return 404
	}
	return 500
}
