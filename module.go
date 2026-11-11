package alertmanager

import (
	"slices"
	"sync"

	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/notify"
	"webtyp.com/orm"
	"webtyp.com/time"
)

// Deps son las dependencias que el módulo necesita de la aplicación que lo compone.
type Deps struct {
	IDs        model.IDGenerator     // required: the module never builds a generator
	Registry   *notify.Registry      // required: the app registers its drivers on it; the module loads the stored channels into it and delivers through it
	Secrets    notify.SecretResolver // optional: reads a secret by name from the destination's secret store; nil = no channel can read a secret
	Subscriber events.Subscriber     // optional: where alerts come from; nil = Start is not available and alerts are handled only by Handle
	TenantID   string                // required by Start: the tenant whose channels, rules and people this module instance serves
}

// Module almacena los avisos de UN inquilino por instancia (Deps.TenantID) y los entrega a través de los canales que el inquilino
// configured. The CRUD operations take the tenant as an argument like every module's; the pipeline, which has no caller, uses Deps.TenantID.
type Module struct {
	db      *orm.DB
	store   *orm.Store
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

// noSecrets is the resolver used when the app gave none: every secret is missing, and the driver reports it.
type noSecrets struct{}

func (noSecrets) Secret(string) (string, error) { return "", ErrNoSecrets }

// ---- start, stop, reload ----

// Start carga los canales y reglas almacenados de Deps.TenantID, los comprueba, y comienza a manejar cada aviso generado en
// notify.TopicAlert. The returned error is the configuration problem found (see Reload); it does not stop the pipeline:
// alerts are stored in the inbox and delivered through the channels that work, and Health keeps showing the problem.
// Un segundo Start devuelve ErrStarted.
//
//	Ejemplo: `err := modulo.Start()`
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

// Stop finaliza la entrega de avisos al módulo. No hace nada si el módulo no está iniciado.
//
//	Ejemplo: `modulo.Stop()`
func (m *Module) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.started != nil {
		m.started.Cancel()
		m.started = nil
	}
}

// Reload reconstruye el conjunto de canales del registro a partir de los canales almacenados del inquilino y comprueba cada regla habilitada contra
// it. Call it after every change to channels, settings or rules. A channel that fails to build does not stop the others.
// El error devuelto (también guardado para Health) enumera cada problema: canales que no se construyeron y reglas nombrando un canal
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
	channels, err := ReadAllAlertChannel(m.db.Query(&AlertChannel{}).Where(AlertChannel_.TenantId).Eq(tenantId))
	if err != nil {
		return nil, err
	}
	settings, err := ReadAllAlertChannelSetting(m.db.Query(&AlertChannelSetting{}).Where(AlertChannelSetting_.TenantId).Eq(tenantId))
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

