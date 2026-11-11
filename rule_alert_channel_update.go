package alertmanager

import (
	"webtyp.com/crud"
)

func (next *AlertChannel) Update(a crud.CurrentUser, tx crud.Tx, old *AlertChannel, fields []string, m *Module) (crud.RuleAnswer, error) {
	if err := m.checkChannel(tx, next, old); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
