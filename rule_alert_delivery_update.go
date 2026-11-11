package alertmanager

import (
	"webtyp.com/crud"
)

func (next *AlertDelivery) Update(a crud.CurrentUser, tx crud.Tx, old *AlertDelivery, fields []string, m *Module) (crud.RuleAnswer, error) {
	if len(fields) != 1 || fields[0] != "seen_at" {
		return crud.RuleAnswer{}, ErrUnknownField
	}
	if old.RecipientId != a.UserID {
		return crud.RuleAnswer{}, ErrUnknownField
	}
	return crud.ApplyAndPublish(), nil
}
