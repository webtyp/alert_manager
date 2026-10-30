// Package seed carga datos de demostración a través de los propios métodos del módulo, así que cada fila se valida como una real.
package seed

import (
	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/fmt"
)

// Nombres y códigos que usa la demostración. DemoKind es el tipo de controlador que la demostración registra; la demo web y las pruebas construyen un controlador de este tipo.
const (
	DemoKind    = "demo"
	ChannelName = "demo-channel"
	AlertCode   = "stock.below_minimum"
	ScopeName   = "pharmacy"
	senderKey   = "sender"
	senderValue = "avisos@example.com"
)

// Data es lo que Load creó, para las demostraciones que construyen sobre ello.
type Data struct {
	Channel    alertmanager.AlertChannel
	Setting    alertmanager.AlertChannelSetting
	Rule       alertmanager.AlertRule
	Assignment alertmanager.AlertAssignment
}

// Load crea un canal de tipo DemoKind con una configuración pública, una regla que envía AlertCode a través de él, y una persona
// asignada al área ScopeName.
//
//	Ejemplo: `datos, err := seed.Load(modulo, "tenant_1")`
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
