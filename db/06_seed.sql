-- =====================================================================
-- Sitio de Taxis Central — Datos ficticios de demostración
-- No contiene datos personales reales.
-- Los viajes se insertan como SOLICITADO y luego avanzan por los mismos
-- triggers y reglas del sistema, salvo la inserción directa de pagos,
-- que también pasa por los triggers de validación.
-- =====================================================================
USE taxi_central;
SET NAMES utf8mb4;

SET @ahora := NOW();
SET @ayer := DATE_SUB(@ahora, INTERVAL 1 DAY);
SET @manana := DATE_ADD(@ahora, INTERVAL 1 DAY);

-- Tarifas de referencia -------------------------------------------------
INSERT INTO tarifas (id_tarifa, nombre, monto, activa) VALUES
  (1, 'Viaje corto',      80.00, 1),
  (2, 'Viaje medio',     150.00, 1),
  (3, 'Viaje largo',     250.00, 1),
  (4, 'Servicio nocturno', 200.00, 1);

-- Clientes --------------------------------------------------------------
INSERT INTO clientes (id_cliente, nombre, telefono, direccion, activo) VALUES
  (1, 'Ana López Hernández',    '5551000001', 'Av. Reforma 100, Cuauhtémoc', 1),
  (2, 'Carlos Ramírez Soto',    '5551000002', 'Calle Juárez 45, Centro', 1),
  (3, 'María Fernanda Ruiz',    '5551000003', 'Insurgentes Sur 900, Benito Juárez', 1),
  (4, 'Jorge Mendoza Díaz',     '5551000004', 'Calle Morelos 12, Coyoacán', 1),
  (5, 'Laura Gómez Peña',       '5551000005', 'Av. Universidad 300, Álvaro Obregón', 1),
  (6, 'Cliente Ocasional Demo', '5551000099', NULL, 1);

-- Conductores -----------------------------------------------------------
INSERT INTO conductores (id_conductor, nombre, telefono, num_licencia, disponible, activo) VALUES
  (1, 'Luis Alberto Torres',  '5552000001', 'LIC-0001', 1, 1),
  (2, 'Rosa Elena Vargas',    '5552000002', 'LIC-0002', 1, 1),
  (3, 'Miguel Ángel Santos',  '5552000003', 'LIC-0003', 1, 1),
  (4, 'Patricia Núñez León',  '5552000004', 'LIC-0004', 1, 1),
  (5, 'Andrés Castro Rivas',  '5552000005', 'LIC-0005', 1, 1),
  (6, 'Elena Ortiz Salinas',  '5552000006', 'LIC-0006', 1, 1);

-- Vehículos -------------------------------------------------------------
INSERT INTO vehiculos (id_vehiculo, placa, marca, modelo, capacidad, disponible, activo) VALUES
  (1, 'ABC1234', 'Nissan',    'Versa 2020',   4, 1, 1),
  (2, 'XYZ5678', 'Chevrolet', 'Aveo 2019',    4, 1, 1),
  (3, 'JKL9012', 'Toyota',    'Corolla 2021', 4, 1, 1),
  (4, 'QWE3456', 'Nissan',    'Tsuru 2018',   4, 1, 1),
  (5, 'RTY7890', 'Ford',      'Focus 2017',   4, 1, 1),
  (6, 'UIO2345', 'Kia',       'Rio 2022',     4, 1, 1),
  (7, 'PLM4567', 'Nissan',    'March 2024',   2, 1, 1);

-- Viajes: todos nacen SOLICITADO ---------------------------------------
INSERT INTO viajes
  (id_viaje, id_cliente, telefono_contacto, origen, destino, modalidad,
   fecha_hora_solicitud, fecha_hora_solicitada, num_pasajeros,
   id_tarifa, tarifa_acordada, estado)
