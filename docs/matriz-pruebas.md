# Matriz de pruebas P01–P23 — resultados

**Proyecto:** Sitio de Taxis Central
**Fecha de ejecución:** 2026-11-23
**Entorno:** Fedora 44 (host), MariaDB 10.11.19 en contenedor rootless, binario estático Go.
**Datos:** ficticios (`db/06_seed.sql`), sin datos personales reales ni contraseñas en las evidencias.

**Resultado global:** **93 comprobaciones automatizadas, 0 fallos.**
Resumen: [`evidencias/resumen-ejecucion.txt`](./evidencias/resumen-ejecucion.txt).
La ejecución se hace con `tests/matriz-pruebas.sh`; cada archivo de evidencia
contiene la salida real del programa y los encabezados de cada escenario.

| ID | Escenario y pasos | Resultado esperado (resumen) | Resultado obtenido / evidencia | Estado |
|---|---|---|---|---|
| P01 | Iniciar el programa con la configuración entregada. | Conecta con la cuenta de aplicación y muestra el menú. | `TAXI_CENTRAL_OK`; cuenta `taxi_operador@%`; menú principal; sin `root`. [Evidencia](./evidencias/P01.txt) | Aprobada |
| P02 | Revisar permisos y probar acceso ajeno/administrativo con la cuenta de aplicación. | Vistas permitidas; tablas base, `mysql.*` y `CREATE DATABASE` denegados; RBAC de consulta. | Probe: lectura de vistas OK; tabla base/mysql.*/CREATE DATABASE denegados; cuenta consulta no ejecuta procedimientos de escritura; grants visibles sin hash. [Evidencia](./evidencias/P02.txt) | Aprobada |
| P03 | Registrar un cliente obligatorio y consultarlo. | Se guarda una vez y se localiza con sus datos. | Cliente “Cliente Prueba P03”, ID 7, teléfono 5559001003; búsqueda por teléfono lo devuelve. [Evidencia](./evidencias/P03.txt) | Aprobada |
| P04 | Registrar un cliente sin dato obligatorio válido. | Rechazo comprensible; no se guarda registro incompleto. | Teléfono `123` rechazado con mensaje; búsqueda posterior no encuentra al cliente. [Evidencia](./evidencias/P04.txt) | Aprobada |
| P05 | Registrar conductor con licencia/contacto y vehículo con placa/capacidad válidos. | Ambos se guardan y consultan; placa activa no duplicada. | Conductor ID 7 (`LIC-P05-01`), vehículo ID 8 placa normalizada `TST9012`; filas visibles. [Evidencia](./evidencias/P05.txt) | Aprobada |
| P06 | Intentar placa duplicada activa y capacidad inválida. | Rechazo con motivo. | “Ya existe un vehículo activo con esa placa” y capacidad 9 rechazada; búsqueda posterior no encuentra el vehículo inválido. [Evidencia](./evidencias/P06.txt) | Aprobada |
| P07 | Registrar solicitud inmediata y programada, con contacto y origen/destino. | Conservan modalidad; puede existir ocasional sin cliente. | Viaje 11 inmediato ocasional y viaje 12 programado con cliente 4; modalidades y contactos correctos. [Evidencia](./evidencias/P07.txt) | Aprobada |
| P08 | Intentar viaje sin origen/destino/contacto/hora válida. | Rechazo comprensible; sin registro incompleto. | Origen `A` rechazado por el procedimiento; búsqueda por contacto no devuelve viaje. [Evidencia](./evidencias/P08.txt) | Aprobada |
| P09 | Asignar viaje a conductor/vehículo disponibles con capacidad suficiente. | Asignación registrada y disponibilidad reflejada según la regla documentada. | Viaje 11 ASIGNADO al conductor 7 / vehículo 8; la vista muestra la próxima asignación y el detalle los recursos. La bandera persistente se ocupa al iniciar (regla en `docs/supuestos.md`; ver P12). [Evidencia](./evidencias/P09.txt) | Aprobada |
| P10 | Asignar conductor/vehículo no disponible o capacidad insuficiente. | Rechazo; no cambia viaje ni recursos. | Vehículo de capacidad 2 rechazado para 3 pasajeros; conductor 4 (en viaje) rechazado; el viaje permanece SOLICITADO y SIN ASIGNAR. [Evidencia](./evidencias/P10.txt) | Aprobada |
| P11 | Asignar dos viajes traslapados al mismo conductor/vehículo. | El segundo no se asigna según la ventana de 60 min. | Viaje 13 asignado; viaje 14 a 10:30 rechazado: “El conductor tiene otro viaje que se traslapa (ventana de 60 min)”; permanece SOLICITADO. [Evidencia](./evidencias/P11.txt) | Aprobada |
| P12 | Avanzar estados paso a paso; intentar saltar etapa o avanzar cancelado. | Transiciones válidas permitidas; inválidas rechazadas. | Completar un ASIGNADO fue rechazado; ASIGNADO→EN_CURSO→COMPLETADO funcionó; la vista mostró EN VIAJE por trigger; iniciar el viaje cancelado 8 fue rechazado. [Evidencia](./evidencias/P12.txt) | Aprobada |
| P13 | Consultar detalle completo de un viaje. | Cliente/contacto, origen, destino, conductor, vehículo, tarifa, estado y pago. | Detalle del viaje 1 con todos los campos y total por función. [Evidencia](./evidencias/P13.txt) | Aprobada |
| P14 | Registrar pago exacto de un viaje completado. | Pago único; trigger marca pagado. | Viaje 3 (completado) pagado por 180.00 en efectivo; aparece PAGADO y el trigger actualizó el indicador. [Evidencia](./evidencias/P14.txt) | Aprobada |
| P15 | Pagar inexistente, cancelado, no completado, importe distinto o segundo pago. | Todos rechazados; sin duplicados ni pago falso. | Viaje 999999 inexistente rechazado; viaje 8 cancelado y 7 solicitado rechazados; importe 100 ≠ 250 rechazado; segundo pago del viaje 3 rechazado; viaje 10 sigue PENDIENTE DE COBRO. [Evidencia](./evidencias/P15.txt) | Aprobada |
| P16 | Pagar un viaje no completado (ASIGNADO). | Rechazo; el viaje no se marca pagado. | “Solo se puede pagar un viaje COMPLETADO”; viaje 4 sigue ASIGNADO y sin pago. [Evidencia](./evidencias/P16.txt) | Aprobada |
| P17 | Comparar funciones con cálculo manual y periodo sin pagos. | Totales exactos, incluso sin pagos. | Periodo amplio: 150 + 250 + 150 + 180 = **730.00**, mostrado por `fn_ingresos_periodo`; periodo 1900 vacío = 0.00; totales por viaje 1 = 150.00 y viaje 3 = 180.00. [Evidencia](./evidencias/P17.txt) | Aprobada |
| P18 | Consultar pendientes, en curso, pendientes de cobro e ingresos. | Resultados por vistas/funciones correctos. | Reportes muestran viajes por estado y `fn_ingresos_periodo: $730.00`; las vistas son citadas en la salida. [Evidencia](./evidencias/P18.txt) | Aprobada |
| P19 | Consultar cantidad de viajes e ingresos por conductor en un periodo. | Totales correctos; cancelados no cuentan como completados. | Informe de 1900–2100: conductor 1 = 2 viajes/$330 cobrado; conductor 2 = 2/$250; conductor de prueba = 1/$0; histórico retirado = 1/$150. Columnas de vista y función coinciden. [Evidencia](./evidencias/P19.txt) | Aprobada |
| P20 | Retirar conductor/vehículo con historial y consultar viajes; intentar nuevas asignaciones. | Historial conservado; nuevas asignaciones bloqueadas. | Conductores 2 y vehículo 2 retirados con motivo; historial de 2 viajes consultable; asignarles los viajes fue rechazado por estar retirados. [Evidencia](./evidencias/P20.txt) | Aprobada |
| P21 | Forzar/simular error en asignación y pago. | Sin datos parciales/inconsistentes; se informa el fallo. | Falla de capacidad deja el viaje 12 SIN ASIGNAR/SOLICITADO; pago con importe incorrecto deja el viaje 10 PENDIENTE DE COBRO y sin pago. [Evidencia](./evidencias/P21.txt) | Aprobada |
| P22 | Introducir comillas/caracteres inesperados en búsqueda y captura. | Manejo seguro; no se altera la consulta ni se ejecuta SQL no solicitado. | Búsqueda `' OR 1=1 --` devuelve “No hay clientes”; se registra y recupera correctamente `O'Reilly "P22"` con teléfono 5559002200. [Evidencia](./evidencias/P22.txt) | Aprobada |
| P23 | Salir, reiniciar y consultar viajes/pagos previos. | Los datos persisten y se consultan. | Nueva ejecución muestra el viaje 3 PAGADO, el pago de 180.00 EFECTIVO y el historial de pagos. [Evidencia](./evidencias/P23.txt) | Aprobada |

## Cumplimiento del criterio de aprobación

- Todas las pruebas P01–P23 fueron ejecutadas con sus evidencias.
- Las pruebas obligatorias P01–P02 y P09–P19 están aprobadas.
- Hay **0 fallos** en las 93 comprobaciones.
- La verificación CRUD adicional (`tests/crud-extra.sh`) tiene 12 comprobaciones y
  0 fallos: [`evidencias/crud-extra.txt`](./evidencias/crud-extra.txt).
- Las pruebas de portabilidad del binario en cinco distribuciones están en
  [`portabilidad.md`](./portabilidad.md), con 20 comprobaciones y 0 fallos.
- Ninguna evidencia contiene contraseñas; el hash del `SHOW GRANTS` se enmascara
  en la salida del verificador de privilegios.

## Cómo reproducir

```bash
# Con MariaDB ya preparada y datos de ejemplo:
TAXI_CONFIG=/ruta/config.env \
TAXI_READ_CONFIG=/ruta/consulta.env \
  ./tests/matriz-pruebas.sh
```

Para una ejecución local completa con MariaDB en contenedor, consulte
[`../README.md`](../README.md) y [`../tests/run-local.sh`](../tests/run-local.sh).
