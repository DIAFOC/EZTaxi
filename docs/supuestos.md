# Supuestos y reglas de negocio

Este documento fija las decisiones que el requerimiento deja abiertas. Todas se
aplicaron de forma coherente en el modelo, los procedimientos, la interfaz y las
pruebas.

## 1. Viajes y tiempos

| Tema | Decisión |
|---|---|
| Duración estimada | **60 minutos** para todos los viajes (`viajes.duracion_estimada_min`). Se usa para detectar traslapes. |
| Inicio de la ventana | `fecha_hora_solicitada`. Para un viaje inmediato es la hora de registro; para uno programado, la hora elegida. |
| Intervalo de traslape | `[inicio, inicio + 60 min)`. Dos viajes que comienzan exactamente al terminar la ventana anterior no se consideran traslapados. |
| Estados que ocupan ventana | `ASIGNADO` y `EN_CURSO`. Los viajes `COMPLETADO` y `CANCELADO` no bloquean nuevas asignaciones. |
| Recurso comparado | Se valida por separado el conductor y el vehículo. Ambos deben estar libres en la ventana. |
| Viaje inmediato | La aplicación usa la hora actual; el procedimiento tolera hasta 15 minutos de atraso. |
| Viaje programado | Debe tener fecha/hora futura al registrarse o editarse. |
| Inicio real vs. plan | El traslape se evalúa con la hora planificada (`fecha_hora_solicitada`), no con la hora real de inicio, para que la agenda sea predecible. |
| Cambio de horario | Una solicitud sólo puede editarse antes de ser asignada. Después, horario y datos quedan inmutables. |

## 2. Estados y transiciones

Estados válidos: `SOLICITADO`, `ASIGNADO`, `EN_CURSO`, `COMPLETADO`, `CANCELADO`.

| Desde | Hacia | Condición |
|---|---|---|
| SOLICITADO | ASIGNADO | Sólo mediante `sp_viaje_asignar`; requiere conductor y vehículo activos, disponibles, capacidad suficiente y sin traslape. |
| ASIGNADO | EN_CURSO | Mediante `sp_viaje_actualizar_estado`; requiere recursos y tarifa registrada. |
| EN_CURSO | COMPLETADO | Mediante `sp_viaje_actualizar_estado`; fija `fecha_hora_fin`. |
| SOLICITADO / ASIGNADO / EN_CURSO | CANCELADO | Permite cancelar; no puede existir pago. |
| COMPLETADO / CANCELADO | Cualquier otro | Prohibido. |
| Cualquier estado | Mismo estado | Rechazado como operación redundante. |

No se puede marcar un viaje como `COMPLETADO` sin pasar por `EN_CURSO`, ni pagar
un viaje que no esté `COMPLETADO`. Un viaje cancelado nunca genera cobro.

## 3. Disponibilidad de conductores y vehículos

Se usa una bandera administrativa `disponible` y una vista de estado operativo.
La regla es deliberada para permitir agendar servicios futuros no traslapados:

1. Al **asignar** un viaje se comprueba que el recurso esté activo, `disponible=1`
   y sin traslape. La asignación no apaga la bandera, porque un conductor puede
   tener otra asignación en una ventana distinta. La vista muestra el
   `proximo_viaje` y los `viajes_activos`.
2. Al **iniciar** un viaje, un trigger marca `disponible=0` en conductor y vehículo.
   La vista de disponibilidad los muestra como `EN VIAJE`.
3. Al **completar o cancelar**, el trigger restaura `disponible=1` (si el recurso
   sigue activo).
4. El operador puede cambiar la bandera manualmente mientras no haya un viaje en
   curso. El sistema prohíbe la asignación de un recurso con `activo=0`.
5. Retirar un conductor o vehículo exige que no tenga viajes `ASIGNADO` o
   `EN_CURSO`; pone `activo=0`, `disponible=0` y conserva el historial.

Esta regla se documenta explícitamente porque la prueba P09 verifica que la
asignación queda registrada y que la vista refleja la ocupación próxima; el cambio
persistente de la bandera se demuestra al iniciar el viaje (P12).

## 4. Clientes, retiro e historial

- El cliente registrado debe tener nombre (2–120 caracteres) y teléfono (7–15
  dígitos). La dirección es opcional (máx. 200) porque ayuda a coordinar el origen.
- Un viaje puede ser **ocasional** (`id_cliente = NULL`) conservando el teléfono de
  contacto. No se crea una cuenta permanente.
- El teléfono de un cliente registrado es único.
- Los clientes retirados no pueden usarse en nuevas solicitudes, pero sus viajes
  siguen visibles y sus datos se conservan.
- Retirar un cliente exige motivo; no se permite mientras tenga viajes activos.
- No se permite `DELETE` físico desde la aplicación; los triggers y las claves
  foráneas lo impiden en la base.

## 5. Conductores, vehículos, placas y licencias