VALUES
  (1, 1, '5551000001', 'Av. Reforma 100', 'Aeropuerto Internacional Benito Juárez',
   'PROGRAMADO', DATE_SUB(@ahora, INTERVAL 5 HOUR), DATE_SUB(@ahora, INTERVAL 5 HOUR),
   2, 2, 150.00, 'SOLICITADO'),
  (2, 2, '5551000002', 'Calle Juárez 45', 'Estadio Azteca',
   'PROGRAMADO', @ayer, @ayer, 3, 3, 250.00, 'SOLICITADO'),
  (3, 3, '5551000003', 'Insurgentes Sur 900', 'Calle Madero 30',
   'INMEDIATO', DATE_SUB(@ahora, INTERVAL 2 HOUR), DATE_SUB(@ahora, INTERVAL 2 HOUR),
   2, 1, 180.00, 'SOLICITADO'),
  (4, 4, '5551000004', 'Calle Morelos 12', 'Terminal de Autobuses del Norte',
   'PROGRAMADO', DATE_SUB(@ahora, INTERVAL 1 HOUR), @manana,
   3, 2, 150.00, 'SOLICITADO'),
  (5, 1, '5551000001', 'Av. Reforma 100', 'Zócalo de la Ciudad de México',
   'INMEDIATO', DATE_SUB(@ahora, INTERVAL 12 MINUTE), DATE_SUB(@ahora, INTERVAL 10 MINUTE),
   2, 4, 200.00, 'SOLICITADO'),
  (6, NULL, '5553000006', 'Calle 5 de Mayo 20', 'Museo de Antropología',
   'INMEDIATO', @ahora, @ahora, 1, 1, 80.00, 'SOLICITADO'),
  (7, 2, '5551000002', 'Calle Juárez 45', 'Ciudad Universitaria',
   'PROGRAMADO', DATE_ADD(@ahora, INTERVAL 1 HOUR), DATE_ADD(@ahora, INTERVAL 2 DAY),
   2, 3, 250.00, 'SOLICITADO'),
  (8, 3, '5551000003', 'Insurgentes Sur 900', 'Calle Regina 10',
   'INMEDIATO', DATE_SUB(@ahora, INTERVAL 3 HOUR), DATE_SUB(@ahora, INTERVAL 3 HOUR),
   1, 1, 80.00, 'SOLICITADO'),
  (9, 5, '5551000005', 'Av. Universidad 300', 'Santa Fe Centro',
   'PROGRAMADO', DATE_SUB(@ahora, INTERVAL 30 DAY), DATE_SUB(@ahora, INTERVAL 30 DAY),
   2, 2, 150.00, 'SOLICITADO'),
  (10, 4, '5551000004', 'Calle Morelos 12', 'Aeropuerto Internacional Benito Juárez',
   'PROGRAMADO', DATE_SUB(@ayer, INTERVAL 2 HOUR), DATE_SUB(@ayer, INTERVAL 2 HOUR),
   1, 3, 250.00, 'SOLICITADO');

-- Viaje 1: completado y pagado en efectivo hoy ------------------------
UPDATE viajes SET id_conductor = 1, id_vehiculo = 1, estado = 'ASIGNADO' WHERE id_viaje = 1;
UPDATE viajes SET estado = 'EN_CURSO', fecha_hora_inicio = DATE_SUB(@ahora, INTERVAL 290 MINUTE) WHERE id_viaje = 1;
UPDATE viajes SET estado = 'COMPLETADO', fecha_hora_fin = DATE_SUB(@ahora, INTERVAL 240 MINUTE) WHERE id_viaje = 1;
INSERT INTO pagos (id_viaje, importe, metodo, fecha_pago)
VALUES (1, 150.00, 'EFECTIVO', @ahora);

-- Viaje 2: completado y pagado con tarjeta ayer ----------------------
UPDATE viajes SET id_conductor = 2, id_vehiculo = 2, estado = 'ASIGNADO' WHERE id_viaje = 2;
UPDATE viajes SET estado = 'EN_CURSO',
  fecha_hora_inicio = DATE_ADD(@ayer, INTERVAL 10 MINUTE) WHERE id_viaje = 2;
