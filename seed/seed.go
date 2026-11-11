// Package seed carga datos de demostración a través de los propios métodos del módulo, así que cada fila se valida como una real.
package seed

import (
	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/router"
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
// asignada al área ScopeName, por las mismas operaciones que usa la app (el inquilino sale del módulo, tenantID se conserva por compatibilidad).
//
//	Ejemplo: `datos, err := seed.Load(modulo, "tenant_1")`
func Load(m *alertmanager.Module, tenantID string) (Data, error) {
	var data Data
	caller := crud.LoopbackActingAs(nil, "seed", m)
	create := func(entity string, rec model.Model, out model.Model) error {
		var callErr error
		caller.Call(router.Operation{Module: alertmanager.ModelName, Entity: entity, Action: model.Create},
			&crud.CreateArgs{Records: []model.Model{rec}}, out, func(err error) { callErr = err })
		return callErr
	}
	if err := create((&alertmanager.AlertChannel{}).ModelName(), &alertmanager.AlertChannel{Name: ChannelName, Kind: DemoKind, Enabled: true}, &data.Channel); err != nil {
		return data, fmt.Err("seed: channel", err)
	}
	if err := create((&alertmanager.AlertChannelSetting{}).ModelName(), &alertmanager.AlertChannelSetting{ChannelId: data.Channel.Id, Key: senderKey, Value: senderValue}, &data.Setting); err != nil {
		return data, fmt.Err("seed: setting", err)
	}
	if err := create((&alertmanager.AlertRule{}).ModelName(), &alertmanager.AlertRule{Code: AlertCode, ChannelName: ChannelName, Enabled: true}, &data.Rule); err != nil {
		return data, fmt.Err("seed: rule", err)
	}
	if err := create((&alertmanager.AlertAssignment{}).ModelName(), &alertmanager.AlertAssignment{Scope: ScopeName, Name: "Ana Pérez", Email: "ana@example.com", IsActive: true}, &data.Assignment); err != nil {
		return data, fmt.Err("seed: assignment", err)
	}
	return data, nil
}
