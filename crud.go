package alertmanager

import (
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/time"
)

// The operations that the generic view drives (save, update by ids and fields, delete by ids) carry no tenant on the wire:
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

// CreateChannel stores a new channel: an id is generated when it has none, the fields are validated and the rules of channels checked.
func (m *Module) CreateChannel(r AlertChannel) (AlertChannel, error) {
	if r.Id == "" {
		r.Id = m.ids.NewID()
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionCreate); err != nil {
		return AlertChannel{}, ValidationError{Err: err}
	}
	if err := m.checkChannel(m.db, &r, nil); err != nil {
		return AlertChannel{}, err
	}
	if err := m.db.Create(&r); err != nil {
		return AlertChannel{}, err
	}
	return r, nil
}

// UpdateChannel replaces a channel with the record given: same id and tenant, every field validated again.
func (m *Module) UpdateChannel(r AlertChannel) (AlertChannel, error) {
	existing, err := getChannel(m.db, r.TenantId, r.Id)
	if err != nil {
		return AlertChannel{}, err
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionUpdate); err != nil {
		return AlertChannel{}, ValidationError{Err: err}
	}
	if err := m.checkChannel(m.db, &r, &existing); err != nil {
		return AlertChannel{}, err
	}
	if err := m.db.Update(&r, orm.Eq(AlertChannel_.Id, r.Id), orm.Eq(AlertChannel_.TenantId, r.TenantId)); err != nil {
		return AlertChannel{}, err
	}
	return r, nil
}

// UpsertChannel creates the channel when it has no id or the id is unknown, otherwise updates it.
func (m *Module) UpsertChannel(r AlertChannel) (AlertChannel, error) {
	if r.Id == "" {
		return m.CreateChannel(r)
	}
	if _, err := getChannel(m.db, r.TenantId, r.Id); err == ErrChannelNotFound {
		return m.CreateChannel(r)
	} else if err != nil {
		return AlertChannel{}, err
	}
	return m.UpdateChannel(r)
}

// PatchChannels applies to the channels named by ids only the fields named by fields, taking the values from rec: the shape of the
// view's "update" operation. A field this module does not know is a ValidationError.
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
				return ValidationError{Err: ErrUnknownField}
			}
		}
		if _, err := m.UpdateChannel(current); err != nil {
			return err
		}
	}
	return nil
}

// DeleteChannels removes channels by id, after the rules of removing one (beforeChannelDelete).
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

// CreateSetting stores a new setting: an id is generated when it has none, the fields are validated and the rules of settings checked.
func (m *Module) CreateSetting(r AlertChannelSetting) (AlertChannelSetting, error) {
	if r.Id == "" {
		r.Id = m.ids.NewID()
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionCreate); err != nil {
		return AlertChannelSetting{}, ValidationError{Err: err}
	}
	if err := m.checkSetting(m.db, &r, nil); err != nil {
		return AlertChannelSetting{}, err
	}
	if err := m.db.Create(&r); err != nil {
		return AlertChannelSetting{}, err
	}
	return r, nil
}

// UpdateSetting replaces a setting with the record given: same id and tenant, every field validated again.
func (m *Module) UpdateSetting(r AlertChannelSetting) (AlertChannelSetting, error) {
	existing, err := getSetting(m.db, r.TenantId, r.Id)
	if err != nil {
		return AlertChannelSetting{}, err
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionUpdate); err != nil {
		return AlertChannelSetting{}, ValidationError{Err: err}
	}
	if err := m.checkSetting(m.db, &r, &existing); err != nil {
		return AlertChannelSetting{}, err
	}
	if err := m.db.Update(&r, orm.Eq(AlertChannelSetting_.Id, r.Id), orm.Eq(AlertChannelSetting_.TenantId, r.TenantId)); err != nil {
		return AlertChannelSetting{}, err
	}
	return r, nil
}

// UpsertSetting creates the setting when it has no id or the id is unknown, otherwise updates it.
func (m *Module) UpsertSetting(r AlertChannelSetting) (AlertChannelSetting, error) {
	if r.Id == "" {
		return m.CreateSetting(r)
	}
	if _, err := getSetting(m.db, r.TenantId, r.Id); err == ErrSettingNotFound {
		return m.CreateSetting(r)
	} else if err != nil {
		return AlertChannelSetting{}, err
	}
	return m.UpdateSetting(r)
}

// PatchSettings applies to the settings named by ids only the fields named by fields, taking the values from rec: the shape of the
// view's "update" operation. A field this module does not know is a ValidationError.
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
				return ValidationError{Err: ErrUnknownField}
			}
		}
		if _, err := m.UpdateSetting(current); err != nil {
			return err
		}
	}
	return nil
}

