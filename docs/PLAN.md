---
PLAN: "feat!: alert_manager redesign (inbox, seen tracking, manual alert, origin)"
TAG: v0.1.0
EXECUTOR: jules
REVIEWER: none
STATUS: review
SESSION: 1628350595956705689
PR: https://github.com/veltylabs/alert_manager/pull/1
REVIEWED_COMMIT: 6e32152856ecdd7030c8438e2e07ea302745eddc
---

> Read AGENTS.md at the repo root before any change.

# Plan — `alert_manager` redesign (H6)

## Why

Per `MODULE_GUIDANCE_MASTER_PLAN.md` (decisions D8–D18):
`alert_manager` previously had a fragmented UX with multiple separate crud views (channels, settings,
rules, assignments, deliveries) and lacked origin tracking (`notify.Ref`), per-recipient seen state,
and manual alerts.

This plan implements the complete redesign:
1. **Origin tracking (D12, D18)**: Every `AlertRecord` records its origin module and entity id (`source_module`, `source_id`), mirroring `notify.Ref`.
2. **Seen state by recipient (D16, D18)**: `AlertDelivery` tracks `seen_at`. When a user opens an alert or marks it seen, `seen_at` is updated. Unseen count per user/module is provided for the shell menu.
3. **Manual alert (D11)**: A user can raise a manual alert specifying area, subject, detail, level, recording `created_by`.
4. **Single entry point (D15, D17)**: The module UI presenter is the Inbox ("Bandeja") with filter by seen/resolved.
5. **Spanish documentation & comments**: Documentation (`README.md`, `docs/ARCHITECTURE.md`) and all code comments in Spanish.

Language: identifiers, keys and error strings in English; **comments and docs in Spanish**.

## Delivery rules

- Never pause to ask permission or to report progress. When the Delivery check passes: commit, push,
  open the PR. Stuck for 30 minutes on one point: open the PR anyway, listing what fails.
- A PR that does not compile, or whose tests could not run, is a failed delivery.
- Never edit `model_orm.go` by hand: regenerate it with `ormc`.
- Environment: `GOPRIVATE=webtyp.com/*,github.com/veltylabs/*`, `GOFLAGS=-mod=mod`.

## Tools

```bash
go install webtyp.com/devflow/cmd/gotest@latest
go install webtyp.com/ormc/cmd/ormc@latest
go install webtyp.com/lang/cmd/langc@latest
```

## APIs used

| Symbol | Signature | Tag | File |
|---|---|---|---|
| `notify.Alert` | `struct{ Code string; Scope string; Level msgtype.Type; Subject string; Body string; Source Ref }` | `webtyp.com/notify v0.2.3` | `alert.go` |
| `notify.Ref` | `struct{ Type string; ID string }` | `webtyp.com/notify v0.2.3` | `alert.go` |
| `time.NowUnix` | `func NowUnix() Unix` | `webtyp.com/time v0.6.2` | `api.go` |
| `time.Unix` | `type Unix int64` | `webtyp.com/time v0.6.2` | `api.go` |

If a signature differs, stop and name it in the PR; never adapt it by guessing.

## Stage 1 — Models & Storage (`model.go`, `model_orm.go`)

### `model.go`

1. Update `AlertRecordModel`: add `source_module`, `source_id`, `created_by`:
```go
var AlertRecordModel = model.Definition{
	Name: "alert_record",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "code", Type: model.Text(), NotNull: true},
		{Name: "scope", Type: model.Text(), OmitEmpty: true}, // business area ("pharmacy", "supplies"...)
		{Name: "level", Type: model.Int()},
		{Name: "subject", Type: model.Text(), NotNull: true},
		{Name: "body", Type: model.Text(), NotNull: true},
		{Name: "source_module", Type: model.Text(), OmitEmpty: true}, // origin module name (e.g. "supply_manager")
		{Name: "source_id", Type: model.Text(), OmitEmpty: true},     // origin entity id (e.g. "item-123")
		{Name: "created_by", Type: model.Text(), OmitEmpty: true},    // user id who raised a manual alert, or "" for system
		{Name: "created_at", Type: model.Int()},
		{Name: "resolved_at", Type: model.Int(), OmitEmpty: true},
	},
}
```

2. Update `AlertDeliveryModel`: add `seen_at`:
```go
var AlertDeliveryModel = model.Definition{
	Name: "alert_delivery",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "alert_id", Type: model.Text(), Ref: &AlertRecordModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true},
		{Name: "recipient_id", Type: model.Text(), OmitEmpty: true},
		{Name: "recipient_name", Type: model.Text(), OmitEmpty: true},
		{Name: "channel", Type: model.Text(), OmitEmpty: true},
		{Name: "ok", Type: model.Bool()},
		{Name: "failure", Type: model.Text(), OmitEmpty: true},
		{Name: "created_at", Type: model.Int()},
		{Name: "seen_at", Type: model.Int(), OmitEmpty: true}, // 0 = not seen yet; unix timestamp when seen
	},
}
```

