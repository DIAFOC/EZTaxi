-- =====================================================================
-- Sitio de Taxis Central — Vistas de consulta e informes
-- Todas las vistas se crean con SQL SECURITY DEFINER para que la cuenta
-- de aplicación solo necesite SELECT sobre la vista, sin acceso directo
-- a las tablas.
-- =====================================================================
USE taxi_central;
SET NAMES utf8mb4;

-- ---------------------------------------------------------------------
-- Clientes: datos y resumen de actividad.
-- ---------------------------------------------------------------------
DROP VIEW IF EXISTS vw_clientes;
CREATE SQL SECURITY DEFINER VIEW vw_clientes AS
SELECT
  c.id_cliente,
  c.nombre,
  c.telefono,
  c.direccion,
  c.activo,
  c.motivo_baja,
  c.fecha_baja,
  c.creado_en,
  (SELECT COUNT(*) FROM viajes v WHERE v.id_cliente = c.id_cliente) AS viajes_historicos,
  (SELECT COUNT(*) FROM viajes v
    WHERE v.id_cliente = c.id_cliente
      AND v.estado IN ('SOLICITADO','ASIGNADO','EN_CURSO')) AS viajes_activos,
  (SELECT MAX(v.fecha_hora_solicitada) FROM viajes v
    WHERE v.id_cliente = c.id_cliente) AS ultimo_viaje
FROM clientes c;

-- ---------------------------------------------------------------------
-- Conductores: datos, estado operativo y resumen de historial.
-- ---------------------------------------------------------------------
DROP VIEW IF EXISTS vw_conductores;
CREATE SQL SECURITY DEFINER VIEW vw_conductores AS
SELECT
  c.id_conductor,
  c.nombre,
  c.telefono,
  c.num_licencia,
  c.disponible,
  c.activo,
  c.motivo_baja,
  c.fecha_baja,
  CASE
    WHEN c.activo = 0 THEN 'RETIRADO'
    WHEN EXISTS (SELECT 1 FROM viajes v
                  WHERE v.id_conductor = c.id_conductor
                    AND v.estado = 'EN_CURSO') THEN 'EN VIAJE'
    WHEN c.disponible = 0 THEN 'NO DISPONIBLE'
    ELSE 'DISPONIBLE'
  END AS estado_operativo,
  (SELECT COUNT(*) FROM viajes v
    WHERE v.id_conductor = c.id_conductor) AS viajes_historicos,
  (SELECT COUNT(*) FROM viajes v
    WHERE v.id_conductor = c.id_conductor
      AND v.estado = 'COMPLETADO') AS viajes_completados,
  (SELECT COUNT(*) FROM viajes v
    WHERE v.id_conductor = c.id_conductor
      AND v.estado IN ('ASIGNADO','EN_CURSO')) AS viajes_activos,
  (SELECT MIN(v.fecha_hora_solicitada) FROM viajes v
    WHERE v.id_conductor = c.id_conductor
      AND v.estado = 'ASIGNADO') AS proximo_viaje
FROM conductores c;

-- Conductores que pueden recibir una asignación en este momento.
DROP VIEW IF EXISTS vw_disponibilidad_conductores;
CREATE SQL SECURITY DEFINER VIEW vw_disponibilidad_conductores AS
SELECT *
FROM vw_conductores
WHERE activo = 1
  AND disponible = 1
  AND estado_operativo = 'DISPONIBLE';