// DeleteSettings removes settings by id, after the rules of removing one (beforeSettingDelete).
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

// CreateRule stores a new rule: an id is generated when it has none, the fields are validated and the rules of rules checked.
func (m *Module) CreateRule(r AlertRule) (AlertRule, error) {
	if r.Id == "" {
		r.Id = m.ids.NewID()
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionCreate); err != nil {
		return AlertRule{}, ValidationError{Err: err}
	}
	if err := m.checkRule(m.db, &r, nil); err != nil {
		return AlertRule{}, err
	}
	if err := m.db.Create(&r); err != nil {
		return AlertRule{}, err
	}
	return r, nil
}

// UpdateRule replaces a rule with the record given: same id and tenant, every field validated again.
func (m *Module) UpdateRule(r AlertRule) (AlertRule, error) {
	existing, err := getRule(m.db, r.TenantId, r.Id)
	if err != nil {
		return AlertRule{}, err
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionUpdate); err != nil {
		return AlertRule{}, ValidationError{Err: err}
	}
	if err := m.checkRule(m.db, &r, &existing); err != nil {
		return AlertRule{}, err
	}
	if err := m.db.Update(&r, orm.Eq(AlertRule_.Id, r.Id), orm.Eq(AlertRule_.TenantId, r.TenantId)); err != nil {
		return AlertRule{}, err
	}
	return r, nil
}

// UpsertRule creates the rule when it has no id or the id is unknown, otherwise updates it.
func (m *Module) UpsertRule(r AlertRule) (AlertRule, error) {
	if r.Id == "" {
		return m.CreateRule(r)
	}
	if _, err := getRule(m.db, r.TenantId, r.Id); err == ErrRuleNotFound {
		return m.CreateRule(r)
	} else if err != nil {
		return AlertRule{}, err
	}
	return m.UpdateRule(r)
}

// PatchRules applies to the rules named by ids only the fields named by fields, taking the values from rec: the shape of the
// view's "update" operation. A field this module does not know is a ValidationError.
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
				return ValidationError{Err: ErrUnknownField}
			}
		}
		if _, err := m.UpdateRule(current); err != nil {
			return err
		}
	}
	return nil
}

// DeleteRules removes rules by id, after the rules of removing one (beforeRuleDelete).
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

// CreateAssignment stores a new assignment: an id is generated when it has none, the fields are validated and the rules of assignments checked.
func (m *Module) CreateAssignment(r AlertAssignment) (AlertAssignment, error) {
	if r.Id == "" {
		r.Id = m.ids.NewID()
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionCreate); err != nil {
		return AlertAssignment{}, ValidationError{Err: err}
	}
	if err := m.checkAssignment(m.db, &r, nil); err != nil {
		return AlertAssignment{}, err
	}
	if err := m.db.Create(&r); err != nil {
		return AlertAssignment{}, err
	}
	return r, nil
}

// UpdateAssignment replaces a assignment with the record given: same id and tenant, every field validated again.
func (m *Module) UpdateAssignment(r AlertAssignment) (AlertAssignment, error) {
	existing, err := getAssignment(m.db, r.TenantId, r.Id)
	if err != nil {
		return AlertAssignment{}, err
	}
	r.UpdatedAt = int64(time.NowUnix())
	if err := r.Validate(model.ActionUpdate); err != nil {
		return AlertAssignment{}, ValidationError{Err: err}
	}
	if err := m.checkAssignment(m.db, &r, &existing); err != nil {
		return AlertAssignment{}, err
	}
	if err := m.db.Update(&r, orm.Eq(AlertAssignment_.Id, r.Id), orm.Eq(AlertAssignment_.TenantId, r.TenantId)); err != nil {
		return AlertAssignment{}, err
	}
	return r, nil
}

// UpsertAssignment creates the assignment when it has no id or the id is unknown, otherwise updates it.
func (m *Module) UpsertAssignment(r AlertAssignment) (AlertAssignment, error) {
	if r.Id == "" {
		return m.CreateAssignment(r)
	}
	if _, err := getAssignment(m.db, r.TenantId, r.Id); err == ErrAssignmentNotFound {
		return m.CreateAssignment(r)
	} else if err != nil {
		return AlertAssignment{}, err
	}
	return m.UpdateAssignment(r)
}

// PatchAssignments applies to the assignments named by ids only the fields named by fields, taking the values from rec: the shape of the
// view's "update" operation. A field this module does not know is a ValidationError.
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
				return ValidationError{Err: ErrUnknownField}
			}
		}
		if _, err := m.UpdateAssignment(current); err != nil {
			return err
		}
	}
	return nil
}

// DeleteAssignments removes assignments by id, after the rules of removing one (beforeAssignmentDelete).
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
