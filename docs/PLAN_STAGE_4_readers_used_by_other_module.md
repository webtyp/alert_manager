← [Stage 3](PLAN_STAGE_3_generate_then_write_the_rule.md) | Next → [Stage 5](PLAN_STAGE_5_browser_side.md)

> Read AGENTS.md and the index `PLAN.md` (rules, tables, external calls) first. Commit when this stage compiles.

## Stage 4 — readers used by other modules

Signatures of every exported reader stay (other modules and apps call them). Bodies read through `m.store` (`ReadOne`, `ReadAll` with `crud.Query`), never `m.db` directly; a `tenantID` parameter different from the module's tenant answers «not found» (`found=false` / empty, `err=nil`). `Handle(a notify.Alert)` (event path, not a crud operation) builds the `AlertRecord` as today, writes it with `m.store.Create(&rec)` (error → `m.setRuntimeErr(err); return`) and then calls `m.deliver(rec)` (error → `m.setRuntimeErr(err)`). Keep `Start`, `Stop`, `Reload`, `Handle`, `RaiseManual`, `MarkSeen`, `UnseenCount`, `ListChannels`, `ListSettings`, `ListRules`, `ListAssignments`, `ListAlerts`, `ResolveAlert`, `ListDeliveries`, `Summary`, `Health`.
