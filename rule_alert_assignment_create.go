package alertmanager

import (
	"webtyp.com/crud"
)

func (p *AlertAssignment) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if err := m.checkAssignment(tx, p, nil); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
