package alertmanager

import (
	"sync"

	"webtyp.com/events"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/notify"
	"webtyp.com/orm"
	"webtyp.com/time"
)

// Deps are what the module needs from the application that composes it.
type Deps struct {
	IDs        model.IDGenerator     // required: the module never builds a generator
	Registry   *notify.Registry      // required: the app registers its drivers on it; the module loads the stored channels into it and delivers through it
	Secrets    notify.SecretResolver // optional: reads a secret by name from the destination's secret store; nil = no channel can read a secret
	Subscriber events.Subscriber     // optional: where alerts come from; nil = Start is not available and alerts are handled only by Handle
	TenantID   string                // required by Start: the tenant whose channels, rules and people this module instance serves
}

// Module stores the alerts of ONE tenant per instance (Deps.TenantID) and delivers them through the channels that tenant
// configured. The CRUD operations take the tenant as an argument like every module's; the pipeline, which has no caller, uses Deps.TenantID.
type Module struct {
	db      *orm.DB
	ids     model.IDGenerator
	reg     *notify.Registry
	secrets notify.SecretResolver
	sub     events.Subscriber
	tenant  string

	mu         sync.Mutex
	started    events.Subscription
	configErr  string // what the last Reload found wrong; "" = all well
	runtimeErr string // the last failure of the pipeline itself (an alert that could not be stored, a foreign payload)
}

func New(db *orm.DB, deps Deps) (*Module, error) {
	if deps.IDs == nil {
		return nil, ErrNeedIDs
	}
	if deps.Registry == nil {
		return nil, ErrNeedRegistry
	}
	secrets := deps.Secrets
	if secrets == nil {
		secrets = noSecrets{}
	}
	return &Module{db: db, ids: deps.IDs, reg: deps.Registry, secrets: secrets, sub: deps.Subscriber, tenant: deps.TenantID}, nil
}

func (m *Module) ModelName() string { return ModelName }

// noSecrets is the resolver used when the app gave none: every secret is missing, and the driver reports it.
type noSecrets struct{}

func (noSecrets) Secret(string) (string, error) { return "", ErrNoSecrets }

// ---- start, stop, reload ----

// Start loads the stored channels and rules of Deps.TenantID, checks them, and begins to handle every alert raised on
// notify.TopicAlert. The returned error is the configuration problem found (see Reload); it does not stop the pipeline:
// alerts are stored in the inbox and delivered through the channels that work, and Health keeps showing the problem.
// A second Start returns ErrStarted.
func (m *Module) Start() error {
	if m.sub == nil {
		return ErrNeedSubscriber
	}
	if m.tenant == "" {
		return ErrNeedTenant
	}
	m.mu.Lock()
	if m.started != nil {
		m.mu.Unlock()
		return ErrStarted
	}
	subscription, err := notify.Subscribe(m.sub, m.Handle, m.setRuntimeErr)
	if err != nil {
		m.mu.Unlock()
		return err
	}
	m.started = subscription
	m.mu.Unlock()
	return m.Reload(m.tenant)
}

// Stop ends the delivery of alerts to the module. It does nothing if the module is not started.
func (m *Module) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.started != nil {
		m.started.Cancel()
		m.started = nil
	}
}

// Reload rebuilds the channel set of the registry from the stored channels of the tenant and checks every enabled rule against
// it. Call it after every change to channels, settings or rules. A channel that fails to build does not stop the others.
// The returned error (also kept for Health) lists every problem: channels that did not build and rules naming a channel
// that is disabled, failed or missing. Nil means every automation can reach its channels.
func (m *Module) Reload(tenantId string) error {
	if m.tenant != "" && tenantId != m.tenant {
		return ErrOtherTenant
	}
	configs, err := m.channelConfigs(tenantId)
	if err != nil {
		return m.setConfigErr(err)
	}
	loadErr := m.reg.Load(configs, m.secrets)
	autos, err := m.automations(tenantId)
	if err != nil {
		return m.setConfigErr(err)
	}
	validateErr := m.reg.Validate(autos)
	switch {
	case loadErr != nil && validateErr != nil:
		return m.setConfigErr(notify.Error(loadErr.Error() + "\n" + validateErr.Error()))
	case loadErr != nil:
		return m.setConfigErr(loadErr)
	case validateErr != nil:
		return m.setConfigErr(validateErr)
	}
	return m.setConfigErr(nil)
}

