package alertmanager

import (
	"webtyp.com/crud"
)

func (p *AlertChannelReload) Reload(a crud.CurrentUser, m *Module, key crud.IdempotencyKey) (crud.FieldsToSave, error) {
	return nil, nil
}
