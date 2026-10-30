package alertmanager

import (
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/time"
)

// Las operaciones que la vista genérica maneja (guardar, actualizar por ids y campos, borrar por ids) no llevan inquilino en la red:
// the records carry theirs, and an id alone names one row, so the helpers named <entity>ByID resolve a row by id and then
// work with the tenant the row itself stores. Everything that takes a tenant argument elsewhere filters by it.

// channelByID returns a channel whatever its tenant, so that an operation sent by id alone can find its tenant.
func (m *Module) channelByID(id string) (AlertChannel, error) {
	var r AlertChannel
	got, err := ReadOneAlertChannel(m.db.Query(&r).Where(AlertChannel_.Id).Eq(id), &r)
	if orm.IsNotFound(err) {
		return AlertChannel{}, ErrChannelNotFound
	}
	if err != nil {
		return AlertChannel{}, err
	}
	return *got, nil
}

func getChannel(db *orm.DB, tenantId, id string) (AlertChannel, error) {
	var r AlertChannel
	qb := db.Query(&r).Where(AlertChannel_.Id).Eq(id).Where(AlertChannel_.TenantId).Eq(tenantId)
	got, err := ReadOneAlertChannel(qb, &r)
	if orm.IsNotFound(err) {
		return AlertChannel{}, ErrChannelNotFound
	}
	if err != nil {
		return AlertChannel{}, err
	}
	return *got, nil
}

// CreateChannel guarda un nuevo canal: se genera un id si no tiene, se validan los campos y se comprueban las reglas de los canales.
//
//	Ejemplo: `canal, err := modulo.CreateChannel(registro)`
func (m *Module) CreateChannel(r AlertChannel) (AlertChannel, error) {
	if r.Id == "" {
		r.Id = m.ids.NewID()
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionCreate); err != nil {
		return AlertChannel{}, err
	}
	if err := m.checkChannel(m.db, &r, nil); err != nil {
		return AlertChannel{}, err
	}
	if err := m.db.Create(&r); err != nil {
		return AlertChannel{}, err
	}
	return r, nil
}

// UpdateChannel reemplaza un canal con el registro dado: mismo id e inquilino, cada campo se valida de nuevo.
//
//	Ejemplo: `canal, err := modulo.UpdateChannel(registro)`
func (m *Module) UpdateChannel(r AlertChannel) (AlertChannel, error) {
	existing, err := getChannel(m.db, r.TenantId, r.Id)
	if err != nil {
		return AlertChannel{}, err
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionUpdate); err != nil {
		return AlertChannel{}, err
	}
	if err := m.checkChannel(m.db, &r, &existing); err != nil {
		return AlertChannel{}, err
	}
	if err := m.db.Update(&r, orm.Eq(AlertChannel_.Id, r.Id), orm.Eq(AlertChannel_.TenantId, r.TenantId)); err != nil {
		return AlertChannel{}, err
	}
	return r, nil
}

// UpsertChannel crea el canal cuando no tiene id o es desconocido, de lo contrario lo actualiza.
//
//	Ejemplo: `canal, err := modulo.UpsertChannel(registro)`
func (m *Module) UpsertChannel(r AlertChannel) (AlertChannel, error) {
	if r.Id == "" {
		return m.CreateChannel(r)
	}
	if _, err := getChannel(m.db, r.TenantId, r.Id); model.KindOf(err) == model.ErrorNotFound {
		return m.CreateChannel(r)
	} else if err != nil {
		return AlertChannel{}, err
	}
	return m.UpdateChannel(r)
}

// PatchChannels aplica a los canales nombrados por ids solo los campos nombrados, tomando los valores de rec: la forma del
// view's "update" operation. A field this module does not know is an error.
func (m *Module) PatchChannels(ids, fields []string, rec AlertChannel) error {
	for _, id := range ids {
		current, err := m.channelByID(id)
		if err != nil {
			return err
		}
		for _, f := range fields {
			switch f {
			case "name":
				current.Name = rec.Name
			case "kind":
				current.Kind = rec.Kind
			case "enabled":
				current.Enabled = rec.Enabled
			default:
				return ErrUnknownField
			}
		}
		if _, err := m.UpdateChannel(current); err != nil {
			return err
		}
	}
	return nil
}

// DeleteChannels elimina canales por id, después de las reglas de eliminar uno (beforeChannelDelete).
//
//	Ejemplo: `err := modulo.DeleteChannels(ids)`
func (m *Module) DeleteChannels(ids []string) error {
	for _, id := range ids {
		r, err := m.channelByID(id)
		if err != nil {
			return err
		}
		if err := m.beforeChannelDelete(r); err != nil {
			return err
		}
		if err := m.db.Delete(&r, orm.Eq(AlertChannel_.Id, r.Id), orm.Eq(AlertChannel_.TenantId, r.TenantId)); err != nil {
			return err
		}
	}
	return nil
}

