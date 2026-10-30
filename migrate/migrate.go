// Package migrate reconcilia el esquema que este módulo posee. Es un paquete propio, nunca llamado por New, para que nada
// en la ruta de importación de un binario WASM arrastre webtyp.com/ddl: el trabajo de esquema es trabajo de tiempo de despliegue.
package migrate

import (
	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/ddl"
)

// Migrate crea las seis tablas en orden de clave foránea: el canal primero, luego sus configuraciones; las reglas y las personas a
// notificar, que no referencian nada; el aviso y, por último, la entrega que lo referencia.
//
//	Ejemplo: `err := migrate.Migrate(conn, compiler)`
func Migrate(conn ddl.Execer, ddlCompiler ddl.Compiler) error {
	// Sync y no CreateTable: crea la tabla que falta y además agrega las columnas que un modelo
	// ganó, así un campo nuevo llega a una base ya instalada. Flujo: https://github.com/webtyp/ddl/blob/main/docs/diagrams/SYNC_FLOW.md
	return ddl.New(conn, ddlCompiler).Sync(
		&alertmanager.AlertChannel{},
		&alertmanager.AlertChannelSetting{},
		&alertmanager.AlertRule{},
		&alertmanager.AlertAssignment{},
		&alertmanager.AlertRecord{},
		&alertmanager.AlertDelivery{},
	)
}
