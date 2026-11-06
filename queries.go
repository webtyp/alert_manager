package alertmanager

import (
	"slices"

	"webtyp.com/msgtype"
	"webtyp.com/orm"
	"webtyp.com/time"
)

// defaultAlertLimit es la cantidad de avisos o envíos que una lista devuelve cuando el invocador no indica límite.
const defaultAlertLimit = 100

// compareText ordena dos cadenas por orden de bytes.
func compareText(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// ListChannels devuelve los canales del inquilino ordenados por nombre.
//
//	Ejemplo: `canales, err := modulo.ListChannels(args)`
func (m *Module) ListChannels(a ListChannelsArgs) ([]AlertChannel, error) {
	var proxy AlertChannel
	list, err := ReadAllAlertChannel(m.db.Query(&proxy).Where(AlertChannel_.TenantId).Eq(a.TenantId))
	if err != nil {
		return nil, err
	}
	out := make([]AlertChannel, len(list))
	for i, c := range list {
		out[i] = *c
	}
	slices.SortFunc(out, func(x, y AlertChannel) int { return compareText(x.Name, y.Name) })
	return out, nil
}

// ListSettings devuelve las configuraciones del inquilino, de un canal cuando se proporciona ChannelId, ordenadas por clave.
//
//	Ejemplo: `ajustes, err := modulo.ListSettings(args)`
func (m *Module) ListSettings(a ListSettingsArgs) ([]AlertChannelSetting, error) {
	var proxy AlertChannelSetting
	qb := m.db.Query(&proxy).Where(AlertChannelSetting_.TenantId).Eq(a.TenantId)
	if a.ChannelId != "" {
		qb = qb.Where(AlertChannelSetting_.ChannelId).Eq(a.ChannelId)
	}
	list, err := ReadAllAlertChannelSetting(qb)
	if err != nil {
		return nil, err
	}
	out := make([]AlertChannelSetting, len(list))
	for i, s := range list {
		out[i] = *s
	}
	slices.SortFunc(out, func(x, y AlertChannelSetting) int { return compareText(x.Key, y.Key) })
	return out, nil
}

// ListRules devuelve las reglas del inquilino ordenadas por código, luego por canal.
//
//	Ejemplo: `reglas, err := modulo.ListRules(args)`
func (m *Module) ListRules(a ListRulesArgs) ([]AlertRule, error) {
	var proxy AlertRule
	list, err := ReadAllAlertRule(m.db.Query(&proxy).Where(AlertRule_.TenantId).Eq(a.TenantId))
	if err != nil {
		return nil, err
	}
	out := make([]AlertRule, len(list))
	for i, r := range list {
		out[i] = *r
	}
	slices.SortFunc(out, func(x, y AlertRule) int {
		if c := compareText(x.Code, y.Code); c != 0 {
			return c
		}
		return compareText(x.ChannelName, y.ChannelName)
	})
	return out, nil
}

// ListAssignments devuelve los responsables a notificar del inquilino, de un área cuando se da Scope, ordenados por área, luego por nombre.
//
//	Ejemplo: `asignaciones, err := modulo.ListAssignments(args)`
func (m *Module) ListAssignments(a ListAssignmentsArgs) ([]AlertAssignment, error) {
	var proxy AlertAssignment
	qb := m.db.Query(&proxy).Where(AlertAssignment_.TenantId).Eq(a.TenantId)
	if a.Scope != "" {
		qb = qb.Where(AlertAssignment_.Scope).Eq(a.Scope)
	}
	list, err := ReadAllAlertAssignment(qb)
	if err != nil {
		return nil, err
	}
	out := make([]AlertAssignment, len(list))
	for i, p := range list {
		out[i] = *p
	}
	slices.SortFunc(out, func(x, y AlertAssignment) int {
		if c := compareText(x.Scope, y.Scope); c != 0 {
			return c
		}
		return compareText(x.Name, y.Name)
	})
	return out, nil
}

// ListAlerts devuelve los avisos del inquilino más nuevos primero, de un área cuando se da Scope, solo los abiertos cuando
// OpenOnly. Límite 0 = defaultAlertLimit.
//
//	Ejemplo: `avisos, err := modulo.ListAlerts(args)`
func (m *Module) ListAlerts(a ListAlertsArgs) ([]AlertRecord, error) {
	var proxy AlertRecord
	qb := m.db.Query(&proxy).Where(AlertRecord_.TenantId).Eq(a.TenantId)
	if a.Scope != "" {
		qb = qb.Where(AlertRecord_.Scope).Eq(a.Scope)
	}
	list, err := ReadAllAlertRecord(qb)
	if err != nil {
		return nil, err
	}
	var out []AlertRecord
	for _, r := range list {
		if a.OpenOnly && r.ResolvedAt != 0 {
			continue
		}
		out = append(out, *r)
	}
	slices.Reverse(out) // the store returns insertion order: reversed, it is the tie-break of alerts written in the same second
	slices.SortStableFunc(out, func(x, y AlertRecord) int {
		switch {
		case x.CreatedAt > y.CreatedAt:
			return -1
		case x.CreatedAt < y.CreatedAt:
			return 1
		}
		return 0
	})
	return limitOf(out, a.Limit), nil
}

// ResolveAlert marca un aviso como gestionado. Resolver un aviso ya resuelto mantiene su primera fecha de resolución.
//
//	Ejemplo: `registro, err := modulo.ResolveAlert(tenant_id, id)`
func (m *Module) ResolveAlert(tenantId, id string) (AlertRecord, error) {
	var proxy AlertRecord
	qb := m.db.Query(&proxy).Where(AlertRecord_.Id).Eq(id).Where(AlertRecord_.TenantId).Eq(tenantId)
	got, err := ReadOneAlertRecord(qb, &proxy)
	if orm.IsNotFound(err) {
		return AlertRecord{}, ErrAlertNotFound
	}
	if err != nil {
		return AlertRecord{}, err
	}
	rec := *got
	if rec.ResolvedAt != 0 {
		return rec, nil
	}
	rec.ResolvedAt = int64(time.NowUnix())
	if err := m.db.Update(&rec, orm.Eq(AlertRecord_.Id, rec.Id), orm.Eq(AlertRecord_.TenantId, rec.TenantId)); err != nil {
		return AlertRecord{}, err
	}
	return rec, nil
}

// ListDeliveries devuelve los intentos de entrega del inquilino más nuevos primero, de un aviso cuando se da AlertId, solo los
// fallidos cuando FailedOnly. Límite 0 = defaultAlertLimit.
//
//	Ejemplo: `entregas, err := modulo.ListDeliveries(args)`
func (m *Module) ListDeliveries(a ListDeliveriesArgs) ([]AlertDelivery, error) {
	var proxy AlertDelivery
	qb := m.db.Query(&proxy).Where(AlertDelivery_.TenantId).Eq(a.TenantId)
	if a.AlertId != "" {
		qb = qb.Where(AlertDelivery_.AlertId).Eq(a.AlertId)
	}
	list, err := ReadAllAlertDelivery(qb)
	if err != nil {
		return nil, err
	}
	var out []AlertDelivery
	for _, d := range list {
		if a.FailedOnly && d.Ok {
			continue
		}
		out = append(out, *d)
	}
	slices.Reverse(out)
	slices.SortStableFunc(out, func(x, y AlertDelivery) int {
		switch {
		case x.CreatedAt > y.CreatedAt:
			return -1
		case x.CreatedAt < y.CreatedAt:
			return 1
		}
		return 0
	})
	return limitOf(out, a.Limit), nil
}

func limitOf[T any](list []T, limit int64) []T {
	n := int(limit)
	if n <= 0 {
		n = defaultAlertLimit
	}
	if len(list) > n {
		return list[:n]
	}
	return list
}

// Summary cuenta los avisos abiertos del inquilino por área y nivel, sin ningún texto: lo que ve el administrador. Las áreas
// se ordenan por nombre; un área sin avisos abiertos está ausente.
//
//	Ejemplo: `resumen, err := modulo.Summary(args)`
func (m *Module) Summary(a TenantArgs) ([]ScopeSummary, error) {
	var proxy AlertRecord
	list, err := ReadAllAlertRecord(m.db.Query(&proxy).Where(AlertRecord_.TenantId).Eq(a.TenantId))
	if err != nil {
		return nil, err
	}
	var out []ScopeSummary
	for _, r := range list {
		if r.ResolvedAt != 0 {
			continue
		}
		idx := slices.IndexFunc(out, func(s ScopeSummary) bool { return s.Scope == r.Scope })
		if idx < 0 {
			out = append(out, ScopeSummary{Scope: r.Scope})
			idx = len(out) - 1
		}
		switch msgtype.Type(r.Level) {
		case msgtype.Error:
			out[idx].Errors++
		case msgtype.Warning:
			out[idx].Warnings++
		default:
			out[idx].Infos++
		}
	}
	slices.SortFunc(out, func(x, y ScopeSummary) int { return compareText(x.Scope, y.Scope) })
	return out, nil
}

// Health reporta lo que las automatizaciones del inquilino no pueden hacer: el problema de configuración del último Reload y el último
// fallo de la tubería (ambos "" cuando todo está bien), la cantidad de avisos abiertos y de entregas fallidas. Es cómo se
// muestra un canal faltante en lugar de perder un aviso.
//
//	Ejemplo: `salud, err := modulo.Health(args)`
func (m *Module) Health(a TenantArgs) (Health, error) {
	open, err := m.ListAlerts(ListAlertsArgs{TenantId: a.TenantId, OpenOnly: true, Limit: maxCount})
	if err != nil {
		return Health{}, err
	}
	failed, err := m.ListDeliveries(ListDeliveriesArgs{TenantId: a.TenantId, FailedOnly: true, Limit: maxCount})
	if err != nil {
		return Health{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return Health{ConfigError: m.configErr, RuntimeError: m.runtimeErr, OpenAlerts: int64(len(open)), FailedDeliveries: int64(len(failed))}, nil
}

// maxCount es el límite que Health pide a las listas: más de lo que alberga cualquier bandeja.
const maxCount = 1000000

// listChannelsView devuelve los canales del inquilino paginados para la vista.
func (m *Module) listChannelsView(search, after string, limit int64) ([]AlertChannel, error) {
	var proxy AlertChannel
	qb := m.db.Query(&proxy).Where(AlertChannel_.TenantId).Eq(m.tenant)
	if search != "" {
		qb = qb.Where(AlertChannel_.Name).Like("%" + search + "%")
	}
	if after != "" {
		qb = qb.Where(AlertChannel_.Id).Gt(after)
	}
	qb = qb.OrderBy(AlertChannel_.Id).Asc().Limit(int(limit))
	list, err := ReadAllAlertChannel(qb)
	if err != nil {
		return nil, err
	}
	out := make([]AlertChannel, len(list))
	for i, c := range list {
		out[i] = *c
	}
	return out, nil
}

// listSettingsView devuelve las configuraciones del inquilino paginadas para la vista.
func (m *Module) listSettingsView(search, after string, limit int64) ([]AlertChannelSetting, error) {
	var proxy AlertChannelSetting
	qb := m.db.Query(&proxy).Where(AlertChannelSetting_.TenantId).Eq(m.tenant)
	if search != "" {
		qb = qb.Where(AlertChannelSetting_.Key).Like("%" + search + "%")
	}
	if after != "" {
		qb = qb.Where(AlertChannelSetting_.Id).Gt(after)
	}
	qb = qb.OrderBy(AlertChannelSetting_.Id).Asc().Limit(int(limit))
	list, err := ReadAllAlertChannelSetting(qb)
	if err != nil {
		return nil, err
	}
	out := make([]AlertChannelSetting, len(list))
	for i, s := range list {
		out[i] = *s
	}
	return out, nil
}

// listRulesView devuelve las reglas del inquilino paginadas para la vista.
func (m *Module) listRulesView(search, after string, limit int64) ([]AlertRule, error) {
	var proxy AlertRule
	qb := m.db.Query(&proxy).Where(AlertRule_.TenantId).Eq(m.tenant)
	if search != "" {
		qb = qb.Where(AlertRule_.Code).Like("%" + search + "%")
	}
	if after != "" {
		qb = qb.Where(AlertRule_.Id).Gt(after)
	}
	qb = qb.OrderBy(AlertRule_.Id).Asc().Limit(int(limit))
	list, err := ReadAllAlertRule(qb)
	if err != nil {
		return nil, err
	}
	out := make([]AlertRule, len(list))
	for i, r := range list {
		out[i] = *r
	}
	return out, nil
}

// listAssignmentsView devuelve las asignaciones del inquilino paginadas para la vista.
func (m *Module) listAssignmentsView(search, after string, limit int64) ([]AlertAssignment, error) {
	var proxy AlertAssignment
	qb := m.db.Query(&proxy).Where(AlertAssignment_.TenantId).Eq(m.tenant)
	if search != "" {
		qb = qb.Where(AlertAssignment_.Name).Like("%" + search + "%")
	}
	if after != "" {
		qb = qb.Where(AlertAssignment_.Id).Gt(after)
	}
	qb = qb.OrderBy(AlertAssignment_.Id).Asc().Limit(int(limit))
	list, err := ReadAllAlertAssignment(qb)
	if err != nil {
		return nil, err
	}
	out := make([]AlertAssignment, len(list))
	for i, a := range list {
		out[i] = *a
	}
	return out, nil
}

// listAlertsView devuelve los avisos del inquilino paginados para la vista.
func (m *Module) listAlertsView(search, after string, limit int64) ([]AlertRecord, error) {
	var proxy AlertRecord
	qb := m.db.Query(&proxy).Where(AlertRecord_.TenantId).Eq(m.tenant)
	if search != "" {
		qb = qb.Where(AlertRecord_.Subject).Like("%" + search + "%")
	}
	if after != "" {
		qb = qb.Where(AlertRecord_.Id).Gt(after)
	}
	qb = qb.OrderBy(AlertRecord_.Id).Asc().Limit(int(limit))
	list, err := ReadAllAlertRecord(qb)
	if err != nil {
		return nil, err
	}
	out := make([]AlertRecord, len(list))
	for i, r := range list {
		out[i] = *r
	}
	return out, nil
}

// listDeliveriesView devuelve los entregas del inquilino paginados para la vista.
func (m *Module) listDeliveriesView(search, after string, limit int64) ([]AlertDelivery, error) {
	var proxy AlertDelivery
	qb := m.db.Query(&proxy).Where(AlertDelivery_.TenantId).Eq(m.tenant)
	if search != "" {
		qb = qb.Where(AlertDelivery_.RecipientName).Like("%" + search + "%")
	}
	if after != "" {
		qb = qb.Where(AlertDelivery_.Id).Gt(after)
	}
	qb = qb.OrderBy(AlertDelivery_.Id).Asc().Limit(int(limit))
	list, err := ReadAllAlertDelivery(qb)
	if err != nil {
		return nil, err
	}
	out := make([]AlertDelivery, len(list))
	for i, d := range list {
		out[i] = *d
	}
	return out, nil
}