// settingByID returns a setting whatever its tenant, so that an operation sent by id alone can find its tenant.
func (m *Module) settingByID(id string) (AlertChannelSetting, error) {
	var r AlertChannelSetting
	got, err := ReadOneAlertChannelSetting(m.db.Query(&r).Where(AlertChannelSetting_.Id).Eq(id), &r)
	if orm.IsNotFound(err) {
		return AlertChannelSetting{}, ErrSettingNotFound
	}
	if err != nil {
		return AlertChannelSetting{}, err
	}
	return *got, nil
}

func getSetting(db *orm.DB, tenantId, id string) (AlertChannelSetting, error) {
	var r AlertChannelSetting
	qb := db.Query(&r).Where(AlertChannelSetting_.Id).Eq(id).Where(AlertChannelSetting_.TenantId).Eq(tenantId)
	got, err := ReadOneAlertChannelSetting(qb, &r)
	if orm.IsNotFound(err) {
		return AlertChannelSetting{}, ErrSettingNotFound
	}
	if err != nil {
		return AlertChannelSetting{}, err
	}
	return *got, nil
}

// CreateSetting guarda un nuevo ajuste: se genera un id si no tiene, se validan los campos y se comprueban las reglas de ajustes.
//
//	Ejemplo: `ajuste, err := modulo.CreateSetting(registro)`
func (m *Module) CreateSetting(r AlertChannelSetting) (AlertChannelSetting, error) {
	if r.Id == "" {
		r.Id = m.ids.NewID()
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionCreate); err != nil {
		return AlertChannelSetting{}, err
	}
	if err := m.checkSetting(m.db, &r, nil); err != nil {
		return AlertChannelSetting{}, err
	}
	if err := m.db.Create(&r); err != nil {
		return AlertChannelSetting{}, err
	}
	return r, nil
}

// UpdateSetting reemplaza un ajuste con el registro dado: mismo id e inquilino, cada campo se valida de nuevo.
//
//	Ejemplo: `ajuste, err := modulo.UpdateSetting(registro)`
func (m *Module) UpdateSetting(r AlertChannelSetting) (AlertChannelSetting, error) {
	existing, err := getSetting(m.db, r.TenantId, r.Id)
	if err != nil {
		return AlertChannelSetting{}, err
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionUpdate); err != nil {
		return AlertChannelSetting{}, err
	}
	if err := m.checkSetting(m.db, &r, &existing); err != nil {
		return AlertChannelSetting{}, err
	}
	if err := m.db.Update(&r, orm.Eq(AlertChannelSetting_.Id, r.Id), orm.Eq(AlertChannelSetting_.TenantId, r.TenantId)); err != nil {
		return AlertChannelSetting{}, err
	}
	return r, nil
}

// UpsertSetting crea el ajuste cuando no tiene id o es desconocido, de lo contrario lo actualiza.
//
//	Ejemplo: `ajuste, err := modulo.UpsertSetting(registro)`
func (m *Module) UpsertSetting(r AlertChannelSetting) (AlertChannelSetting, error) {
	if r.Id == "" {
		return m.CreateSetting(r)
	}
	if _, err := getSetting(m.db, r.TenantId, r.Id); model.KindOf(err) == model.ErrorNotFound {
		return m.CreateSetting(r)
	} else if err != nil {
		return AlertChannelSetting{}, err
	}
	return m.UpdateSetting(r)
}

// PatchSettings aplica a los ajustes nombrados por ids solo los campos nombrados, tomando los valores de rec: la forma del
// view's "update" operation. A field this module does not know is an error.
func (m *Module) PatchSettings(ids, fields []string, rec AlertChannelSetting) error {
	for _, id := range ids {
		current, err := m.settingByID(id)
		if err != nil {
			return err
		}
		for _, f := range fields {
			switch f {
			case "key":
				current.Key = rec.Key
			case "value":
				current.Value = rec.Value
			case "is_secret":
				current.IsSecret = rec.IsSecret
			default:
				return ErrUnknownField
			}
		}
		if _, err := m.UpdateSetting(current); err != nil {
			return err
		}
	}
	return nil
}

// DeleteSettings elimina ajustes por id, después de las reglas de eliminar uno (beforeSettingDelete).
//
//	Ejemplo: `err := modulo.DeleteSettings(ids)`
func (m *Module) DeleteSettings(ids []string) error {
	for _, id := range ids {
		r, err := m.settingByID(id)
		if err != nil {
			return err
		}
		if err := m.beforeSettingDelete(r); err != nil {
			return err
		}
		if err := m.db.Delete(&r, orm.Eq(AlertChannelSetting_.Id, r.Id), orm.Eq(AlertChannelSetting_.TenantId, r.TenantId)); err != nil {
			return err
		}
	}
	return nil
}

