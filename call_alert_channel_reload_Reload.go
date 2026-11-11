package alertmanager

import (
	"webtyp.com/crud"
)

// Estados de una recarga de canales.
const (
	ReloadPending = "pending"
	ReloadDone    = "done"
)

// Reload vuelve a cargar los canales y reglas del inquilino y comprueba cada regla; si hay un problema de configuración lo devuelve y
// el registro conserva su estado pendiente.
//
//	Ejemplo: se ejecuta sola al crear un alert_channel_reload.
func (p *AlertChannelReload) Reload(a crud.CurrentUser, m *Module, key crud.IdempotencyKey) (crud.FieldsToSave, error) {
	if err := m.Reload(m.tenant); err != nil {
		return nil, err
	}
	p.Status = ReloadDone
	return crud.Fields("status"), nil
}
