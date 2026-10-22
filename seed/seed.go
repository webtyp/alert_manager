// Package seed loads demo data through the module's own methods, so every row is validated like a real one.
package seed

import (
	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/fmt"
)

// Names and codes the demo uses. DemoKind is the driver kind the demo registers; the web demo and the tests build a driver of it.
const (
	DemoKind    = "demo"
	ChannelName = "demo-channel"
	AlertCode   = "stock.below_minimum"
	ScopeName   = "pharmacy"
	senderKey   = "sender"
	senderValue = "avisos@example.com"
)

// Data is what Load created, for the demos that build on it.
type Data struct {
	Channel    alertmanager.AlertChannel
	Setting    alertmanager.AlertChannelSetting
	Rule       alertmanager.AlertRule
	Assignment alertmanager.AlertAssignment
}

// Load creates one channel of kind DemoKind with one public setting, a rule that sends AlertCode through it, and one person
// assigned to the scope ScopeName.
func Load(m *alertmanager.Module, tenantID string) (Data, error) {
	var data Data
	var err error
	if data.Channel, err = m.CreateChannel(alertmanager.AlertChannel{TenantId: tenantID, Name: ChannelName, Kind: DemoKind, Enabled: true}); err != nil {
		return data, fmt.Err("seed: CreateChannel", err)
	}
	if data.Setting, err = m.CreateSetting(alertmanager.AlertChannelSetting{TenantId: tenantID, ChannelId: data.Channel.Id, Key: senderKey, Value: senderValue}); err != nil {
		return data, fmt.Err("seed: CreateSetting", err)
	}
	if data.Rule, err = m.CreateRule(alertmanager.AlertRule{TenantId: tenantID, Code: AlertCode, ChannelName: ChannelName, Enabled: true}); err != nil {
		return data, fmt.Err("seed: CreateRule", err)
	}
	if data.Assignment, err = m.CreateAssignment(alertmanager.AlertAssignment{TenantId: tenantID, Scope: ScopeName, Name: "Ana Pérez", Email: "ana@example.com", IsActive: true}); err != nil {
		return data, fmt.Err("seed: CreateAssignment", err)
	}
	return data, nil
}
