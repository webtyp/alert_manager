package alertmanager

import (
	"webtyp.com/crud"
)

func (next *AlertRule) Update(a crud.CurrentUser, tx crud.Tx, old *AlertRule, fields []string, m *Module) (crud.RuleAnswer, error) {
	if err := m.checkRule(tx, next, old); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
