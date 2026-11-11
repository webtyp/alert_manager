package alertmanager

import (
	"webtyp.com/crud"
)

func (next *AlertAssignment) Update(a crud.CurrentUser, tx crud.Tx, old *AlertAssignment, fields []string, m *Module) (crud.RuleAnswer, error) {
	if err := m.checkAssignment(tx, next, old); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
