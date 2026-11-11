package alertmanager

import "webtyp.com/crud"

// StoreAlertChannel is the store of alert_channel.
func (m *Module) StoreAlertChannel() crud.Store { return m.store }

// StoreAlertChannelSetting is the store of alert_channel_setting.
func (m *Module) StoreAlertChannelSetting() crud.Store { return m.store }

// StoreAlertRule is the store of alert_rule.
func (m *Module) StoreAlertRule() crud.Store { return m.store }

// StoreAlertAssignment is the store of alert_assignment.
func (m *Module) StoreAlertAssignment() crud.Store { return m.store }

// StoreAlertRecord is the store of alert_record.
func (m *Module) StoreAlertRecord() crud.Store { return m.store }

// StoreAlertChannelReload is the store of alert_channel_reload.
func (m *Module) StoreAlertChannelReload() crud.Store { return m.store }

// StoreAlertDelivery is the store of alert_delivery.
func (m *Module) StoreAlertDelivery() crud.Store { return m.store }