// ruleByID returns a rule whatever its tenant, so that an operation sent by id alone can find its tenant.
func (m *Module) ruleByID(id string) (AlertRule, error) {
	var r AlertRule
	got, err := ReadOneAlertRule(m.db.Query(&r).Where(AlertRule_.Id).Eq(id), &r)
	if orm.IsNotFound(err) {
		return AlertRule{}, ErrRuleNotFound
	}
	if err != nil {
		return AlertRule{}, err
	}
	return *got, nil
}

func getRule(db *orm.DB, tenantId, id string) (AlertRule, error) {
	var r AlertRule
	qb := db.Query(&r).Where(AlertRule_.Id).Eq(id).Where(AlertRule_.TenantId).Eq(tenantId)
	got, err := ReadOneAlertRule(qb, &r)
	if orm.IsNotFound(err) {
		return AlertRule{}, ErrRuleNotFound
	}
	if err != nil {
		return AlertRule{}, err
	}
	return *got, nil
}

// CreateRule guarda una nueva regla: se genera un id si no tiene, se validan los campos y se comprueban las reglas.
//
//	Ejemplo: `regla, err := modulo.CreateRule(registro)`
func (m *Module) CreateRule(r AlertRule) (AlertRule, error) {
	if r.Id == "" {
		r.Id = m.ids.NewID()
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionCreate); err != nil {
		return AlertRule{}, err
	}
	if err := m.checkRule(m.db, &r, nil); err != nil {
		return AlertRule{}, err
	}
	if err := m.db.Create(&r); err != nil {
		return AlertRule{}, err
	}
	return r, nil
}

// UpdateRule reemplaza una regla con el registro dado: mismo id e inquilino, cada campo se valida de nuevo.
//
//	Ejemplo: `regla, err := modulo.UpdateRule(registro)`
func (m *Module) UpdateRule(r AlertRule) (AlertRule, error) {
	existing, err := getRule(m.db, r.TenantId, r.Id)
	if err != nil {
		return AlertRule{}, err
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionUpdate); err != nil {
		return AlertRule{}, err
	}
	if err := m.checkRule(m.db, &r, &existing); err != nil {
		return AlertRule{}, err
	}
	if err := m.db.Update(&r, orm.Eq(AlertRule_.Id, r.Id), orm.Eq(AlertRule_.TenantId, r.TenantId)); err != nil {
		return AlertRule{}, err
	}
	return r, nil
}

// UpsertRule crea la regla cuando no tiene id o es desconocido, de lo contrario la actualiza.
//
//	Ejemplo: `regla, err := modulo.UpsertRule(registro)`
func (m *Module) UpsertRule(r AlertRule) (AlertRule, error) {
	if r.Id == "" {
		return m.CreateRule(r)
	}
	if _, err := getRule(m.db, r.TenantId, r.Id); model.KindOf(err) == model.ErrorNotFound {
		return m.CreateRule(r)
	} else if err != nil {
		return AlertRule{}, err
	}
	return m.UpdateRule(r)
}

// PatchRules aplica a las reglas nombradas por ids solo los campos nombrados, tomando los valores de rec: la forma del
// view's "update" operation. A field this module does not know is an error.
func (m *Module) PatchRules(ids, fields []string, rec AlertRule) error {
	for _, id := range ids {
		current, err := m.ruleByID(id)
		if err != nil {
			return err
		}
		for _, f := range fields {
			switch f {
			case "code":
				current.Code = rec.Code
			case "channel_name":
				current.ChannelName = rec.ChannelName
			case "enabled":
				current.Enabled = rec.Enabled
			default:
				return ErrUnknownField
			}
		}
		if _, err := m.UpdateRule(current); err != nil {
			return err
		}
	}
	return nil
}

// DeleteRules elimina reglas por id, después de las reglas de eliminar una (beforeRuleDelete).
//
//	Ejemplo: `err := modulo.DeleteRules(ids)`
func (m *Module) DeleteRules(ids []string) error {
	for _, id := range ids {
		r, err := m.ruleByID(id)
		if err != nil {
			return err
		}
		if err := m.beforeRuleDelete(r); err != nil {
			return err
		}
		if err := m.db.Delete(&r, orm.Eq(AlertRule_.Id, r.Id), orm.Eq(AlertRule_.TenantId, r.TenantId)); err != nil {
			return err
		}
	}
	return nil
}

