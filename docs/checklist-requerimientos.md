# Checklist de cumplimiento del requerimiento

Mapa rápido entre lo solicitado y su implementación/evidencia.

## Necesidades funcionales

| Requerimiento | Implementación | Evidencia |
|---|---|---|
| 3.1 Clientes: alta, consulta, modificación, retiro, búsqueda, historial, ocasional. | Tabla `clientes`, procedimientos `sp_cliente_*`, menú Clientes, `vw_clientes`, `id_cliente` nullable en viajes. | P03, P04, P07, CRUD extra. |
| 3.2 Conductores/vehículos: CRUD lógico, licencia/placa/capacidad, disponibilidad, historial, no duplicar placa activa. | Tablas, procedimientos, `placa_activa` única, triggers de disponibilidad, `vw_conductores`, `vw_vehiculos`. | P05, P06, P09, P10, P12, P20. |
| 3.3 Solicitudes/viajes: inmediato/programado, ocasional, asignación, tarifa, estados, traslape, detalle, búsqueda. | `viajes`, `sp_viaje_*`, `vw_viajes_detalle`, ventana de 60 min, trigger de estados. | P07, P08, P09–P13, P21, P22. |
| 3.4 Pagos/informes: pago único, validaciones, pendientes, ingresos, conductor. | `pagos`, `sp_pago_registrar`, triggers, vistas y funciones de informe. | P14–P19. |

## Reglas de negocio

| Regla | Implementación | Evidencia |
|---|---|---|
| Viaje completo y válido. | CHECKs, procedimientos y triggers. | P07/P08. |
| Asignación válida y capacidad. | `sp_viaje_asignar`, trigger de coherencia, `vw_disponibilidad_*`. | P09/P10. |
| Sin traslapes de 60 min. | Comprobación por conductor y vehículo en procedimiento. | P11. |
| Importes no negativos y pago exacto. | CHECKs, `sp_pago_registrar`, trigger de pago. | P14/P15/P16. |
| Sólo viaje completado se paga. | Procedimiento y trigger. | P14/P15/P16. |
| Estados coherentes. | Trigger `trg_viajes_before_update` + procedimiento. | P12. |
| Integridad referencial e historial. | FKs `RESTRICT`, retiro lógico, triggers de borrado. | P20/P21. |
| Mensajes comprensibles. | `SIGNAL` y traducción de errores. | Prácticamente todas las pruebas negativas. |
| Supuestos documentados. | [`supuestos.md`](./supuestos.md). | README/docs. |

## Entregables académicos

| Entregable | Ubicación |
|---|---|
| Base de datos completa y datos de ejemplo. | [`db/`](../db), `06_seed.sql`. |
| Diagrama E-R y decisiones. | [`diagrama-er.md`](./diagrama-er.md). |
| Programa CRUD y menú. | [`cmd/taxi-central`](../cmd/taxi-central), [`internal/ui`](../internal/ui). |
| Consultas e informes desde el programa. | Menú 6 y vistas/funciones. |
| Pruebas, evidencias e instrucciones. | [`matriz-pruebas.md`](./matriz-pruebas.md), [`evidencias/`](./evidencias), [`README.md`](../README.md). |
| Demostración del flujo completo. | Sección “Flujo de demostración” del README. |

## Requisitos técnicos de base de datos

| Requisito | Implementación | Evidencia |
|---|---|---|
| 6.1 Usuario de aplicación/RBAC, sin root. | `taxi_operador`, `taxi_consulta`, grants mínimos, `taxi-setup` separado. | P02. |
| 6.2 Vistas de detalle, disponibilidad e ingresos, usadas. | 13 vistas en `03_views.sql`, consumidas por `internal/store`. | P13/P18, README y [`objetos-bd.md`](./objetos-bd.md). |
| 6.3 Procedimientos de inserción/actualización, asignación y estado. | 21 procedimientos en `04_procedures.sql`; la app sólo escribe por ellos. | P03, P05, P07, P09, P12, P14, CRUD extra. |
| 6.4 Funciones de total por viaje e ingresos por periodo. | `02_functions.sql`; usadas en vistas e informes. | P17/P19. |
| 6.5 Triggers de pago, disponibilidad y consistencia. | `05_triggers.sql`; documentados con evento/acción/prueba. | P12, P14, P15, P20, [`objetos-bd.md`](./objetos-bd.md). |
| 6.6 Validación, consultas parametrizadas, transacciones, separación, sin tarjetas. | `internal/validation`, `internal/store`, transacciones en procedimientos, configuración local. | P02, P21, P22. |

## Documentación y empaquetado

| Elemento | Ubicación |
|---|---|
| README con instalación, ejecución y supuestos. | [`README.md`](../README.md). |
| Supuestos y regla de 60 minutos. | [`supuestos.md`](./supuestos.md). |
| Objetos de BD y triggers. | [`objetos-bd.md`](./objetos-bd.md). |
| Portabilidad en cinco distribuciones. | [`portabilidad.md`](./portabilidad.md). |
| Decisión OCI vs. AppImage. | [`empaquetado.md`](./empaquetado.md). |
| Matriz y resultados. | [`matriz-pruebas.md`](./matriz-pruebas.md). |
| Evidencias sin secretos. | [`evidencias/`](./evidencias). |

## Resultados globales

- Matriz P01–P23: **93 comprobaciones, 0 fallos**.
- CRUD adicional: **12 comprobaciones, 0 fallos**.
- Portabilidad distrobox (5 distribuciones): **20 comprobaciones, 0 fallos**.
- Pruebas unitarias Go: **aprobadas**; ver [`pruebas-unitarias.txt`](./evidencias/pruebas-unitarias.txt).
- OCI: construida y probada con MariaDB y volúmenes persistentes.
- AppImage CLI: construida y probada en host y Fedora 44.
- GUI local Fyne: pruebas headless aprobadas; AppImage GUI con OpenGL/DRI probada
  en host, Fedora y Mint con display compartido; ver [`gui.md`](./gui.md) y
  [`empaquetado-gui.txt`](./evidencias/empaquetado-gui.txt).

No se versionan contraseñas, datos reales ni artefactos binarios. La aplicación no
se conecta nunca como `root`; la preparación se ejecuta aparte con una cuenta
administradora y genera configuración local con permisos `0600`.
