// Package migrate reconciles the schema this module owns. It is a package of its own, never called by New, so that nothing
// on a WASM build's import path pulls webtyp.com/ddl: schema work is deploy-time work.
package migrate

import (
	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/ddl"
)

// Migrate creates the six tables in foreign-key order: the channel first, then its settings; the rules and the people to
// notify, which reference nothing; the alert and, last, the delivery that references it.
func Migrate(conn ddl.Execer, ddlCompiler ddl.Compiler) error {
	d := ddl.New(conn, ddlCompiler)
	if err := d.CreateTable(&alertmanager.AlertChannel{}); err != nil {
		return err
	}
	if err := d.CreateTable(&alertmanager.AlertChannelSetting{}); err != nil {
		return err
	}
	if err := d.CreateTable(&alertmanager.AlertRule{}); err != nil {
		return err
	}
	if err := d.CreateTable(&alertmanager.AlertAssignment{}); err != nil {
		return err
	}
	if err := d.CreateTable(&alertmanager.AlertRecord{}); err != nil {
		return err
	}
	return d.CreateTable(&alertmanager.AlertDelivery{})
}
