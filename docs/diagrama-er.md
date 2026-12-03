# Diagrama entidad-relación

El siguiente diagrama corresponde al esquema implementado en
[`db/01_schema.sql`](../db/01_schema.sql). Las relaciones opcionales reflejan la
posibilidad de cliente ocasional y de viajes aún sin conductor, vehículo o pago.

```mermaid
erDiagram
    CLIENTES |o--o{ VIAJES : "solicita (opcional)"
    CONDUCTORES |o--o{ VIAJES : "atiende (opcional hasta asignar)"
    VEHICULOS |o--o{ VIAJES : "se usa en (opcional hasta asignar)"
    TARIFAS |o--o{ VIAJES : "tarifa de referencia"
    VIAJES ||--o| PAGOS : "pago único si se completa"

    CLIENTES {
        int id_cliente PK
        varchar nombre
        varchar telefono UK
        varchar direccion
        tinyint activo
        varchar motivo_baja
        datetime fecha_baja
    }

    CONDUCTORES {
        int id_conductor PK
        varchar nombre
        varchar telefono
        varchar num_licencia UK
        tinyint disponible
        tinyint activo
        varchar motivo_baja
        datetime fecha_baja
    }

    VEHICULOS {
        int id_vehiculo PK
        varchar placa
        varchar placa_activa UK
        varchar marca
        varchar modelo
        tinyint capacidad
        tinyint disponible
        tinyint activo
        varchar motivo_baja
        datetime fecha_baja
    }

    TARIFAS {
        int id_tarifa PK
        varchar nombre UK
        decimal monto
        tinyint activa
    }

    VIAJES {
        bigint id_viaje PK
        int id_cliente FK
        varchar telefono_contacto
        varchar origen
        varchar destino
        enum modalidad
        datetime fecha_hora_solicitud
        datetime fecha_hora_solicitada
        tinyint num_pasajeros
        int id_conductor FK
        int id_vehiculo FK
        int id_tarifa FK
        decimal tarifa_acordada
        smallint duracion_estimada_min
        enum estado
        tinyint pagado
        datetime fecha_hora_inicio
        datetime fecha_hora_fin
    }

    PAGOS {
        bigint id_pago PK
        bigint id_viaje FK,UK
        decimal importe
        enum metodo
        datetime fecha_pago
    }
```

## Entidades y claves

| Tabla | Clave primaria | Claves foráneas / únicas | Propósito |
|---|---|---|---|
| `clientes` | `id_cliente` | `telefono` único | Clientes registrados; retiro lógico con motivo. |
| `conductores` | `id_conductor` | `num_licencia` única | Personal operativo; licencia sensible; disponibilidad y retiro lógico. |
| `vehiculos` | `id_vehiculo` | `placa_activa` única generada | Vehículos; sólo una placa activa; capacidad 1–8; retiro lógico. |
| `tarifas` | `id_tarifa` | `nombre` único | Tarifas de referencia; sus cambios no alteran viajes pasados. |
| `viajes` | `id_viaje` | `id_cliente`, `id_conductor`, `id_vehiculo`, `id_tarifa` | Solicitudes y viajes; instantánea de tarifa y contacto; estado y fechas. |
| `pagos` | `id_pago` | `id_viaje` único y FK | Un único pago por viaje; método e importe, sin datos de tarjeta. |

### Cardinalidades

- **Cliente → Viajes (1 : 0..N).** Un cliente puede tener muchos viajes; un viaje
  puede no tener cliente (`id_cliente NULL`, viaje ocasional). El contacto se
  conserva en `viajes.telefono_contacto`.
- **Conductor → Viajes (1 : 0..N).** Un viaje solicitado no tiene conductor; al
  asignarse apunta a exactamente un conductor. El historial sobrevive al retiro.
- **Vehículo → Viajes (1 : 0..N).** Igual que el conductor; un viaje usa como
  máximo un vehículo.
- **Tarifa → Viajes (1 : 0..N).** Referencia opcional; el importe se copia para
  conservar el acuerdo aunque la tarifa cambie.
- **Viaje → Pago (1 : 0..1).** Sólo los viajes completados pueden tener un pago;
  la unicidad de `pagos.id_viaje` impide duplicados.
- **Eliminación:** todas las FK de viajes usan `ON DELETE RESTRICT`. El retiro
  operativo es lógico (`activo = 0`). Los triggers de borrado impiden eliminar
  historial desde la interfaz.

## Decisiones de diseño y normalización

1. **Catálogos separados.** Clientes, conductores, vehículos y tarifas no repiten
   sus nombres o datos en cada viaje; los viajes guardan sólo claves foráneas.
2. **Instantáneas justificadas.** `viajes.tarifa_acordada` y
   `viajes.telefono_contacto` se copian deliberadamente. La tarifa de referencia
   puede cambiar y el viaje debe conservar el importe pactado; el cliente ocasional
   no tiene una fila de cliente, pero el contacto es indispensable. No son
   duplicaciones accidentales, sino datos propios del evento.
3. **Pago separado.** `pagos` guarda el detalle del cobro y la unicidad de
   `id_viaje`. El booleano `viajes.pagado` es un indicador derivado que un trigger
   mantiene consistente; evita duplicar importe/método en `viajes`.
4. **Vistas de lectura.** Los nombres legibles, estados y totales se calculan en
   vistas (`vw_viajes_detalle`, `vw_disponibilidad_*`, `vw_ingresos_por_dia`,
   `vw_viajes_conductores`, etc.) en lugar de almacenar texto redundante.
5. **Restricciones.** Claves únicas para teléfono de cliente, licencia, placa activa
   y pago por viaje; CHECK para montos, capacidad, longitudes y pagado sólo en
   completados; FKs para integridad referencial.
6. **Restricción de MariaDB.** Los CHECK no pueden referenciar columnas que
   participan en una FK. Por eso la coherencia de estado/recursos/fechas de viaje se
   valida en un trigger `BEFORE UPDATE` además de los procedimientos; el modelo
   conserva las FK y la regla de negocio.
7. **Disponibilidad.** `disponible` es una bandera administrativa; los triggers la
   apagan al iniciar un viaje y la restauran al completarlo/cancelarlo. Las vistas
   complementan con viajes activos y próxima asignación para permitir agendar
   ventanas futuras no traslapadas.
8. **Historial inmutable.** Una vez asignado el viaje no se editan sus datos; una
   vez completado no se cancela ni se vuelve a pagar. La tarifa y la asignación se
   conservan para auditoría.
9. **Retiro lógico.** `activo`, `motivo_baja` y `fecha_baja` permiten retirar sin
   perder referencias históricas; las consultas de disponibilidad filtran activos.