func (m *Module) setConfigErr(err error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err == nil {
		m.configErr = ""
		return nil
	}
	m.configErr = err.Error()
	return err
}

func (m *Module) setRuntimeErr(err error) {
	m.mu.Lock()
	m.runtimeErr = err.Error()
	m.mu.Unlock()
}

// channelConfigs builds a notify.Config per enabled channel of the tenant, with its settings split into public and secret.
func (m *Module) channelConfigs(tenantId string) ([]notify.Config, error) {
	channels, err := m.ListChannels(ListChannelsArgs{TenantId: tenantId})
	if err != nil {
		return nil, err
	}
	settings, err := m.ListSettings(ListSettingsArgs{TenantId: tenantId})
	if err != nil {
		return nil, err
	}
	var configs []notify.Config
	for _, c := range channels {
		cfg := notify.Config{Name: c.Name, Kind: c.Kind, Enabled: c.Enabled}
		for _, s := range settings {
			if s.ChannelId != c.Id {
				continue
			}
			pair := notify.Setting{Key: s.Key, Value: s.Value}
			if s.IsSecret {
				cfg.Secrets = append(cfg.Secrets, pair)
			} else {
				cfg.Settings = append(cfg.Settings, pair)
			}
		}
		configs = append(configs, cfg)
	}
	return configs, nil
}

// automations groups the enabled rules of the tenant by alert code: one notify.Automation per code.
func (m *Module) automations(tenantId string) ([]notify.Automation, error) {
	rules, err := m.ListRules(ListRulesArgs{TenantId: tenantId})
	if err != nil {
		return nil, err
	}
	var autos []notify.Automation
	for _, r := range rules {
		if !r.Enabled {
			continue
		}
		found := false
		for i := range autos {
			if autos[i].Code == r.Code {
				autos[i].Channels = append(autos[i].Channels, r.ChannelName)
				found = true
				break
			}
		}
		if !found {
			autos = append(autos, notify.Automation{Code: r.Code, Channels: []string{r.ChannelName}})
		}
	}
	return autos, nil
}

// ---- the pipeline ----

// Handle stores one alert in the inbox and delivers it, through the channels of its rules, to every active person assigned
// to its scope. Every attempt, successful or not, is recorded as an AlertDelivery. Nothing is dropped silently: an alert
// that nobody can receive leaves a delivery with the reason (ErrNoAssignee) and Health counts it as failed. Start subscribes
// Handle to notify.TopicAlert; an app that does not use events can call it directly. A failure of the pipeline itself
// (the alert could not be stored) is kept for Health.
func (m *Module) Handle(a notify.Alert) {
	tenantId := m.tenant
	now := int64(time.NowUnix())
	rec := AlertRecord{
		Id:           m.ids.NewID(),
		TenantId:     tenantId,
		Code:         a.Code,
		Scope:        a.Scope,
		Level:        int64(a.Level),
		Subject:      a.Subject,
		Body:         a.Body,
		SourceModule: a.Source.Type,
		SourceId:     a.Source.ID,
		CreatedAt:    now,
	}
	if err := m.db.Create(&rec); err != nil {
		m.setRuntimeErr(err)
		return
	}
	channels, err := m.channelsFor(tenantId, a.Code)
	if err != nil {
		m.setRuntimeErr(err)
		return
	}
	if len(channels) == 0 {
		return // no rule for this code: the alert lives in the inbox only
	}
	people, err := m.assigneesOf(tenantId, a.Scope)
	if err != nil {
		m.setRuntimeErr(err)
		return
	}
	if len(people) == 0 {
		m.recordDelivery(rec, AlertAssignment{}, "", ErrNoAssignee)
		return
	}
	for _, p := range people {
		to := notify.Recipient{ID: p.RecipientId, Name: p.Name, Email: p.Email, Phone: p.Phone}
		for _, r := range m.reg.Deliver(a, to, channels) {
			m.recordDelivery(rec, p, r.Channel, r.Err)
		}
	}
}

