<img src="docs/img/badges.svg">
# alert_manager

Este módulo almacena los avisos (`AlertRecord`) y gestiona su entrega (`AlertDelivery`) a través de canales configurados con `webtyp.com/notify`.
Proporciona una vista principal ("Bandeja") para ver los avisos, filtrarlos por estado, y permite registrar si un destinatario específico ha visto un aviso (estado "visto").

## Entidades principales

- `AlertRecord`: Representa un aviso emitido. Puede ser generado automáticamente por el sistema (con un origen registrado en `source_module` y `source_id`) o manualmente por un usuario (`created_by`).
- `AlertDelivery`: Representa el intento de entrega de un aviso a un destinatario a través de un canal. Registra si la entrega fue exitosa y la fecha en que el destinatario vio el aviso (`seen_at`).

## Operaciones

| Operación | Descripción |
|---|---|
| `raise_manual_alert` | Permite a un usuario emitir un aviso manual especificando área, asunto, nivel y detalle. |
| `mark_alert_seen` | Marca todas las entregas de un aviso como vistas por un destinatario. |
| `unseen_count` | Devuelve el número de avisos no vistos por un destinatario en un módulo específico o en todos los módulos. |
| `resolve_alert` | Marca un aviso como resuelto, guardando la fecha de resolución. |
| `list_alerts`, `list_channels`, `list_settings`, `list_rules`, `list_assignments`, `list_deliveries` | Recuperan listas paginadas de entidades ordenadas por su identificador único. Utilizan `view.ListArgs` (con parámetros limit, after y search) y el filtrado se hace desde el servidor. |

## Listas paginadas y búsqueda en el servidor

Todas las listas del módulo cargan los datos según lo especificado en su `view.Page` (por defecto `view.All` o `view.Page{First: 50, Size: 50, More: true}`) y la búsqueda se realiza del lado del servidor. El cliente envía `view.ListArgs` para solicitar una página, indicando el registro anterior a continuar (`after`) y el filtro de texto (`search`).

## Integración

El módulo se integra con `notify.Registry` para cargar canales de notificación y reglas de enrutamiento. Al recibir un evento, el módulo almacena el aviso, lo asocia con las personas responsables de esa área (`scope`) e intenta entregarlo a través de los canales configurados.

## Cambios del review 2026-10-29

* **Errores**: Usamos `rpc.WriteError` y tipado fuerte a través de `model.NotFound`, `model.Conflict`, `model.Invalid`.
* **Permisos**: Declarados por tabla mediante `model.ResourceOf(&AlertChannelModel)`, eliminando constantes hardcodeadas.
* **Operaciones**: Guardar y borrar pantallas utilizan `view.MountSave` y `view.MountDelete`.
* **Base de datos**: Las claves foráneas de las tablas de este módulo (como `channel_id` y `alert_id`) están correctamente declaradas con `Ref` apuntando a su `model.Definition`.

## Migración

El módulo migra sus tablas llamando a `migrate.Migrate`, que usa `ddl.Sync` para asegurar que las columnas nuevas también se agreguen a las tablas existentes, según este diagrama de flujo: https://github.com/webtyp/ddl/blob/main/docs/diagrams/SYNC_FLOW.md
