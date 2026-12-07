# Arquitectura de alert_manager

Este documento describe la arquitectura y las decisiones de diseño del rediseño del módulo `alert_manager`.

## 1. Seguimiento del Origen (Origin Tracking)

Cada `AlertRecord` almacena la información de su origen reflejando la estructura de `notify.Ref`. Los campos `source_module` y `source_id` permiten saber qué módulo y qué entidad específica generaron el aviso.

## 2. Seguimiento de Estado "Visto" (Seen Status)

El estado de visualización se gestiona a nivel de destinatario en la entidad `AlertDelivery`. Cuando un usuario abre un aviso, el sistema actualiza el campo `seen_at` con la marca de tiempo actual (`time.NowUnix`). Esto permite obtener un recuento (`unseen_count`) preciso de avisos no leídos por usuario y por módulo, mejorando la experiencia en el menú de la aplicación.

## 3. Avisos Manuales (Manual Alerts)

Los usuarios generan avisos manuales creando un `alert_record`; la regla fija `code` = `manual_alert` y la llamada `Deliver` (en segundo plano) los entrega. Estos avisos registran el ID del creador en el campo `created_by` y dejan vacíos los campos de origen (`source_module` e `source_id`). Se distribuyen a los responsables del área (`scope`) especificada, al igual que los avisos automáticos.

## 4. Bandeja de Entrada Única

La vista principal del módulo es la "Bandeja" (`Inbox`), proporcionada por el presentador `NewAlertView`. Centraliza el acceso a los avisos, ofreciendo un único punto de entrada para visualizar la lista de alertas, filtrarlas por estado (abiertas o resueltas) y aplicar acciones como marcar como visto o resolver.

## 5. Integración con notify.Registry

El módulo aprovecha `webtyp.com/notify` para la entrega de alertas. Se suscriben eventos globales que alimentan la función `Handle`. El `notify.Registry` evalúa las reglas (`AlertRule`), resuelve los destinatarios (`AlertAssignment`), e intenta despachar el aviso a través de los canales (`AlertChannel`), registrando cada intento en la tabla de entregas (`AlertDelivery`).