3. Add new operation args models:
```go
// RaiseManualAlertArgsModel is used to raise a manual alert by a user (D11).
var RaiseManualAlertArgsModel = model.Definition{
	Name: "raise_manual_alert_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "scope", Type: input.Text(), Label: "Area", NotNull: true},
		{Name: "subject", Type: input.Text(), Label: "Subject", NotNull: true, Permitted: model.Permitted{Minimum: 1, Maximum: 200}},
		{Name: "body", Type: input.Textarea(), Label: "Detail", NotNull: true},
		{Name: "level", Type: input.Number(), Label: "Level"}, // 1=Info, 2=Warning, 3=Error
		{Name: "created_by", Type: model.Text(), OmitEmpty: true},
	},
}

// MarkAlertSeenArgsModel marks all deliveries of an alert seen by a recipient (D16).
var MarkAlertSeenArgsModel = model.Definition{
	Name: "mark_alert_seen_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "alert_id", Type: model.Text(), NotNull: true},
		{Name: "recipient_id", Type: model.Text(), NotNull: true},
	},
}

// UnseenCountArgsModel counts unseen alerts for a recipient in a module or across all modules (D18).
var UnseenCountArgsModel = model.Definition{
	Name: "unseen_count_args",
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text(), NotNull: true},
		{Name: "recipient_id", Type: model.Text(), NotNull: true},
		{Name: "source_module", Type: model.Text(), OmitEmpty: true},
	},
}

// UnseenCountResultModel returns the count of unseen alerts.
var UnseenCountResultModel = model.Definition{
	Name: "unseen_count_result",
	Fields: model.Fields{
		{Name: "count", Type: model.Int()},
	},
}
```

Run `go mod tidy && ormc` to generate `model_orm.go`.

## Stage 2 — Domain Logic & Operations (`module.go`, `queries.go`, `ops.go`)

### `module.go`
1. Update `Handle(a notify.Alert)` to populate origin fields:
```go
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
		CreatedAt:    int64(time.NowUnix()),
	}
```

2. Add `RaiseManual(cmd RaiseManualAlertArgs) (AlertRecord, error)`:
   - Validates args (`cmd.Validate(model.ActionCreate)`).
   - Constructs `AlertRecord` with `SourceModule: ""`, `SourceId: ""`, `CreatedBy: cmd.CreatedBy`.
   - Calls `m.db.Create(&rec)`.
   - Resolves channels and assignees for `cmd.Scope` and calls `m.recordDelivery(...)` for each recipient.
   - Returns the created `AlertRecord`.

3. Add `MarkSeen(tenantId, alertId, recipientId string) error`:
   - Updates `seen_at = int64(time.NowUnix())` on all `AlertDelivery` records matching `tenant_id`, `alert_id`, `recipient_id` where `seen_at == 0`.

4. Add `UnseenCount(tenantId, recipientId, sourceModule string) (int, error)`:
   - Counts deliveries of `tenantId` and `recipientId` where `seen_at == 0` (and filtered by `source_module` if provided).

### `ops.go`
Register operations:
- `OpRaiseManualAlert = "raise_manual_alert"` (`Requires(ResourceAlert, model.Create).Accepts(&RaiseManualAlertArgs{})`).
- `OpMarkAlertSeen = "mark_alert_seen"` (`Requires(ResourceAlert, model.Update).Accepts(&MarkAlertSeenArgs{})`).
- `OpUnseenCount = "unseen_count"` (`Requires(ResourceAlert, model.Read).Accepts(&UnseenCountArgs{})`).

## Stage 3 — Inbox View (`view.go`)

Update `NewAlertView(caller router.Caller) view.Presenter`:
- Single entry presenter titled `"Bandeja"`.
- Uses `Item()` method on `AlertRecord` displaying Subject, Scope, and SourceModule if present.
- Provides operations `list_alerts`, `resolve_alert`, `mark_alert_seen`, `raise_manual_alert`.

## Stage 4 — Spanish Documentation & Comments

- `README.md`: Rewrite in Spanish explaining the module purpose, entities (`AlertRecord`, `AlertDelivery`), operations table, and example wiring.
- `docs/ARCHITECTURE.md`: Complete architecture doc in Spanish covering origin tracking, seen status, manual alerts, and integration with `notify.Registry`.
- `lang.json`: Run `langc sync .` and ensure Spanish translations for all text keys.

## Stage 5 — Tests (`tests/`)

- Test `TestAlertOriginStored`: `notify.Raise` with `Source: notify.Ref{Type: "supply_manager", ID: "item-1"}` → stored `AlertRecord` has matching `SourceModule` and `SourceId`.
- Test `TestManualAlertCreated`: `RaiseManual` creates an alert with `CreatedBy` set and delivers to assigned recipients.
- Test `TestMarkSeenAndUnseenCount`: Raise alert delivered to recipient R1 → `UnseenCount(R1)` is 1 → `MarkSeen(alert, R1)` → `UnseenCount(R1)` is 0.
- Test `TestTenantIsolation`: Recipient of tenant T2 cannot see or count unseen alerts of tenant T1.

## Delivery check

```bash
go mod tidy && ormc && langc sync . && gotest
```

All green: vet ✅, race ✅, tests ✅.

## Stages

| # | What | Files |
|---|---|---|
| 1 | Models & ORM | `model.go`, `model_orm.go` |
| 2 | Logic & Operations | `module.go`, `queries.go`, `ops.go` |
| 3 | Inbox View | `view.go` |
| 4 | Spanish Docs & Comments | `README.md`, `docs/ARCHITECTURE.md`, `lang.json` |
| 5 | Tests | `tests/alert_test.go`, `tests/pipeline_test.go` |

## Executor notes
- `seen_at` in `AlertDeliveryModel` initially had `OmitEmpty: true` configured per Stage 1 docs, which caused it to omit inserting `0` values. Removed `OmitEmpty: true` so ORM explicitly matches `.Eq(0)` correctly.
- Added `personWithID` to test rig so explicit `RecipientId`s can be passed to tests.
