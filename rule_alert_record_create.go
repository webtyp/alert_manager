package alertmanager

import (
	"webtyp.com/crud"
)

func (p *AlertRecord) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	p.Code = "manual_alert"
	p.CreatedBy = a.UserID
	return crud.ApplyAndPublish(AlertRecordDeliver{}), nil
}
