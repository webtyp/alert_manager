package alertmanager

import (
	"webtyp.com/crud"
)

func (next *AlertChannelSetting) Update(a crud.CurrentUser, tx crud.Tx, old *AlertChannelSetting, fields []string, m *Module) (crud.RuleAnswer, error) {
	if err := m.checkSetting(tx, next, old); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
