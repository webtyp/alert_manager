package alertmanager

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Read responde cuántos avisos no ha visto quien llama, de un módulo (filter.SourceModule) o de todos.
// crud ya validó los argumentos, aplicó el tope de página y comprobó el permiso antes de llamarte.
func (p *UnseenCountResult) Read(a crud.CurrentUser, filter *UnseenCountResult, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	var sourceModule string
	if filter != nil {
		sourceModule = filter.SourceModule
	}
	count, err := m.UnseenCount(m.tenant, a.UserID, sourceModule)
	if err != nil {
		return nil, err
	}
	return &UnseenCountResultList{{Count: int64(count), SourceModule: sourceModule}}, nil
}