UPDATE viajes SET estado = 'COMPLETADO',
  fecha_hora_fin = DATE_ADD(@ayer, INTERVAL 1 HOUR) WHERE id_viaje = 2;
INSERT INTO pagos (id_viaje, importe, metodo, fecha_pago)
VALUES (2, 250.00, 'TARJETA', DATE_ADD(@ayer, INTERVAL 70 MINUTE));

-- Viaje 3: completado, pendiente de cobro ----------------------------
UPDATE viajes SET id_conductor = 1, id_vehiculo = 1, estado = 'ASIGNADO' WHERE id_viaje = 3;
UPDATE viajes SET estado = 'EN_CURSO',
  fecha_hora_inicio = DATE_SUB(@ahora, INTERVAL 110 MINUTE) WHERE id_viaje = 3;
UPDATE viajes SET estado = 'COMPLETADO',
  fecha_hora_fin = DATE_SUB(@ahora, INTERVAL 90 MINUTE) WHERE id_viaje = 3;

-- Viaje 4: asignado a futuro ---------------------------------------
UPDATE viajes SET id_conductor = 3, id_vehiculo = 3, estado = 'ASIGNADO' WHERE id_viaje = 4;

-- Viaje 5: en curso; el trigger marca conductor y vehículo ocupados --
UPDATE viajes SET id_conductor = 4, id_vehiculo = 4, estado = 'ASIGNADO' WHERE id_viaje = 5;
UPDATE viajes SET estado = 'EN_CURSO',
  fecha_hora_inicio = DATE_SUB(@ahora, INTERVAL 10 MINUTE) WHERE id_viaje = 5;

-- Viaje 8: cancelado sin asignación --------------------------------
UPDATE viajes SET estado = 'CANCELADO' WHERE id_viaje = 8;

-- Viaje 9: histórico del recurso que luego se retira -----------------
UPDATE viajes SET id_conductor = 5, id_vehiculo = 5, estado = 'ASIGNADO' WHERE id_viaje = 9;
UPDATE viajes SET estado = 'EN_CURSO',
  fecha_hora_inicio = DATE_ADD(DATE_SUB(@ahora, INTERVAL 30 DAY), INTERVAL 5 MINUTE)
WHERE id_viaje = 9;
UPDATE viajes SET estado = 'COMPLETADO',
  fecha_hora_fin = DATE_ADD(DATE_SUB(@ahora, INTERVAL 30 DAY), INTERVAL 55 MINUTE)
WHERE id_viaje = 9;
INSERT INTO pagos (id_viaje, importe, metodo, fecha_pago)
VALUES (9, 150.00, 'TRANSFERENCIA', DATE_ADD(DATE_SUB(@ahora, INTERVAL 30 DAY), INTERVAL 60 MINUTE));

-- Viaje 10: completado y pendiente de cobro (ayer) -------------------
UPDATE viajes SET id_conductor = 2, id_vehiculo = 2, estado = 'ASIGNADO' WHERE id_viaje = 10;
UPDATE viajes SET estado = 'EN_CURSO',
  fecha_hora_inicio = DATE_SUB(@ayer, INTERVAL 100 MINUTE) WHERE id_viaje = 10;
UPDATE viajes SET estado = 'COMPLETADO',
  fecha_hora_fin = DATE_SUB(@ayer, INTERVAL 70 MINUTE) WHERE id_viaje = 10;

-- La tarifa de referencia cambia después de registrar los viajes 1 y 9.
-- Sus importes de 150.00 se conservan por la instantánea tarifa_acordada.
UPDATE tarifas SET monto = 170.00 WHERE id_tarifa = 2;

-- Retiro lógico con historial conservado ----------------------------
CALL sp_cliente_retirar(5, 'El cliente pidió no recibir más servicios.');
CALL sp_conductor_retirar(5, 'Fin de contrato; se conserva su historial.');
CALL sp_vehiculo_retirar(5, 'Vehículo dado de baja por antigüedad.');