- Un conductor requiere nombre, teléfono y número de licencia único (5–30
  caracteres `A-Z`, `0-9` o guion). La licencia se trata como dato sensible de
  operación académica y sólo se muestra en el menú de personal autorizado.
- Un vehículo requiere placa, marca, modelo y capacidad de 1 a 8 pasajeros.
- La placa se normaliza: mayúsculas y sólo alfanuméricos, 5–8 caracteres; ejemplo
  de referencia CDMX: `ABC-1234` → `ABC1234`.
- Puede haber **una sola placa activa**; al retirar un vehículo se libera para que
  otro vehículo nuevo pueda usarla. Los vehículos retirados conservan su placa
  histórica.
- Retirar conductor/vehículo exige motivo y no tener viajes activos.
- El historial de viajes de ambos permanece consultable después del retiro.

## 6. Tarifas

- Existen tarifas de referencia (nombre y monto no negativo) administrables.
- Al registrar un viaje se copia el importe acordado en `viajes.tarifa_acordada`
  y se conserva la referencia (`id_tarifa`).
- Cambiar posteriormente el monto de la tarifa de referencia **no modifica** los
  viajes ya registrados. Esto se demuestra con datos de ejemplo: la tarifa
  "Viaje medio" cambia a 170.00 después de crear viajes de 150.00.
- El importe puede ser 0.00, pero no negativo; una tarifa manual es válida sin
  referencia.

## 7. Pagos

- Sólo se paga un viaje `COMPLETADO` y no cancelado.
- Exactamente **un pago por viaje**; la columna `pagos.id_viaje` es única.
- El importe debe ser **exactamente** la tarifa acordada; no se aceptan pagos
  parciales ni sobrantes.
- Métodos permitidos: `EFECTIVO`, `TARJETA`, `TRANSFERENCIA`. Se registra el
  método, nunca datos de tarjeta.
- La fecha del pago se registra en el servidor; un importe no negativo.
- Un trigger `AFTER INSERT` marca `viajes.pagado=1`; el registro del pago y la
  actualización son atómicos. Un trigger `BEFORE INSERT` rechaza duplicados e
  importes distintos aun ante inserciones directas con otra cuenta.
- Un viaje completado sin pago aparece como "PENDIENTE DE COBRO".

## 8. Placas, teléfonos, moneda y zona horaria

- Moneda: pesos mexicanos (MXN), `DECIMAL(10,2)`, sin impuestos ni facturación.
- Teléfonos: dígitos, 7–15; la aplicación limpia espacios, guiones y paréntesis.
- Fechas y horas: se usan las del servidor MariaDB para las marcas automáticas y
  `DATETIME` sin zona horaria. El contenedor opera en UTC; el host puede configurar
  su zona, pero todos los cálculos de agenda y reportes usan el mismo reloj del
  servidor.
- Placas: estándar propio inspirado en CDMX, no se valida contra una API externa.
- En el informe por conductor, la cantidad de viajes se agrupa por fecha de fin
  del viaje (`fecha_hora_fin`) y los ingresos por fecha de pago (`pagos.fecha_pago`).
  Un viaje completado en el periodo y pagado fuera de él cuenta como viaje, pero
  no suma ingresos en ese periodo; el reporte muestra también el pendiente de
  cobro.

## 9. Seguridad y operación

- La preparación (`taxi-setup`) usa una cuenta administradora sólo para DDL y
  creación de usuarios; no queda configurada en la aplicación.
- `taxi_operador` no puede leer ni escribir tablas base directamente; sólo vistas y
  rutinas autorizadas.
- `taxi_consulta` sólo lee vistas y ejecuta funciones de informe.
- La contraseña local se genera aleatoriamente y se guarda en archivo `0600`; no se
  versiona.
- Para restringir el host de las cuentas de aplicación, use
  `taxi-setup --app-host localhost` (o el host concreto) en lugar de `%`; en MariaDB
  local puede usar socket Unix.
- El historial es protegido; no hay borrado físico desde la interfaz.
- Los IDs se generan por autoincremento y no se reutilizan.

## 10. Decisiones de modelado y normalización

- `clientes`, `conductores`, `vehiculos` y `tarifas` son catálogos; los viajes
  referencian sus claves.
- `viajes.tarifa_acordada` y `viajes.telefono_contacto` son instantáneas
  intencionales: la tarifa puede cambiar y el contacto ocasional puede no tener
  cliente. Evitan perder el dato histórico y no duplican datos innecesariamente
  porque son valores propios del evento.
- `pagos` está en una relación 1:0..1 con `viajes`; no se guarda el importe del
  pago en la tabla de viajes, salvo el indicador `pagado` mantenido por trigger.
  Las vistas reconstruyen el detalle del cobro.
- Las vistas calculan nombres y estados legibles sin duplicar esas descripciones
  en tablas.
- El retiro lógico (`activo`, `motivo_baja`, `fecha_baja`) conserva el historial y
  evita borrados accidentales.
