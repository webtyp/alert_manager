package alertmanager

import (
	"webtyp.com/crud"
	"webtyp.com/time"
)

// Update de un aviso: lo único que se cambia es resolverlo (resolved_at); la hora la pone el servidor.
func (next *AlertRecord) Update(a crud.CurrentUser, tx crud.Tx, old *AlertRecord, fields []string, m *Module) (crud.RuleAnswer, error) {
	if len(fields) != 1 || fields[0] != AlertRecord_.ResolvedAt {
		return crud.RuleAnswer{}, ErrUnknownField
	}
	next.ResolvedAt = int64(time.NowUnix())
	return crud.ApplyAndPublish(), nil
}
