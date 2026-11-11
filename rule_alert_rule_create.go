package alertmanager

import (
	"webtyp.com/crud"
)

func (p *AlertRule) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if err := m.checkRule(tx, p, nil); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
