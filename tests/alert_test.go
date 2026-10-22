package tests

import (
	"testing"

	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/msgtype"
	"webtyp.com/notify"
)

func TestAlertOriginStored(t *testing.T) {
	r := wired(t)
	r.start()

	a := notify.Alert{
		Code:    testCode,
		Scope:   testScope,
		Level:   msgtype.Info,
		Subject: "Subject",
		Body:    "Body",
		Source:  notify.Ref{Type: "supply_manager", ID: "item-1"},
	}
	r.m.Handle(a)

	alerts, err := r.m.ListAlerts(alertmanager.ListAlertsArgs{TenantId: testTenant})
	if err != nil {
		t.Fatal(err)
	}
	if len(alerts) != 1 {
		t.Fatalf("expected 1 alert, got %d", len(alerts))
	}
	if alerts[0].SourceModule != "supply_manager" || alerts[0].SourceId != "item-1" {
		t.Errorf("origin mismatch: got %s/%s", alerts[0].SourceModule, alerts[0].SourceId)
	}
}

func TestManualAlertCreated(t *testing.T) {
	r := wired(t)
	r.start()

	cmd := alertmanager.RaiseManualAlertArgs{
		TenantId:  testTenant,
		Scope:     testScope,
		Subject:   "Manual Subject",
		Body:      "Manual Body",
		Level:     int64(msgtype.Warning),
		CreatedBy: "user-123",
	}
	rec, err := r.m.RaiseManual(cmd)
	if err != nil {
		t.Fatal(err)
	}

	if rec.CreatedBy != "user-123" {
		t.Errorf("expected created_by to be user-123, got %s", rec.CreatedBy)
	}

	deliveries := r.deliveries(false)
	if len(deliveries) != 1 {
		t.Fatalf("expected 1 delivery, got %d", len(deliveries))
	}
	if deliveries[0].RecipientName != "Ana" {
		t.Errorf("delivery mismatch: %s", deliveries[0].RecipientName)
	}
}

func TestMarkSeenAndUnseenCount(t *testing.T) {
	r := newRig(t, nil)
	r.channel("mail", true)
	r.rule(testCode, "mail", true)

	// Create assignment with explicit RecipientId BEFORE start()
	_, err := r.m.CreateAssignment(alertmanager.AlertAssignment{
		TenantId:    testTenant,
		Scope:       testScope,
		RecipientId: "ana-id",
		Name:        "Ana",
		Email:       "ana@example.com",
		IsActive:    true,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Must call reload to populate the registry from the database
	r.m.Reload(testTenant)

	// Since we are NOT using Start() broker here, we explicitly trigger Handle
	// which will correctly process the cached rules and deliveries
	a := notify.Alert{
		Code:    testCode,
		Scope:   testScope,
		Level:   msgtype.Info,
		Subject: "Subject",
		Body:    "Body",
	}
	r.m.Handle(a)

	deliveries := r.deliveries(false)
	if len(deliveries) != 1 {
		t.Fatalf("expected 1 delivery, got %d", len(deliveries))
	}
	if deliveries[0].RecipientId != "ana-id" {
		t.Fatalf("delivery RecipientId mismatch: expected ana-id, got %q", deliveries[0].RecipientId)
	}

	count, err := r.m.UnseenCount(testTenant, "ana-id", "")
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("expected 1 unseen, got %d", count)
	}

	alerts, _ := r.m.ListAlerts(alertmanager.ListAlertsArgs{TenantId: testTenant})
	if len(alerts) == 0 {
		t.Fatalf("expected alert but got none")
	}

	err = r.m.MarkSeen(testTenant, alerts[0].Id, "ana-id")
	if err != nil {
		t.Fatal(err)
	}

	count, err = r.m.UnseenCount(testTenant, "ana-id", "")
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("expected 0 unseen after marking seen, got %d", count)
	}
}

func TestTenantIsolation(t *testing.T) {
	r := newRig(t, nil)
	r.channel("mail", true)
	r.rule(testCode, "mail", true)

	_, err := r.m.CreateAssignment(alertmanager.AlertAssignment{
		TenantId:    testTenant,
		Scope:       testScope,
		RecipientId: "ana-id",
		Name:        "Ana",
		Email:       "ana@example.com",
		IsActive:    true,
	})
	if err != nil {
		t.Fatal(err)
	}

	r.m.Reload(testTenant)

	a := notify.Alert{
		Code:    testCode,
		Scope:   testScope,
		Level:   msgtype.Info,
		Subject: "Subject",
		Body:    "Body",
	}
	r.m.Handle(a)

	// Check for a recipient in T2
	count, _ := r.m.UnseenCount(otherTenant, "other-id", "")
	if count != 0 {
		t.Errorf("expected 0 unseen for other tenant, got %d", count)
	}

	alerts, _ := r.m.ListAlerts(alertmanager.ListAlertsArgs{TenantId: testTenant})
	// Attempt to mark seen using T2 for T1's alert
	r.m.MarkSeen(otherTenant, alerts[0].Id, "ana-id")

	// Ensure T1's alert is still unseen
	count, _ = r.m.UnseenCount(testTenant, "ana-id", "")
	if count != 1 {
		t.Errorf("expected 1 unseen, got %d", count)
	}
}
