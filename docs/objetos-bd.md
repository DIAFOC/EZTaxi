# Objetos de base de datos implementados

Todos los objetos se crean con los scripts de [`db/`](../db) aplicados por
`taxi-setup`. La cuenta administradora sólo se usa para preparar el esquema y las
cuentas; la aplicación opera con `taxi_operador` o `taxi_consulta`.

## 1. Cuentas y privilegios

| Cuenta | Uso | Privilegios |
|---|---|---|
| administrador (`root` o cuenta indicada a `taxi-setup`) | Sólo preparación/DDL. | Crear base/usuarios/objetos. No se configura en la app. |
| `taxi_operador` | Operación diaria. | `SELECT` en 13 vistas; `EXECUTE` en procedimientos de negocio y funciones de informe. Sin permisos sobre tablas base ni sobre `mysql.*`. |
| `taxi_consulta` | Consulta/RBAC de sólo lectura. | `SELECT` en vistas; `EXECUTE` en funciones de informe. Sin procedimientos de escritura. |

Los grants se generan con `db/07_app_users.sql.template` y se sustituyen en
tiempo de preparación. No hay contraseñas en el repositorio. Evidencia de que las
tablas base, `mysql.*` y `CREATE DATABASE` están denegados: P02.

## 2. Vistas y uso desde el programa

| Vista | Contenido | Uso en el programa |
|---|---|---|
| `vw_clientes` | Clientes y resumen de viajes/último viaje. | Listados, búsqueda y detalle de cliente. |
| `vw_conductores` | Conductores, estado operativo y resumen. | Listados, historial y disponibilidad. |
| `vw_disponibilidad_conductores` | Conductores activos/disponibles y sin viaje en curso. | Menú de asignación. |
| `vw_vehiculos` | Vehículos, estado y resumen. | Listados, historial y disponibilidad. |
| `vw_disponibilidad_vehiculos` | Vehículos disponibles. | Menú de asignación. |
| `vw_tarifas` | Tarifas de referencia. | Listado y selección de tarifa. |
| `vw_viajes_detalle` | Detalle legible con cliente/contacto, conductor, vehículo, tarifa, estado, pago y total por función. | Búsquedas, detalle, historiales y reportes. |
| `vw_viajes_pendientes_asignacion` | Viajes `SOLICITADO`. | Menú de viajes y reporte 1. |
| `vw_viajes_en_curso` | Viajes `EN_CURSO`. | Menú de viajes y reporte 2. |
| `vw_viajes_pendientes_cobro` | Completados sin pago. | Menú de pagos y reporte 3. |
| `vw_viajes_conductores` | Una fila por viaje asignado con pago. | Informe de desempeño por conductor. |
| `vw_pagos_detalle` | Pago con viaje, cliente, conductor y vehículo. | Consulta de pagos. |
| `vw_ingresos_por_dia` | Ingresos por fecha y método. | Reporte de ingresos diarios/por periodo. |

Las vistas se crean con `SQL SECURITY DEFINER` para que la cuenta de aplicación
sólo necesite `SELECT` sobre la vista, no sobre las tablas base.

## 3. Procedimientos almacenados y uso

| Procedimiento | Operación | Programa |
|---|---|---|
| `sp_cliente_crear`, `sp_cliente_actualizar`, `sp_cliente_retirar`, `sp_cliente_reactivar` | Alta, modificación, retiro lógico y reactivación de clientes; valida teléfono, nombre y viajes activos. | Menú Clientes. |
| `sp_conductor_crear`, `sp_conductor_actualizar`, `sp_conductor_disponibilidad`, `sp_conductor_retirar`, `sp_conductor_reactivar` | CRUD lógico de conductores y disponibilidad; licencia única. | Menú Conductores. |
| `sp_vehiculo_crear`, `sp_vehiculo_actualizar`, `sp_vehiculo_disponibilidad`, `sp_vehiculo_retirar`, `sp_vehiculo_reactivar` | CRUD lógico de vehículos; placa normalizada, unicidad activa y capacidad. | Menú Vehículos. |
| `sp_tarifa_crear`, `sp_tarifa_actualizar` | Tarifas de referencia; no alteran viajes. | Menú Tarifas. |
| `sp_viaje_crear` | Alta de solicitud, valida contacto, origen/destino, modalidad, fecha, pasajeros y tarifa. | Viajes → Registrar solicitud. |
| `sp_viaje_actualizar` | Edición sólo en `SOLICITADO`; conserva coherencia. | Viajes → Editar solicitud. |
| `sp_viaje_asignar` | Bloquea filas, valida disponibilidad, capacidad, estado y traslape; transacción. | Viajes → Asignar. |
| `sp_viaje_actualizar_estado` | Transiciones válidas; inicia/completa/cancela; transacción. | Viajes → Iniciar/Completar/Cancelar. |
| `sp_pago_registrar` | Valida viaje completado, pago único e importe exacto; transacción. | Pagos → Registrar pago. |

