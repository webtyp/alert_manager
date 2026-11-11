package alertmanager

import (
	"webtyp.com/crud"
)

func (p *AlertChannelSetting) Delete(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	return crud.ApplyAndPublish(), nil
}
