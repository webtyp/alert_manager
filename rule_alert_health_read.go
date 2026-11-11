package alertmanager

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

func (p *Health) Read(a crud.CurrentUser, filter *Health, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	h, err := m.Health(TenantArgs{TenantId: m.tenant})
	if err != nil {
		return nil, err
	}
	slice := HealthList{&h}
	return &slice, nil
}
