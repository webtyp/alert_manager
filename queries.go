package alertmanager

import (
	"slices"

	"webtyp.com/msgtype"
	"webtyp.com/orm"
	"webtyp.com/time"
)

// defaultAlertLimit is how many alerts or deliveries a list returns when the caller gives no limit.
const defaultAlertLimit = 100

// compareText orders two strings by byte order.
func compareText(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// ListChannels returns the channels of the tenant ordered by name.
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

// ListSettings returns the settings of the tenant, of one channel when ChannelId is given, ordered by key.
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

// ListRules returns the rules of the tenant ordered by code, then channel.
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

// ListAssignments returns the people to notify of the tenant, of one scope when Scope is given, ordered by scope, then name.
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

// ListAlerts returns the alerts of the tenant newest first, of one scope when Scope is given, only the open ones when
// OpenOnly. Limit 0 = defaultAlertLimit.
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

// ResolveAlert marks an alert as handled. Resolving an already resolved alert keeps its first resolution time.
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

// ListDeliveries returns the delivery attempts of the tenant newest first, of one alert when AlertId is given, only the
// failed ones when FailedOnly. Limit 0 = defaultAlertLimit.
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

// Summary counts the open alerts of the tenant by scope and level, without any text: what the administrator sees. Scopes
// are ordered by name; a scope with no open alert is absent.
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

// Health reports what the automations of the tenant cannot do: the configuration problem of the last Reload and the last
// failure of the pipeline (both "" when all is well), the number of open alerts and of failed deliveries. It is how a
// missing channel is shown instead of an alert getting lost.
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

// maxCount is the limit Health asks the lists for: more than any inbox holds.
const maxCount = 1000000
