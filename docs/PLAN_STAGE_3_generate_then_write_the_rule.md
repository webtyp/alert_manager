← [Stage 2](PLAN_STAGE_2_module_go.md) | Next → [Stage 4](PLAN_STAGE_4_readers_used_by_other_module.md)

> Read AGENTS.md and the index `PLAN.md` (rules, tables, external calls) first. Commit when this stage compiles.

## Stage 3 — generate, then write the rules & external calls

1. Delete `ops.go`, `crud.go`, `queries.go`, `model_crud.go`, `model_orm.go` and `definition_crud.go` (those that exist). Run `definitionc`: it writes one `definition_gen.go` (the types, schemas, external call types `AlertChannelReloadReload`, `AlertRecordDeliver`, and on `Module`, `ModelName()`, `Definition()`, `MountOperations()`) and the skeletons:
   - `rule_<entity>_<verb>.go` for every action declared `AddMyBusinessRule`.
   - `call_<entity>_<call>.go` for every call in `ExternalCalls`.
2. Add `store.go`: for each table of «Tables, stores and rules» that has a Store, `// Store<Entity> is the store of <entity>.` `func (m *Module) Store<Entity>() crud.Store { return m.store }`.
3. Fill each rule skeleton:
   - Create of `AlertChannelReload`: `return crud.ApplyAndPublish(AlertChannelReloadReload{}), nil`.
   - Create of `AlertRecord`: `return crud.ApplyAndPublish(AlertRecordDeliver{}), nil`.
   - Rejection: `return crud.RuleAnswer{}, err`.
4. Fill each `call_<entity>_<call>.go` skeleton (the receiver `p` is the stored row; field names are the ones `definitionc` wrote in `definition_gen.go`):

```go
// call_alert_channel_reload_reload.go
func (p *AlertChannelReload) Reload(a crud.CurrentUser, m *Module, key crud.IdempotencyKey) (crud.FieldsToSave, error) {
	if err := m.Reload(p.TenantId); err != nil {
		return nil, err
	}
	p.Status = ReloadDone
	return crud.Fields("status"), nil
}

// call_alert_record_deliver.go — runs in the background: `a` is empty, never read it.
func (p *AlertRecord) Deliver(a crud.CurrentUser, m *Module, key crud.IdempotencyKey) (crud.FieldsToSave, error) {
	return nil, m.deliver(*p)
}
```

   `m.deliver(rec AlertRecord) error` (new, in `module.go`) is the delivery loop that `Handle` and `RaiseManual` repeat today (`channelsFor`, `assigneesOf`, `recordDelivery`, `m.reg.Deliver`), moved into one function: when there are no people it records the delivery with `ErrNoAssignee` and returns nil; any error of `channelsFor`/`assigneesOf` is returned. Delete the two copies.
Delete every `Op*` constant, `res*`/`Resource*` variable, every `op*` handler, every `view.MountSave`/`view.MountDelete`/`reg.Operation` call and the `webtyp.com/router`, `webtyp.com/rpc` imports that only they used (`grep -rn "reg.Operation\|view.MountSave\|view.MountDelete\|router.Context\|rpc.WriteError" --include=*.go . | grep -v _test` → empty).
