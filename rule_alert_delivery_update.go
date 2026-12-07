package alertmanager

import (
	"webtyp.com/crud"
	"webtyp.com/time"
)

// Update de un envío: solo su destinatario lo marca como visto (seen_at); la hora la pone el servidor.
func (next *AlertDelivery) Update(a crud.CurrentUser, tx crud.Tx, old *AlertDelivery, fields []string, m *Module) (crud.RuleAnswer, error) {
	if len(fields) != 1 || fields[0] != AlertDelivery_.SeenAt {
		return crud.RuleAnswer{}, ErrUnknownField
	}
	if old.RecipientId != a.UserID {
		return crud.RuleAnswer{}, ErrUnknownField
	}
	next.SeenAt = int64(time.NowUnix())
	return crud.ApplyAndPublish(), nil
}
