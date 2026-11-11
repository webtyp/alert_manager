package alertmanager

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

func (p *UnseenCountResult) Read(a crud.CurrentUser, filter *UnseenCountResult, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	return nil, nil // to fix logic if UnseenCount filter exists
}
