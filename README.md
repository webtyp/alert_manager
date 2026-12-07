<img src="docs/img/badges.svg">

# alert_manager

## Por qué existe

Guarda los avisos de un inquilino (`alert_record`) y los entrega a las personas de cada área por los canales que el inquilino configuró con `webtyp.com/notify`; cada entrega queda en `alert_delivery`, que es también la bandeja de cada persona.

- **Sin** este módulo: cada app escribe sus operaciones a mano (`list_*`, `save_*`, `raise_manual_alert`, `mark_alert_seen`), su permiso, su evento y su reintento.
- **Con** este módulo: [`definition.go`](definition.go) declara `Allow`, `Rules` y `ExternalCalls`; `crud` guarda, valida, publica y reintenta; el módulo solo escribe sus reglas (`rule_*.go`) y llamadas (`call_*.go`).

## Antes de empezar

- Una base `orm` (servidor) o `storage/mem` (demo y pruebas) y las tablas de [`migrate`](migrate/migrate.go).
- Un `*notify.Registry` con los controladores de canal que la app ofrece.
- La cola de llamadas externas de la app (`appkit.NewCallQueue`): la entrega de un aviso manual corre en segundo plano.

## Paso a paso

```go
reg := &notify.Registry{}
_ = reg.RegisterDriver(email.Driver{})
mod, err := alertmanager.New(db, alertmanager.Deps{IDs: ids, Registry: reg, TenantID: "clinica"})
// crud monta las operaciones; la pantalla es ui.Screens(caller)
```

| Operación (`router.Operation`) | Hace |
|---|---|
| `alert_channel`, `alert_channel_setting`, `alert_rule`, `alert_assignment`: `read`, `create`, `update`, `delete` | Canales, su configuración, qué código va por qué canal y quién recibe cada área |
| `alert_record.read` | Bandeja de avisos |
| `alert_record.create` | Aviso manual; pide la llamada `Deliver` (en segundo plano) |
| `alert_record.update` con `resolved_at` | Resuelve un aviso (la hora la pone el servidor) |
| `alert_delivery.read` | Registro de envíos |
| `alert_delivery.update` con `seen_at` | Solo su destinatario lo marca como visto |
| `alert_channel_reload.create` | Recarga canales y reglas (llamada `Reload`, espera la respuesta) |
| lectura de `scope_summary`, `health`, `unseen_count_result` | Resumen por área, salud de la configuración y avisos no vistos de quien llama |

La demo se abre con `webtyp` en la raíz del módulo: [`seed.Demo`](seed/demo.go).

## Mapa de la documentación

| Documento | Contenido |
|---|---|
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Reglas del módulo frente a la persistencia de `crud` |
| [docs/TESTS.md](docs/TESTS.md) | Reglas protegidas y su prueba |
| [docs/LAST_PLAN_EXECUTED.md](docs/LAST_PLAN_EXECUTED.md) | El plan ejecutado más reciente |