func (m *Module) recordDelivery(rec AlertRecord, p AlertAssignment, channel string, cause error) {
	d := AlertDelivery{
		Id: m.ids.NewID(), TenantId: rec.TenantId, AlertId: rec.Id, RecipientId: p.RecipientId, RecipientName: p.Name,
		Channel: channel, Ok: cause == nil, CreatedAt: int64(time.NowUnix()),
	}
	if cause != nil {
		d.Failure = cause.Error()
	}
	if err := m.db.Create(&d); err != nil {
		m.setRuntimeErr(fmt.Err("alert: a delivery could not be recorded:", err))
	}
}

// channelsFor returns the channel names of the enabled rules of one alert code.
func (m *Module) channelsFor(tenantId, code string) ([]string, error) {
	autos, err := m.automations(tenantId)
	if err != nil {
		return nil, err
	}
	for _, a := range autos {
		if a.Code == code {
			return a.Channels, nil
		}
	}
	return nil, nil
}

// assigneesOf returns the active people assigned to a scope.
func (m *Module) assigneesOf(tenantId, scope string) ([]AlertAssignment, error) {
	all, err := m.ListAssignments(ListAssignmentsArgs{TenantId: tenantId, Scope: scope})
	if err != nil {
		return nil, err
	}
	var out []AlertAssignment
	for _, p := range all {
		if p.IsActive {
			out = append(out, p)
		}
	}
	return out, nil
}

// ---- the rules of each entity that the field constraints cannot express ----

// checkChannel: the name is unique in the tenant.
func (m *Module) checkChannel(db *orm.DB, c *AlertChannel, existing *AlertChannel) error {
	if existing != nil && existing.Name == c.Name {
		return nil
	}
	var proxy AlertChannel
	qb := db.Query(&proxy).Where(AlertChannel_.Name).Eq(c.Name).Where(AlertChannel_.TenantId).Eq(c.TenantId)
	if _, err := ReadOneAlertChannel(qb, &proxy); err == nil {
		return ErrChannelNameExists
	} else if !orm.IsNotFound(err) {
		return err
	}
	return nil
}

// checkSetting: the channel exists in the tenant and the key is unique in the channel.
func (m *Module) checkSetting(db *orm.DB, s *AlertChannelSetting, existing *AlertChannelSetting) error {
	if _, err := getChannel(db, s.TenantId, s.ChannelId); err != nil {
		return err
	}
	if existing != nil && existing.Key == s.Key && existing.ChannelId == s.ChannelId {
		return nil
	}
	var proxy AlertChannelSetting
	qb := db.Query(&proxy).Where(AlertChannelSetting_.ChannelId).Eq(s.ChannelId).Where(AlertChannelSetting_.Key).Eq(s.Key).Where(AlertChannelSetting_.TenantId).Eq(s.TenantId)
	if _, err := ReadOneAlertChannelSetting(qb, &proxy); err == nil {
		return ErrSettingKeyExists
	} else if !orm.IsNotFound(err) {
		return err
	}
	return nil
}

// checkRule: one rule per (code, channel_name) in the tenant.
func (m *Module) checkRule(db *orm.DB, r *AlertRule, existing *AlertRule) error {
	if existing != nil && existing.Code == r.Code && existing.ChannelName == r.ChannelName {
		return nil
	}
	var proxy AlertRule
	qb := db.Query(&proxy).Where(AlertRule_.Code).Eq(r.Code).Where(AlertRule_.ChannelName).Eq(r.ChannelName).Where(AlertRule_.TenantId).Eq(r.TenantId)
	if _, err := ReadOneAlertRule(qb, &proxy); err == nil {
		return ErrRuleExists
	} else if !orm.IsNotFound(err) {
		return err
	}
	return nil
}

// checkAssignment: a person to notify has at least one address.
func (m *Module) checkAssignment(db *orm.DB, a *AlertAssignment, existing *AlertAssignment) error {
	if a.Email == "" && a.Phone == "" {
		return ErrNoAddress
	}
	return nil
}

// beforeChannelDelete removes the settings of a channel with it: they mean nothing alone.
func (m *Module) beforeChannelDelete(c AlertChannel) error {
	settings, err := m.ListSettings(ListSettingsArgs{TenantId: c.TenantId, ChannelId: c.Id})
	if err != nil {
		return err
	}
	for _, s := range settings {
		if err := m.db.Delete(&s, orm.Eq(AlertChannelSetting_.Id, s.Id), orm.Eq(AlertChannelSetting_.TenantId, s.TenantId)); err != nil {
			return err
		}
	}
	return nil
}

