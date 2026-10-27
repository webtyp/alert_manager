---
PLAN: "feat: migrate ui to view.Screen and drop layout dependency"
TAG: v0.1.16
EXECUTOR: jules
REVIEWER: none
STATUS: review
SESSION: 9018330869496391184
PR: https://github.com/veltylabs/alert_manager/pull/2
REVIEWED_COMMIT: af0dbd9666567ba31ccc360e42b8a0360240c8f6
---

> Read AGENTS.md at the repo root before any change.

# Migración de UI a view.Screen y eliminación de dependencia webtyp/layout

## Ecosystem search

- `webtyp.com/view` (`v0.6.45`): define el contrato de pantalla declarativa `view.Screen`, `view.Presenter`, `view.WithDescription`, `view.WithTitle`, y el validador `Screen.Validate()`.
- `veltylabs/alert_manager`: actualmente exporta `ui.Browser(...) (platformd.UIModule, error)` importando `webtyp.com/layout/platformd`, `crudview`, forzando a este módulo a acoplarse con librerías de chasis visual y renderizado.

## Design gate

1. **Prior art**: `webtyp/view` v0.6.44 introdujo `view.Screen` como el contrato único para que los módulos declaren qué muestran como datos puros, sin importar renderizadores ni chasis.
2. **Novice-name test**: `ui.Screens(caller router.Caller) []view.Screen` devuelve las pantallas que ofrece este módulo al menú de la aplicación.
3. **Complexity ledger**: Elimina `webtyp.com/layout` (y sus dependencias indirectas) de `go.mod`.
4. **Where it belongs**: `ui.Screens` vive en `github.com/veltylabs/alert_manager/ui`. Los constructores de Presenter viven en la raíz de `alertmanager`.
5. **What it deletes**: Borra `ui.Browser` y el require de `webtyp.com/layout` en `go.mod`.

## Tools

```bash
go install webtyp.com/devflow/cmd/gotest@latest
go install webtyp.com/lang/cmd/langc@latest
go get webtyp.com/view@v0.6.45
go get webtyp.com/router@v0.4.8
```

## APIs used

| Symbol | Signature | Tag | File |
|---|---|---|---|
| `view.Screen` | `type Screen struct { ID string; Label lang.Text; Icon string; Permission model.Resource; Presenter Presenter; Lookups []Lookup; Help lang.Text; Children []Screen }` | `webtyp.com/view v0.6.45` | `screen.go:35` |
| `view.Presenter` | `type Presenter interface { ... }` | `webtyp.com/view v0.6.45` | `presenter.go:12` |
| `view.WithTitle` | `func WithTitle(title string) Option` | `webtyp.com/view v0.6.45` | `view.go:124` |
| `view.WithDescription` | `func WithDescription(d lang.Text) Option` | `webtyp.com/view v0.6.45` | `view.go:138` |
| `view.New` | `func New(l Lister, record model.Model, opts ...Option) Presenter` | `webtyp.com/view v0.6.45` | `view.go:147` |
| `router.Caller` | `type Caller interface { Call(op string, args Encodable, out Decodable, done func(error)); Dispatch(op string, args Encodable) }` | `webtyp.com/router v0.4.8` | `router.go` |

## Deletions

- `ui.Browser` en `ui/browser.go`. Criterio: `grep -rn "func.*Browser(" ui/` -> vacío.
- Todo import de `webtyp.com/layout` en el repositorio. Criterio: `grep -rn "webtyp.com/layout" .` -> vacío.

---

## Stage 1: Soportar view.Option en constructores de Presenter

En `view.go`:
Permitir que los constructores de Presenter (`NewChannelView`, `NewSettingView`, `NewRuleView`, `NewAssignmentView`, `NewAlertView`, `NewDeliveryView`) reciban `opts ...view.Option` para configurar descripciones u opciones adicionales.

Reemplazar `view.go`:

```go
package alertmanager

import (
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
)

const (
	titleChannels    = "Channels"
	titleSettings    = "Channel settings"
	titleRules       = "Rules"
	titleAssignments = "People to notify"
	titleAlerts      = "Alerts"
	titleDeliveries  = "Deliveries"
)

// Item projects a record as a view.Item: the label of a row and its secondary text.
func (m *AlertChannel) Item() view.Item {
	return view.Item{ID: m.Id, Label: m.Name, Description: m.Kind}
}
func (m *AlertChannelSetting) Item() view.Item {
	return view.Item{ID: m.Id, Label: m.Key, Description: m.Value}
}
func (m *AlertRule) Item() view.Item {
	return view.Item{ID: m.Id, Label: m.Code, Description: m.ChannelName}
}
func (m *AlertAssignment) Item() view.Item {
	return view.Item{ID: m.Id, Label: m.Name, Description: m.Scope}
}
func (m *AlertRecord) Item() view.Item {
	desc := m.Scope
	if m.SourceModule != "" {
		if desc != "" {
			desc += " — " + m.SourceModule
		} else {
			desc = m.SourceModule
		}
	}
	return view.Item{ID: m.Id, Label: m.Subject, Description: desc}
}
func (m *AlertDelivery) Item() view.Item {
	return view.Item{ID: m.Id, Label: m.RecipientName, Description: m.Channel}
}

// NewChannelView builds the Presenter of the channels.
func NewChannelView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListChannels, Save: OpUpsertChannel, Update: OpUpdateChannel, Delete: OpDeleteChannel},
		func() model.ModelSlice { return &AlertChannelList{} })
	allOpts := append([]view.Option{view.WithTitle(titleChannels)}, opts...)
	return view.New(b, &AlertChannel{}, allOpts...)
}

// NewSettingView builds the Presenter of the channel settings.
func NewSettingView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListSettings, Save: OpUpsertSetting, Update: OpUpdateSetting, Delete: OpDeleteSetting},
		func() model.ModelSlice { return &AlertChannelSettingList{} })
	allOpts := append([]view.Option{view.WithTitle(titleSettings)}, opts...)
	return view.New(b, &AlertChannelSetting{}, allOpts...)
}

// NewRuleView builds the Presenter of the rules.
func NewRuleView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListRules, Save: OpUpsertRule, Update: OpUpdateRule, Delete: OpDeleteRule},
		func() model.ModelSlice { return &AlertRuleList{} })
	allOpts := append([]view.Option{view.WithTitle(titleRules)}, opts...)
	return view.New(b, &AlertRule{}, allOpts...)
}

// NewAssignmentView builds the Presenter of the people to notify.
func NewAssignmentView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListAssignments, Save: OpUpsertAssignment, Update: OpUpdateAssignment, Delete: OpDeleteAssignment},
		func() model.ModelSlice { return &AlertAssignmentList{} })
	allOpts := append([]view.Option{view.WithTitle(titleAssignments)}, opts...)
	return view.New(b, &AlertAssignment{}, allOpts...)
}

// NewAlertView builds the read-only Presenter of the inbox.
func NewAlertView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{
			Module: ModelName,
			List: OpListAlerts,
			Actions: []view.Action{
				{Op: OpResolveAlert},
				{Op: OpMarkAlertSeen},
				{Op: OpRaiseManualAlert},
			},
		},
		func() model.ModelSlice { return &AlertRecordList{} })
	allOpts := append([]view.Option{view.WithTitle("Bandeja")}, opts...)
	return view.New(b, &AlertRecord{}, allOpts...)
}

// NewDeliveryView builds the read-only Presenter of the delivery log.
func NewDeliveryView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: ModelName, List: OpListDeliveries},
		func() model.ModelSlice { return &AlertDeliveryList{} })
	allOpts := append([]view.Option{view.WithTitle(titleDeliveries)}, opts...)
	return view.New(b, &AlertDelivery{}, allOpts...)
}
```

---

## Stage 2: Declarar ui.Screens sin dependencias de layout

En `ui/browser.go`:
Eliminar `Browser`.
Implementar `Screens(caller router.Caller) []view.Screen` como un grupo raíz con sus 6 pantallas hijas.

Reescribir `ui/browser.go`:

