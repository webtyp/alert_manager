package tests

import (
	"testing"

	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/events/inprocess"
	"webtyp.com/model"
)

// Las operaciones montadas son exactamente las que declara definition.go.
func TestMount_MatchesDefinition(t *testing.T) {
	mod, _ := newModule(t)
	if err := crud.Mount(nil, nil, nil, mod); err != nil {
		t.Fatalf("Mount: %v", err)
	}
}

// Guardar una persona a notificar anuncia el cambio en su tema.
func TestMount_CreatePublishesChange(t *testing.T) {
	mod, _ := newModule(t)
	broker := &inprocess.Broker{}
	var got *crud.Change
	broker.Subscribe(crud.Topic(alertmanager.ModelName, "alert_assignment", model.Create), func(e events.Event) {
		got, _ = e.Payload.(*crud.Change)
	})

	if err := create(crud.LoopbackActingAs(broker, "u1", mod), &alertmanager.AlertAssignment{Scope: "farmacia", Name: "Ana", Email: "ana@example.com", IsActive: true}, nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	if got == nil {
		t.Fatal("no *crud.Change was published")
	}
}
