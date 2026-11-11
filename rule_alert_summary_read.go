package alertmanager

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

func (p *ScopeSummary) Read(a crud.CurrentUser, filter *ScopeSummary, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	items, err := m.Summary(TenantArgs{TenantId: a.TenantId})
	if err != nil {
		return nil, err
	}
	slice := make(ScopeSummaryList, len(items))
	for i := range items {
		slice[i] = &items[i]
	}
	return &slice, nil
}
