package tests

import (
	"testing"

	"github.com/veltylabs/alert_manager/seed"
	"webtyp.com/view"
)

// La demostración que dibuja el daemon de webtyp se arma con sus datos semilla y trae pantallas.
func TestDemo_Valid(t *testing.T) {
	d, err := seed.Demo()
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(d.Screens(view.BrowserDeps{Caller: view.NewRecords().Caller(nil)})) == 0 {
		t.Fatal("the demo has no screens")
	}
}
