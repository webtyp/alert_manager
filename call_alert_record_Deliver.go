package alertmanager

import (
	"webtyp.com/crud"
)

func (p *AlertRecord) Deliver(a crud.CurrentUser, m *Module, key crud.IdempotencyKey) (crud.FieldsToSave, error) {
	return nil, nil
}