// automations agrupa las reglas habilitadas del inquilino por código de aviso: un notify.Automation por código.
func (m *Module) automations(tenantId string) ([]notify.Automation, error) {
	rules, err := ReadAllAlertRule(m.db.Query(&AlertRule{}).Where(AlertRule_.TenantId).Eq(tenantId))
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

// ---- el flujo ----

// Handle almacena un aviso en la bandeja de entrada y lo entrega, a través de los canales de sus reglas, a cada persona activa asignada
// a su área. Cada intento, exitoso o no, se registra como un AlertDelivery. Nada se descarta en silencio: un aviso
// que nadie puede recibir deja una entrega con el motivo (ErrNoAssignee) y Health lo cuenta como fallido. Start suscribe
// Handle a notify.TopicAlert; una app que no usa eventos puede llamarlo directamente. Un fallo del propio proceso
// (el aviso no se pudo almacenar) se guarda para Health.
//
//	Ejemplo: `modulo.Handle(aviso)`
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

// channelsFor devuelve los nombres de canal de las reglas habilitadas de un código de aviso.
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

// assigneesOf devuelve las personas activas asignadas a un área.
func (m *Module) assigneesOf(tenantId, scope string) ([]AlertAssignment, error) {
	all, err := ReadAllAlertAssignment(m.db.Query(&AlertAssignment{}).Where(AlertAssignment_.TenantId).Eq(tenantId).Where(AlertAssignment_.Scope).Eq(scope))
	if err != nil {
		return nil, err
	}
	var out []AlertAssignment
	for _, p := range all {
		if p.IsActive {
			out = append(out, *p)
		}
	}
	return out, nil
}

// ---- las reglas de cada entidad que las restricciones de campo no pueden expresar ----

// checkChannel: el nombre es único en el inquilino.
func (m *Module) checkChannel(tx crud.Tx, c *AlertChannel, existing *AlertChannel) error {
	if existing != nil && existing.Name == c.Name {
		return nil
	}
	var proxy AlertChannel
	qb := m.db.Query(&proxy).Where(AlertChannel_.Name).Eq(c.Name).Where(AlertChannel_.TenantId).Eq(c.TenantId)
	if _, err := ReadOneAlertChannel(qb, &proxy); err == nil {
		return ErrChannelNameExists
	} else if !orm.IsNotFound(err) {
		return err
	}
	return nil
}

// checkSetting: el canal existe en el inquilino y la clave es única en el canal.
func (m *Module) checkSetting(tx crud.Tx, s *AlertChannelSetting, existing *AlertChannelSetting) error {
	if existing != nil && existing.Key == s.Key && existing.ChannelId == s.ChannelId {
		return nil
	}
	var proxy AlertChannelSetting
	qb := m.db.Query(&proxy).Where(AlertChannelSetting_.ChannelId).Eq(s.ChannelId).Where(AlertChannelSetting_.Key).Eq(s.Key).Where(AlertChannelSetting_.TenantId).Eq(s.TenantId)
	if _, err := ReadOneAlertChannelSetting(qb, &proxy); err == nil {
		return ErrSettingKeyExists
	} else if !orm.IsNotFound(err) {
		return err
	}
	return nil
}

// checkRule: una regla por (código, nombre_canal) en el inquilino.
func (m *Module) checkRule(tx crud.Tx, r *AlertRule, existing *AlertRule) error {
	if existing != nil && existing.Code == r.Code && existing.ChannelName == r.ChannelName {
		return nil
	}
	var proxy AlertRule
	qb := m.db.Query(&proxy).Where(AlertRule_.Code).Eq(r.Code).Where(AlertRule_.ChannelName).Eq(r.ChannelName).Where(AlertRule_.TenantId).Eq(r.TenantId)
	if _, err := ReadOneAlertRule(qb, &proxy); err == nil {
		return ErrRuleExists
	} else if !orm.IsNotFound(err) {
		return err
	}
	return nil
}

// checkAssignment: una persona a notificar tiene al menos una dirección.
func (m *Module) checkAssignment(tx crud.Tx, a *AlertAssignment, existing *AlertAssignment) error {
	if a.Email == "" && a.Phone == "" {
		return ErrNoAddress
	}
	return nil
}

// beforeChannelDelete elimina las configuraciones de un canal junto con él: no significan nada solas.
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

// RaiseManual emite un aviso manualmente por un usuario, almacenando el aviso y entregándolo a los asignados a su área.
//
//	Ejemplo: `aviso, err := modulo.RaiseManual(args)`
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

// MarkSeen actualiza seen_at en todos los registros AlertDelivery que coinciden con el inquilino, el aviso y el destinatario donde seen_at == 0.
//
//	Ejemplo: `err := modulo.MarkSeen(tenantId, alertId, recipientId)`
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

// UnseenCount devuelve el número de avisos no vistos por un destinatario en un módulo (si se proporciona) o en todos los módulos.
//
//	Ejemplo: `conteo, err := modulo.UnseenCount(tenantId, recipientId, "")`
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

	// Filtrar por sourceModule manualmente porque SourceModule está en AlertRecord.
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

func (m *Module) ListChannels(a ListChannelsArgs) ([]AlertChannel, error) {
	list, err := ReadAllAlertChannel(m.db.Query(&AlertChannel{}).Where(AlertChannel_.TenantId).Eq(a.TenantId))
	if err != nil {
		return nil, err
	}
	var out []AlertChannel
	for _, x := range list {
		out = append(out, *x)
	}
	return out, nil
}

func (m *Module) ListSettings(a ListSettingsArgs) ([]AlertChannelSetting, error) {
	qb := m.db.Query(&AlertChannelSetting{}).Where(AlertChannelSetting_.TenantId).Eq(a.TenantId)
	if a.ChannelId != "" {
		qb = qb.Where(AlertChannelSetting_.ChannelId).Eq(a.ChannelId)
	}
	list, err := ReadAllAlertChannelSetting(qb)
	if err != nil {
		return nil, err
	}
	var out []AlertChannelSetting
	for _, x := range list {
		out = append(out, *x)
	}
	return out, nil
}

func (m *Module) ListRules(a ListRulesArgs) ([]AlertRule, error) {
	list, err := ReadAllAlertRule(m.db.Query(&AlertRule{}).Where(AlertRule_.TenantId).Eq(a.TenantId))
	if err != nil {
		return nil, err
	}
	var out []AlertRule
	for _, x := range list {
		out = append(out, *x)
	}
	return out, nil
}

func (m *Module) ListAssignments(a ListAssignmentsArgs) ([]AlertAssignment, error) {
	qb := m.db.Query(&AlertAssignment{}).Where(AlertAssignment_.TenantId).Eq(a.TenantId)
	if a.Scope != "" {
		qb = qb.Where(AlertAssignment_.Scope).Eq(a.Scope)
	}
	list, err := ReadAllAlertAssignment(qb)
	if err != nil {
		return nil, err
	}
	var out []AlertAssignment
	for _, x := range list {
		out = append(out, *x)
	}
	return out, nil
}

// Health reporta lo que las automatizaciones del inquilino no pueden hacer: el problema de configuración del último Reload y el último
// fallo de la tubería (ambos "" cuando todo está bien), la cantidad de avisos abiertos y de entregas fallidas.
//
//	Ejemplo: `salud, err := modulo.Health(args)`
func (m *Module) Health(a TenantArgs) (Health, error) {
	var open, failed int64
	err := m.store.ReadAll(func() model.Model { return &AlertRecord{} }, crud.Query{Limit: crud.MaxPage}, func(rec model.Model) {
		if rec.(*AlertRecord).ResolvedAt == 0 {
			open++
		}
	})
	if err != nil {
		return Health{}, err
	}
	err = m.store.ReadAll(func() model.Model { return &AlertDelivery{} }, crud.Query{Limit: crud.MaxPage}, func(rec model.Model) {
		if !rec.(*AlertDelivery).Ok {
			failed++
		}
	})
	if err != nil {
		return Health{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return Health{ConfigError: m.configErr, RuntimeError: m.runtimeErr, OpenAlerts: open, FailedDeliveries: failed}, nil
}

// Summary cuenta los avisos abiertos del inquilino por área y nivel, sin ningún texto. Las áreas se ordenan por nombre; un área sin
// avisos abiertos está ausente.
//
//	Ejemplo: `resumen, err := modulo.Summary(args)`
func (m *Module) Summary(a TenantArgs) ([]ScopeSummary, error) {
	var out []ScopeSummary
	err := m.store.ReadAll(func() model.Model { return &AlertRecord{} }, crud.Query{Limit: crud.MaxPage}, func(rec model.Model) {
		r := rec.(*AlertRecord)
		if r.ResolvedAt != 0 {
			return
		}
		idx := -1
		for i := range out {
			if out[i].Scope == r.Scope {
				idx = i
				break
			}
		}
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
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(out, func(x, y ScopeSummary) int {
		if x.Scope < y.Scope {
			return -1
		}
		if x.Scope > y.Scope {
			return 1
		}
		return 0
	})
	return out, nil
}