// assignmentByID returns a assignment whatever its tenant, so that an operation sent by id alone can find its tenant.
func (m *Module) assignmentByID(id string) (AlertAssignment, error) {
	var r AlertAssignment
	got, err := ReadOneAlertAssignment(m.db.Query(&r).Where(AlertAssignment_.Id).Eq(id), &r)
	if orm.IsNotFound(err) {
		return AlertAssignment{}, ErrAssignmentNotFound
	}
	if err != nil {
		return AlertAssignment{}, err
	}
	return *got, nil
}

func getAssignment(db *orm.DB, tenantId, id string) (AlertAssignment, error) {
	var r AlertAssignment
	qb := db.Query(&r).Where(AlertAssignment_.Id).Eq(id).Where(AlertAssignment_.TenantId).Eq(tenantId)
	got, err := ReadOneAlertAssignment(qb, &r)
	if orm.IsNotFound(err) {
		return AlertAssignment{}, ErrAssignmentNotFound
	}
	if err != nil {
		return AlertAssignment{}, err
	}
	return *got, nil
}

// CreateAssignment guarda una nueva asignación: se genera un id si no tiene, se validan los campos y se comprueban las reglas.
//
//	Ejemplo: `asignacion, err := modulo.CreateAssignment(registro)`
func (m *Module) CreateAssignment(r AlertAssignment) (AlertAssignment, error) {
	if r.Id == "" {
		r.Id = m.ids.NewID()
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionCreate); err != nil {
		return AlertAssignment{}, err
	}
	if err := m.checkAssignment(m.db, &r, nil); err != nil {
		return AlertAssignment{}, err
	}
	if err := m.db.Create(&r); err != nil {
		return AlertAssignment{}, err
	}
	return r, nil
}

// UpdateAssignment reemplaza una asignación con el registro dado: mismo id e inquilino, cada campo se valida de nuevo.
//
//	Ejemplo: `asignacion, err := modulo.UpdateAssignment(registro)`
func (m *Module) UpdateAssignment(r AlertAssignment) (AlertAssignment, error) {
	existing, err := getAssignment(m.db, r.TenantId, r.Id)
	if err != nil {
		return AlertAssignment{}, err
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionUpdate); err != nil {
		return AlertAssignment{}, err
	}
	if err := m.checkAssignment(m.db, &r, &existing); err != nil {
		return AlertAssignment{}, err
	}
	if err := m.db.Update(&r, orm.Eq(AlertAssignment_.Id, r.Id), orm.Eq(AlertAssignment_.TenantId, r.TenantId)); err != nil {
		return AlertAssignment{}, err
	}
	return r, nil
}

// UpsertAssignment crea la asignación cuando no tiene id o es desconocido, de lo contrario la actualiza.
//
//	Ejemplo: `asignacion, err := modulo.UpsertAssignment(registro)`
func (m *Module) UpsertAssignment(r AlertAssignment) (AlertAssignment, error) {
	if r.Id == "" {
		return m.CreateAssignment(r)
	}
	if _, err := getAssignment(m.db, r.TenantId, r.Id); model.KindOf(err) == model.ErrorNotFound {
		return m.CreateAssignment(r)
	} else if err != nil {
		return AlertAssignment{}, err
	}
	return m.UpdateAssignment(r)
}

// PatchAssignments aplica a las asignaciones nombradas por ids solo los campos nombrados, tomando los valores de rec: la forma del
// view's "update" operation. A field this module does not know is an error.
func (m *Module) PatchAssignments(ids, fields []string, rec AlertAssignment) error {
	for _, id := range ids {
		current, err := m.assignmentByID(id)
		if err != nil {
			return err
		}
		for _, f := range fields {
			switch f {
			case "scope":
				current.Scope = rec.Scope
			case "recipient_id":
				current.RecipientId = rec.RecipientId
			case "name":
				current.Name = rec.Name
			case "email":
				current.Email = rec.Email
			case "phone":
				current.Phone = rec.Phone
			case "is_active":
				current.IsActive = rec.IsActive
			default:
				return ErrUnknownField
			}
		}
		if _, err := m.UpdateAssignment(current); err != nil {
			return err
		}
	}
	return nil
}

// DeleteAssignments elimina asignaciones por id, después de las reglas de eliminar una (beforeAssignmentDelete).
//
//	Ejemplo: `err := modulo.DeleteAssignments(ids)`
func (m *Module) DeleteAssignments(ids []string) error {
	for _, id := range ids {
		r, err := m.assignmentByID(id)
		if err != nil {
			return err
		}
		if err := m.beforeAssignmentDelete(r); err != nil {
			return err
		}
		if err := m.db.Delete(&r, orm.Eq(AlertAssignment_.Id, r.Id), orm.Eq(AlertAssignment_.TenantId, r.TenantId)); err != nil {
			return err
		}
	}
	return nil
}
