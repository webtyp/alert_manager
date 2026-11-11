package alertmanager

import (
	"webtyp.com/crud"
)

func (p *AlertChannel) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if err := m.checkChannel(tx, p, nil); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