-- ---------------------------------------------------------------------
-- Vehículos: datos, estado operativo y resumen de historial.
-- ---------------------------------------------------------------------
DROP VIEW IF EXISTS vw_vehiculos;
CREATE SQL SECURITY DEFINER VIEW vw_vehiculos AS
SELECT
  v.id_vehiculo,
  v.placa,
  v.marca,
  v.modelo,
  v.capacidad,
  v.disponible,
  v.activo,
  v.motivo_baja,
  v.fecha_baja,
  CASE
    WHEN v.activo = 0 THEN 'RETIRADO'
    WHEN EXISTS (SELECT 1 FROM viajes t
                  WHERE t.id_vehiculo = v.id_vehiculo
                    AND t.estado = 'EN_CURSO') THEN 'EN VIAJE'
    WHEN v.disponible = 0 THEN 'NO DISPONIBLE'
    ELSE 'DISPONIBLE'
  END AS estado_operativo,
  (SELECT COUNT(*) FROM viajes t
    WHERE t.id_vehiculo = v.id_vehiculo) AS viajes_historicos,
  (SELECT COUNT(*) FROM viajes t
    WHERE t.id_vehiculo = v.id_vehiculo
      AND t.estado = 'COMPLETADO') AS viajes_completados,
  (SELECT COUNT(*) FROM viajes t
    WHERE t.id_vehiculo = v.id_vehiculo
      AND t.estado IN ('ASIGNADO','EN_CURSO')) AS viajes_activos,
  (SELECT MIN(t.fecha_hora_solicitada) FROM viajes t
    WHERE t.id_vehiculo = v.id_vehiculo
      AND t.estado = 'ASIGNADO') AS proximo_viaje
FROM vehiculos v;

-- Vehículos que pueden recibir una asignación en este momento.
DROP VIEW IF EXISTS vw_disponibilidad_vehiculos;
CREATE SQL SECURITY DEFINER VIEW vw_disponibilidad_vehiculos AS
SELECT *
FROM vw_vehiculos
WHERE activo = 1
  AND disponible = 1
  AND estado_operativo = 'DISPONIBLE';

-- ---------------------------------------------------------------------
-- Tarifas de referencia.
-- ---------------------------------------------------------------------
DROP VIEW IF EXISTS vw_tarifas;
CREATE SQL SECURITY DEFINER VIEW vw_tarifas AS
SELECT t.id_tarifa, t.nombre, t.monto, t.activa, t.creado_en, t.actualizado_en
FROM tarifas t;

-- ---------------------------------------------------------------------
-- Detalle legible de viajes (vista principal de consulta).
-- Incluye cliente o contacto ocasional, conductor, vehículo, origen,
-- destino, estado, tarifa, pago y total cobrado por función almacenada.
-- ---------------------------------------------------------------------
DROP VIEW IF EXISTS vw_viajes_detalle;
CREATE SQL SECURITY DEFINER VIEW vw_viajes_detalle AS
SELECT
  v.id_viaje,
  v.id_cliente,
  COALESCE(c.nombre, 'OCASIONAL') AS cliente,
  c.activo AS cliente_activo,
  v.telefono_contacto,
  v.origen,
  v.destino,
  v.modalidad,
  v.fecha_hora_solicitud,
  v.fecha_hora_solicitada,
  DATE_ADD(v.fecha_hora_solicitada, INTERVAL v.duracion_estimada_min MINUTE) AS fecha_hora_fin_estimada,
  v.num_pasajeros,
  v.id_conductor,
  COALESCE(cond.nombre, 'SIN ASIGNAR') AS conductor,
  cond.num_licencia AS licencia_conductor,
  v.id_vehiculo,
  COALESCE(veh.placa, 'SIN ASIGNAR') AS placa,
  CASE
    WHEN veh.id_vehiculo IS NULL THEN 'SIN ASIGNAR'
    ELSE CONCAT(veh.marca, ' ', veh.modelo)
  END AS vehiculo,
  veh.capacidad AS capacidad_vehiculo,
  v.id_tarifa,
  t.nombre AS tarifa_referencia,
  v.tarifa_acordada,
  v.duracion_estimada_min,
  v.estado,
  v.pagado,
  p.id_pago,
  p.importe AS importe_pagado,
  p.metodo AS metodo_pago,
  p.fecha_pago,
  CASE
    WHEN p.id_pago IS NOT NULL THEN 'PAGADO'
    WHEN v.estado = 'COMPLETADO' THEN 'PENDIENTE DE COBRO'
    WHEN v.estado = 'CANCELADO' THEN 'NO APLICA (CANCELADO)'
    ELSE 'NO APLICA'
  END AS estado_cobro,
  fn_total_cobrado_viaje(v.id_viaje) AS total_cobrado,
  v.fecha_hora_inicio,
  v.fecha_hora_fin