func (m *Module) beforeSettingDelete(AlertChannelSetting) error { return nil }
func (m *Module) beforeRuleDelete(AlertRule) error              { return nil }
func (m *Module) beforeAssignmentDelete(AlertAssignment) error  { return nil }

// RaiseManual raises an alert manually by a user, storing the alert and delivering it to the assignees of its scope.
func (m *Module) RaiseManual(cmd RaiseManualAlertArgs) (AlertRecord, error) {
	if err := cmd.Validate(model.ActionCreate); err != nil {
		return AlertRecord{}, err
	}
	now := int64(time.NowUnix())
	rec := AlertRecord{
		Id:        m.ids.NewID(),
		TenantId:  cmd.TenantId,
		Code:      "manual_alert",
		Scope:     cmd.Scope,
		Level:     cmd.Level,
		Subject:   cmd.Subject,
		Body:      cmd.Body,
		CreatedBy: cmd.CreatedBy,
		CreatedAt: now,
	}
	if err := m.db.Create(&rec); err != nil {
		return AlertRecord{}, err
	}
	channels, err := m.channelsFor(cmd.TenantId, rec.Code)
	if err != nil {
		return AlertRecord{}, err
	}
	people, err := m.assigneesOf(cmd.TenantId, cmd.Scope)
	if err != nil {
		return AlertRecord{}, err
	}
	if len(people) == 0 {
		m.recordDelivery(rec, AlertAssignment{}, "", ErrNoAssignee)
		return rec, nil
	}
	a := notify.Alert{Code: rec.Code, Scope: rec.Scope, Level: msgtype.Type(rec.Level), Subject: rec.Subject, Body: rec.Body}
	for _, p := range people {
		to := notify.Recipient{ID: p.RecipientId, Name: p.Name, Email: p.Email, Phone: p.Phone}
		for _, r := range m.reg.Deliver(a, to, channels) {
			m.recordDelivery(rec, p, r.Channel, r.Err)
		}
	}
	return rec, nil
}

// MarkSeen updates seen_at on all AlertDelivery records matching the tenant, alert, and recipient where seen_at == 0.
func (m *Module) MarkSeen(tenantId, alertId, recipientId string) error {
	now := int64(time.NowUnix())
	var proxy AlertDelivery
	qb := m.db.Query(&proxy).
		Where(AlertDelivery_.TenantId).Eq(tenantId).
		Where(AlertDelivery_.AlertId).Eq(alertId).
		Where(AlertDelivery_.RecipientId).Eq(recipientId).
		Where(AlertDelivery_.SeenAt).Eq(0)

	list, err := ReadAllAlertDelivery(qb)
	if err != nil {
		return err
	}
	for _, d := range list {
		d.SeenAt = now
		if err := m.db.Update(d, orm.Eq(AlertDelivery_.Id, d.Id), orm.Eq(AlertDelivery_.TenantId, tenantId)); err != nil {
			return err
		}
	}
	return nil
}

// UnseenCount returns the count of unseen alerts for a recipient in a module (if provided) or across all modules.
func (m *Module) UnseenCount(tenantId, recipientId, sourceModule string) (int, error) {
	var d AlertDelivery
	qb := m.db.Query(&d).
		Where(AlertDelivery_.TenantId).Eq(tenantId).
		Where(AlertDelivery_.RecipientId).Eq(recipientId).
		Where(AlertDelivery_.SeenAt).Eq(0)

	list, err := ReadAllAlertDelivery(qb)
	if err != nil {
		return 0, err
	}
	if sourceModule == "" {
		return len(list), nil
	}

	// Filter by sourceModule manually since SourceModule is on the AlertRecord.
	var count int
	for _, delivery := range list {
		var rec AlertRecord
		rqb := m.db.Query(&rec).Where(AlertRecord_.Id).Eq(delivery.AlertId)
		r, err := ReadOneAlertRecord(rqb, &rec)
		if err != nil {
			if orm.IsNotFound(err) {
				continue
			}
			return 0, err
		}
		if r.SourceModule == sourceModule {
			count++
		}
	}
	return count, nil
}
