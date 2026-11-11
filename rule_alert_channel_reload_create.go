package alertmanager

import (
	"webtyp.com/crud"
)

func (p *AlertChannelReload) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	p.Status = ReloadPending
	p.ActorId = a.UserID
	return crud.ApplyAndPublish(AlertChannelReloadReload{}), nil
}
