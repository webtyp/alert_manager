package alertmanager

import (
	"time"
	"webtyp.com/crud"
)

func (next *AlertRecord) Update(a crud.CurrentUser, tx crud.Tx, old *AlertRecord, fields []string, m *Module) (crud.RuleAnswer, error) {
	for _, f := range fields {
		if f != "status" {
			return crud.RuleAnswer{}, ErrUnknownField
		}
	}
	next.ResolvedAt = int64(time.Now().Unix())
	return crud.ApplyAndPublish(), nil
}