Cada procedimiento emite errores con `SIGNAL SQLSTATE '45000'` y mensajes en
español. La aplicación transforma el error 1644 en el mensaje para el operador.
Las evidencias P03, P05, P07, P09, P12 y P14 demuestran altas, modificaciones,
asignaciones, cambios de estado y pago realizados mediante procedimientos.

## 4. Funciones almacenadas

| Función | Resultado | Uso |
|---|---|---|
| `fn_total_cobrado_viaje(id)` | Suma de pagos del viaje, 0 si no hay. | Usada dentro de `vw_viajes_detalle`; se muestra en el detalle. |
| `fn_ingresos_periodo(desde, hasta)` | Suma cobrada inclusiva, 0 si no hay pagos. | Informes de ingresos diarios/por periodo. |
| `fn_viajes_completados_conductor(id, desde, hasta)` | Número de viajes `COMPLETADO`, no cancelados. | Informe por conductor. |
| `fn_ingresos_conductor_periodo(id, desde, hasta)` | Ingresos cobrados del conductor. | Informe por conductor. |
| `fn_normalizar_telefono`, `fn_normalizar_placa` | Normalización determinista. | Procedimientos y consistencia. |

La comparación con cálculo manual está en P17; el informe por conductor y su
doble comprobación vista/función están en P19.

## 5. Triggers: evento, acción y prueba

| Trigger | Evento | Qué valida/modifica | Prueba |
|---|---|---|---|
| `trg_viajes_before_insert` | `BEFORE INSERT` en `viajes`. | Un viaje nuevo debe nacer `SOLICITADO`, sin recursos, sin pago y con tarifa. | Seed y P07/P08. |
| `trg_viajes_before_update` | `BEFORE UPDATE` en `viajes`. | Transiciones válidas; tarifa/recursos/contacto inmutables después de asignar; coherencia de estado/fechas; `pagado` sólo con pago; no cancelar con pago. | P12, P15, P16. |
| `trg_viajes_after_update` | `AFTER UPDATE` en `viajes`. | Al pasar a `EN_CURSO`, `disponible=0` para conductor/vehículo; al pasar a `COMPLETADO`/`CANCELADO`, los libera. | P12 muestra `EN VIAJE`; el flujo completo libera. |
| `trg_pagos_before_insert` | `BEFORE INSERT` en `pagos`. | Sólo viaje `COMPLETADO`, pago único, importe exacto, método válido. | P14, P15, P16. |
| `trg_pagos_after_insert` | `AFTER INSERT` en `pagos`. | Marca `viajes.pagado=1`. | P14 y P23 (persistencia). |
| `trg_clientes_before_delete` | `BEFORE DELETE` en `clientes`. | Impide borrado físico; conserva historial. | Garantía de historial; retiro lógico P20 (conductores/vehículos) y prueba de retiro de cliente en el seed. |
| `trg_conductores_before_delete` | `BEFORE DELETE` en `conductores`. | Igual. | P20. |
| `trg_vehiculos_before_delete` | `BEFORE DELETE` en `vehiculos`. | Igual. | P20. |
| `trg_viajes_before_delete` | `BEFORE DELETE` en `viajes`. | Impide borrar historial. | Garantía de historial. |
| `trg_pagos_before_delete` | `BEFORE DELETE` en `pagos`. | Impide borrar cobros. | Garantía de historial. |

### Consistencia transaccional

`sp_viaje_asignar`, `sp_viaje_actualizar_estado`, `sp_viaje_actualizar` y
`sp_pago_registrar` abren transacción y usan `ROLLBACK` + `RESIGNAL` ante error.
El pago inserta una fila y el trigger `AFTER INSERT` actualiza el viaje en la misma
transacción; si algo falla, no queda viaje pagado sin pago ni pago sin viaje.
P21 demuestra que una falla deja el viaje `SOLICITADO`/sin asignación o el viaje
`PENDIENTE DE COBRO`/sin pago, sin estados parciales.

## 6. Datos de ejemplo

`db/06_seed.sql` carga tarifas, clientes, conductores, vehículos y diez viajes en
todos los estados. Incluye un cliente, conductor y vehículo retirados con historial,
un viaje en curso (que activa el trigger de disponibilidad), uno asignado a futuro,
pendientes de asignación, pendientes de cobro, pagados/cancelados y un cambio de
tarifa posterior a un viaje para demostrar la conservación del importe.