```go
package ui

import (
	alertmanager "github.com/veltylabs/alert_manager"
	"webtyp.com/lang"
	"webtyp.com/router"
	"webtyp.com/view"
)

const (
	descAlertsGroup lang.Text = "Alert system: inbox, notification channels, routing rules and deliveries."
	descAlerts      lang.Text = "Inbox of generated system alerts and notifications."
	descChannels    lang.Text = "Configured notification channels (e.g., email, SMS, push, webhook)."
	descSettings    lang.Text = "Specific configuration values and credentials for each channel."
	descRules       lang.Text = "Rules that trigger notifications based on system events."
	descAssignments lang.Text = "Recipients and staff members assigned to receive alerts."
	descDeliveries  lang.Text = "Audit log of dispatched notifications and delivery statuses."
)

// Screens declara las pantallas que este módulo ofrece al menú de la app.
func Screens(caller router.Caller) []view.Screen {
	return []view.Screen{{
		ID:    ID,
		Label: Label,
		Icon:  string(IconAlert),
		Help:  descAlertsGroup,
		Children: []view.Screen{
			{
				ID:         ID + ".alerts",
				Label:      "Alertas",
				Icon:       string(IconAlerts),
				Permission: "alert_record",
				Presenter:  alertmanager.NewAlertView(caller, view.WithDescription(descAlerts)),
			},
			{
				ID:         ID + ".channels",
				Label:      "Canales",
				Icon:       string(IconChannels),
				Permission: "alert_channel",
				Presenter:  alertmanager.NewChannelView(caller, view.WithDescription(descChannels)),
			},
			{
				ID:         ID + ".settings",
				Label:      "Ajustes de canal",
				Icon:       string(IconSettings),
				Permission: "alert_channel_setting",
				Presenter:  alertmanager.NewSettingView(caller, view.WithDescription(descSettings)),
			},
			{
				ID:         ID + ".rules",
				Label:      "Reglas",
				Icon:       string(IconRules),
				Permission: "alert_rule",
				Presenter:  alertmanager.NewRuleView(caller, view.WithDescription(descRules)),
			},
			{
				ID:         ID + ".assignments",
				Label:      "Responsables",
				Icon:       string(IconAssignments),
				Permission: "alert_assignment",
				Presenter:  alertmanager.NewAssignmentView(caller, view.WithDescription(descAssignments)),
			},
			{
				ID:         ID + ".deliveries",
				Label:      "Envíos",
				Icon:       string(IconDeliveries),
				Permission: "alert_delivery",
				Presenter:  alertmanager.NewDeliveryView(caller, view.WithDescription(descDeliveries)),
			},
		},
	}}
}
```

---

## Stage 3: Actualizar pruebas unitarias

Actualizar las pruebas en `tests/` para verificar `ui.Screens(caller)`:
- `len(screens) == 1`
- `screens[0].Validate() == nil`
- `screens[0].ID == ui.ID`
- `len(screens[0].Children) == 6`
- Cada hijo valida con `c.Validate() == nil` y tiene `Permission != ""`.
- Asegurar que ningún archivo de prueba importe `webtyp.com/layout`.

---

## Stage 4: Limpieza de dependencias en go.mod y verificación

Ejecutar:
```bash
go mod tidy
```

Verificar que:
1. `grep "webtyp.com/layout" go.mod` retorna vacío.
2. `grep "webtyp.com/layout" go.sum` retorna vacío.
3. `grep -rn "webtyp.com/layout" .` retorna vacío.

Ejecutar la suite de pruebas completa:
```bash
gotest
```

---

## Stage 5: Documentación y regla de idioma en veltylabs

1. En `AGENTS.md` y `README.md`, reemplazar referencias a `ui.Browser(...) (platformd.UIModule, error)` por `ui.Screens(caller router.Caller) []view.Screen`.
2. Ejecutar `langc sync .` y verificar 0 errores.

---

## Stages table

| Etapa | Archivos modificados | Qué hace |
|---|---|---|
| Stage 1 | `view.go` | Agrega `opts ...view.Option` a constructores de Presenter |
| Stage 2 | `ui/browser.go` | Exporta `ui.Screens` y elimina imports de `layout` |
| Stage 3 | `tests/` | Valida `ui.Screens` y remueve dependencias de `layout` |
| Stage 4 | `go.mod`, `go.sum` | `go mod tidy` y ejecución de `gotest` |
| Stage 5 | `AGENTS.md`, `README.md`, `lang.json` | Actualiza documentación en español y sincroniza `langc` |

## Delivery check

1. `grep -rn "webtyp.com/layout" .` retorna vacío.
2. `gotest` pasa con 0 fallos de compilación, 0 fallos de tests y cobertura verificada.
3. `langc sync .` pasa sin errores.
4. El PR se abre inmediatamente al pasar estas comprobaciones.

## Executor notes

- No references to `ui.Browser(...) (platformd.UIModule, error)` were found in `AGENTS.md` and `README.md`. Thus, they were not modified.
- `web/client.go` was updated to remove `webtyp.com/layout` and correctly implements the `ui.Screens` structure.
- `view.Action` labels needed to be specified in `view.go` to avoid `gotest` runtime validation panics ('Action.Label is required'). This was addressed successfully.
## Executor notes

- No references to `ui.Browser(...) (platformd.UIModule, error)` were found in `AGENTS.md` and `README.md`. Thus, they were not modified.
- `web/client.go` was updated to remove `webtyp.com/layout` and correctly implements the `ui.Screens` structure.
- `view.Action` labels needed to be specified in `view.go` to avoid `gotest` runtime validation panics ('Action.Label is required'). This was addressed successfully.