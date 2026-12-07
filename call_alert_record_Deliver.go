package alertmanager

import (
	"webtyp.com/crud"
)

// Deliver entrega el aviso manual a las personas activas de su área; no cambia ningún campo del aviso.
//
//	Ejemplo: se ejecuta sola, en segundo plano, al crear un alert_record.
func (p *AlertRecord) Deliver(a crud.CurrentUser, m *Module, key crud.IdempotencyKey) (crud.FieldsToSave, error) {
	return nil, m.deliver(*p)
}
