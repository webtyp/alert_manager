//go:build wasm

package tests

import (
	"testing"

	"webtyp.com/alert_manager/seed"
	"webtyp.com/layout/app/demotest"
)

// Cada caso de la demo abre y muestra sus pantallas en el navegador.
func TestDemo_EveryCaseOpens(t *testing.T) {
	demotest.EveryCase(t, seed.Demo)
}