FROM viajes v
LEFT JOIN clientes c     ON c.id_cliente = v.id_cliente
LEFT JOIN conductores cond ON cond.id_conductor = v.id_conductor
LEFT JOIN vehiculos veh  ON veh.id_vehiculo = v.id_vehiculo
LEFT JOIN tarifas t      ON t.id_tarifa = v.id_tarifa
LEFT JOIN pagos p        ON p.id_viaje = v.id_viaje;

-- ---------------------------------------------------------------------
-- Vistas de apoyo para los informes del menú.
-- ---------------------------------------------------------------------
DROP VIEW IF EXISTS vw_viajes_pendientes_asignacion;
CREATE SQL SECURITY DEFINER VIEW vw_viajes_pendientes_asignacion AS
SELECT * FROM vw_viajes_detalle
WHERE estado = 'SOLICITADO'
ORDER BY fecha_hora_solicitada;

DROP VIEW IF EXISTS vw_viajes_en_curso;
CREATE SQL SECURITY DEFINER VIEW vw_viajes_en_curso AS
SELECT * FROM vw_viajes_detalle
WHERE estado = 'EN_CURSO'
ORDER BY fecha_hora_inicio;

DROP VIEW IF EXISTS vw_viajes_pendientes_cobro;
CREATE SQL SECURITY DEFINER VIEW vw_viajes_pendientes_cobro AS
SELECT * FROM vw_viajes_detalle
WHERE estado = 'COMPLETADO' AND id_pago IS NULL
ORDER BY fecha_hora_fin;

-- Una fila por viaje asignado a un conductor, con pago si existe.
-- La aplicación filtra por periodo para el informe por conductor.
DROP VIEW IF EXISTS vw_viajes_conductores;
CREATE SQL SECURITY DEFINER VIEW vw_viajes_conductores AS
SELECT
  v.id_viaje,
  v.id_conductor,
  c.nombre AS conductor,
  v.estado,
  v.fecha_hora_solicitada,
  v.fecha_hora_fin,
  v.tarifa_acordada,
  p.id_pago,
  p.importe AS importe_pagado,
  p.fecha_pago
FROM viajes v
JOIN conductores c ON c.id_conductor = v.id_conductor
LEFT JOIN pagos p ON p.id_viaje = v.id_viaje;

-- Detalle de pagos con viaje, cliente, conductor y vehículo.
DROP VIEW IF EXISTS vw_pagos_detalle;
CREATE SQL SECURITY DEFINER VIEW vw_pagos_detalle AS
SELECT
  p.id_pago,
  p.id_viaje,
  p.importe,
  p.metodo,
  p.fecha_pago,
  v.estado AS estado_viaje,
  COALESCE(c.nombre, 'OCASIONAL') AS cliente,
  v.telefono_contacto,
  v.origen,
  v.destino,
  COALESCE(cond.nombre, 'SIN ASIGNAR') AS conductor,
  COALESCE(veh.placa, 'SIN ASIGNAR') AS placa,
  v.tarifa_acordada
FROM pagos p
JOIN viajes v          ON v.id_viaje = p.id_viaje
LEFT JOIN clientes c   ON c.id_cliente = v.id_cliente
LEFT JOIN conductores cond ON cond.id_conductor = v.id_conductor
LEFT JOIN vehiculos veh ON veh.id_vehiculo = v.id_vehiculo;

-- Ingresos agregados por día, desglosados por método de pago.
DROP VIEW IF EXISTS vw_ingresos_por_dia;
CREATE SQL SECURITY DEFINER VIEW vw_ingresos_por_dia AS
SELECT
  DATE(p.fecha_pago) AS fecha,
  COUNT(*) AS num_pagos,
  SUM(p.importe) AS total,
  SUM(CASE WHEN p.metodo = 'EFECTIVO'      THEN p.importe ELSE 0 END) AS efectivo,
  SUM(CASE WHEN p.metodo = 'TARJETA'       THEN p.importe ELSE 0 END) AS tarjeta,
  SUM(CASE WHEN p.metodo = 'TRANSFERENCIA' THEN p.importe ELSE 0 END) AS transferencia
FROM pagos p
GROUP BY DATE(p.fecha_pago);
