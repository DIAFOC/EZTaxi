-- =====================================================================
-- Sitio de Taxis Central — Triggers de integridad
-- Demuestran automatización de reglas y consistencia transaccional.
-- =====================================================================
USE taxi_central;
SET NAMES utf8mb4;

DROP TRIGGER IF EXISTS trg_viajes_before_insert;
DELIMITER $$
CREATE TRIGGER trg_viajes_before_insert
BEFORE INSERT ON viajes
FOR EACH ROW
BEGIN
  IF NEW.estado <> 'SOLICITADO' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje nuevo debe registrarse en estado SOLICITADO.';
  END IF;
  IF NEW.id_conductor IS NOT NULL OR NEW.id_vehiculo IS NOT NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje nuevo no puede tener conductor o vehículo asignados.';
  END IF;
  IF NEW.pagado <> 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje nuevo no puede nacer marcado como pagado.';
  END IF;
  IF NEW.tarifa_acordada IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Debe registrarse la tarifa acordada al crear el viaje.';
  END IF;
  IF NEW.fecha_hora_inicio IS NOT NULL OR NEW.fecha_hora_fin IS NOT NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje nuevo no puede tener fechas de inicio o fin.';
  END IF;
END$$
DELIMITER ;

DROP TRIGGER IF EXISTS trg_viajes_before_update;
DELIMITER $$
CREATE TRIGGER trg_viajes_before_update
BEFORE UPDATE ON viajes
FOR EACH ROW
BEGIN
  DECLARE v_pago_existente INT DEFAULT 0;
  DECLARE v_capacidad TINYINT UNSIGNED;
  DECLARE v_pasajeros TINYINT UNSIGNED;

  IF NEW.estado <> OLD.estado THEN
    IF OLD.estado = 'SOLICITADO' AND NEW.estado = 'ASIGNADO' THEN
      IF NEW.id_conductor IS NULL OR NEW.id_vehiculo IS NULL THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La asignación requiere conductor y vehículo.';
      END IF;
      IF EXISTS (SELECT 1 FROM conductores c WHERE c.id_conductor = NEW.id_conductor AND c.activo = 0) THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No se puede asignar un conductor retirado.';
      END IF;
      IF EXISTS (SELECT 1 FROM vehiculos v WHERE v.id_vehiculo = NEW.id_vehiculo AND v.activo = 0) THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No se puede asignar un vehículo retirado.';
      END IF;
      SET v_capacidad = NULL;
      SET v_pasajeros = NEW.num_pasajeros;
      SELECT v.capacidad INTO v_capacidad
        FROM vehiculos v WHERE v.id_vehiculo = NEW.id_vehiculo;
      IF v_capacidad IS NOT NULL AND v_capacidad < v_pasajeros THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo no tiene capacidad para los pasajeros del viaje.';
      END IF;

    ELSEIF OLD.estado = 'ASIGNADO' AND NEW.estado = 'EN_CURSO' THEN
      IF NEW.id_conductor IS NULL OR NEW.id_vehiculo IS NULL THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No se puede iniciar un viaje sin conductor y vehículo.';
      END IF;
      IF NEW.tarifa_acordada IS NULL THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No se puede iniciar un viaje sin tarifa acordada.';
      END IF;
      IF NEW.fecha_hora_inicio IS NULL THEN
        SET NEW.fecha_hora_inicio = NOW();
      END IF;
      IF NEW.fecha_hora_fin IS NOT NULL THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje en curso no puede tener fecha de fin.';
      END IF;

    ELSEIF OLD.estado = 'EN_CURSO' AND NEW.estado = 'COMPLETADO' THEN
      IF NEW.fecha_hora_fin IS NULL THEN
        SET NEW.fecha_hora_fin = NOW();
      END IF;

    ELSEIF NEW.estado = 'CANCELADO'
           AND OLD.estado IN ('SOLICITADO','ASIGNADO','EN_CURSO') THEN
      IF NEW.estado = 'CANCELADO' AND NEW.id_conductor IS NULL AND NEW.id_vehiculo IS NOT NULL THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje cancelado no puede tener vehículo sin conductor.';
      END IF;
      IF NEW.estado = 'CANCELADO' AND NEW.id_conductor IS NOT NULL AND NEW.id_vehiculo IS NULL THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje cancelado no puede tener conductor sin vehículo.';
      END IF;
    ELSE
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Transición de estado de viaje no permitida.';
    END IF;
  END IF;

  -- La tarifa y la asignación histórica no se modifican una vez iniciado
  -- el servicio. Antes de iniciar solo el procedimiento de edición de
  -- solicitudes puede cambiarlos, y exige estado SOLICITADO.
  IF OLD.estado <> 'SOLICITADO' THEN
    IF NOT (NEW.id_conductor <=> OLD.id_conductor)
       OR NOT (NEW.id_vehiculo <=> OLD.id_vehiculo)
       OR NOT (NEW.telefono_contacto <=> OLD.telefono_contacto)
       OR NOT (NEW.origen <=> OLD.origen)
       OR NOT (NEW.destino <=> OLD.destino)
       OR NOT (NEW.modalidad <=> OLD.modalidad)
       OR NOT (NEW.fecha_hora_solicitada <=> OLD.fecha_hora_solicitada)
       OR NOT (NEW.num_pasajeros <=> OLD.num_pasajeros)
       OR NOT (NEW.tarifa_acordada <=> OLD.tarifa_acordada)
       OR NOT (NEW.id_tarifa <=> OLD.id_tarifa) THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Los datos del viaje no se pueden modificar después de asignarlo.';
    END IF;
  END IF;

  IF NEW.pagado <> OLD.pagado THEN
    IF NEW.pagado <> 1 THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El indicador de pago solo puede pasar de 0 a 1 por el trigger de pago.';
    END IF;
    SELECT COUNT(*) INTO v_pago_existente FROM pagos p WHERE p.id_viaje = NEW.id_viaje;
    IF v_pago_existente = 0 THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No se puede marcar pagado un viaje sin pago registrado.';
    END IF;
    IF NEW.estado <> 'COMPLETADO' THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Solo un viaje completado puede quedar marcado como pagado.';
    END IF;
  END IF;

  IF NEW.estado = 'CANCELADO' AND OLD.estado <> 'CANCELADO' THEN
    SELECT COUNT(*) INTO v_pago_existente FROM pagos p WHERE p.id_viaje = NEW.id_viaje;
    IF v_pago_existente > 0 THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No se puede cancelar un viaje con pago registrado.';
    END IF;
  END IF;

  -- Coherencia de estado y fechas. En MariaDB no puede expresarse como
  -- CHECK porque id_conductor/id_vehiculo participan en claves foráneas.
  IF NEW.estado = 'SOLICITADO' THEN
    IF NEW.id_conductor IS NOT NULL OR NEW.id_vehiculo IS NOT NULL OR
       NEW.fecha_hora_inicio IS NOT NULL OR NEW.fecha_hora_fin IS NOT NULL THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje SOLICITADO no puede tener recursos ni fechas de servicio.';
    END IF;
  ELSEIF NEW.estado = 'ASIGNADO' THEN
    IF NEW.id_conductor IS NULL OR NEW.id_vehiculo IS NULL OR
       NEW.fecha_hora_inicio IS NOT NULL OR NEW.fecha_hora_fin IS NOT NULL THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje ASIGNADO requiere conductor, vehículo y no estar iniciado.';
    END IF;
  ELSEIF NEW.estado = 'EN_CURSO' THEN
    IF NEW.id_conductor IS NULL OR NEW.id_vehiculo IS NULL OR
       NEW.fecha_hora_inicio IS NULL OR NEW.fecha_hora_fin IS NOT NULL THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje EN_CURSO requiere recursos e inicio, sin fecha de fin.';
    END IF;
  ELSEIF NEW.estado = 'COMPLETADO' THEN
    IF NEW.id_conductor IS NULL OR NEW.id_vehiculo IS NULL OR
       NEW.fecha_hora_inicio IS NULL OR NEW.fecha_hora_fin IS NULL THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje COMPLETADO requiere recursos, inicio y fin.';
    END IF;
  ELSEIF NEW.estado = 'CANCELADO' THEN
    IF (NEW.id_conductor IS NULL) <> (NEW.id_vehiculo IS NULL) THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje cancelado no puede tener solo uno de los recursos.';
    END IF;
    IF NEW.fecha_hora_inicio IS NULL AND NEW.fecha_hora_fin IS NOT NULL THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje cancelado sin inicio no puede tener fecha de fin.';
    END IF;
  END IF;
END$$
DELIMITER ;

-- Regla de automatización: al iniciar un viaje, el conductor y el vehículo
-- dejan de estar disponibles; al completarse o cancelarse, se liberan.
DROP TRIGGER IF EXISTS trg_viajes_after_update;
DELIMITER $$
CREATE TRIGGER trg_viajes_after_update
AFTER UPDATE ON viajes
FOR EACH ROW
BEGIN
  IF NEW.estado = 'EN_CURSO' AND OLD.estado <> 'EN_CURSO' THEN
    UPDATE conductores
       SET disponible = 0
     WHERE id_conductor = NEW.id_conductor AND activo = 1;
    UPDATE vehiculos
       SET disponible = 0
     WHERE id_vehiculo = NEW.id_vehiculo AND activo = 1;
  ELSEIF NEW.estado IN ('COMPLETADO','CANCELADO')
         AND OLD.estado IN ('ASIGNADO','EN_CURSO') THEN
    UPDATE conductores
       SET disponible = 1
     WHERE id_conductor = NEW.id_conductor AND activo = 1;
    UPDATE vehiculos
       SET disponible = 1
     WHERE id_vehiculo = NEW.id_vehiculo AND activo = 1;
  END IF;
END$$
DELIMITER ;

-- Validación defensiva del pago: aun si alguien con privilegios de escritura
-- intenta insertar directamente, no se permite un pago inválido.
DROP TRIGGER IF EXISTS trg_pagos_before_insert;
DELIMITER $$
CREATE TRIGGER trg_pagos_before_insert
BEFORE INSERT ON pagos
FOR EACH ROW
BEGIN
  DECLARE v_estado  VARCHAR(20);
  DECLARE v_pagado  TINYINT;
  DECLARE v_tarifa  DECIMAL(10,2);
  DECLARE v_existe  INT DEFAULT 0;

  SET v_estado = NULL;
  SELECT v.estado, v.pagado, v.tarifa_acordada
    INTO v_estado, v_pagado, v_tarifa
    FROM viajes v
   WHERE v.id_viaje = NEW.id_viaje;

  IF v_estado IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No existe el viaje indicado para el pago.';
  END IF;
  IF v_estado <> 'COMPLETADO' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Solo se puede pagar un viaje COMPLETADO.';
  END IF;
  IF v_pagado = 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El viaje ya tiene un pago registrado.';
  END IF;
  SELECT COUNT(*) INTO v_existe FROM pagos p WHERE p.id_viaje = NEW.id_viaje;
  IF v_existe > 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El viaje ya tiene un pago registrado.';
  END IF;
  IF NEW.importe <> v_tarifa THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El importe del pago debe coincidir con la tarifa acordada.';
  END IF;
  IF NEW.metodo NOT IN ('EFECTIVO','TARJETA','TRANSFERENCIA') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Método de pago inválido.';
  END IF;
END$$
DELIMITER ;

-- Al insertarse el único pago válido, el viaje se marca pagado.
DROP TRIGGER IF EXISTS trg_pagos_after_insert;
DELIMITER $$
CREATE TRIGGER trg_pagos_after_insert
AFTER INSERT ON pagos
FOR EACH ROW
BEGIN
  UPDATE viajes
     SET pagado = 1
   WHERE id_viaje = NEW.id_viaje;
END$$
DELIMITER ;

-- Protección del historial: no se permite borrar físicamente registros
-- relacionados. El retiro operativo se hace con activo = 0.
DROP TRIGGER IF EXISTS trg_clientes_before_delete;
DELIMITER $$
CREATE TRIGGER trg_clientes_before_delete
BEFORE DELETE ON clientes
FOR EACH ROW
BEGIN
  SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Los clientes no se eliminan; use el retiro lógico para conservar el historial.';
END$$
DELIMITER ;

DROP TRIGGER IF EXISTS trg_conductores_before_delete;
DELIMITER $$
CREATE TRIGGER trg_conductores_before_delete
BEFORE DELETE ON conductores
FOR EACH ROW
BEGIN
  SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Los conductores no se eliminan; use el retiro lógico para conservar el historial.';
END$$
DELIMITER ;

DROP TRIGGER IF EXISTS trg_vehiculos_before_delete;
DELIMITER $$
CREATE TRIGGER trg_vehiculos_before_delete
BEFORE DELETE ON vehiculos
FOR EACH ROW
BEGIN
  SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Los vehículos no se eliminan; use el retiro lógico para conservar el historial.';
END$$
DELIMITER ;

DROP TRIGGER IF EXISTS trg_viajes_before_delete;
DELIMITER $$
CREATE TRIGGER trg_viajes_before_delete
BEFORE DELETE ON viajes
FOR EACH ROW
BEGIN
  SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Los viajes no se eliminan; el historial debe conservarse.';
END$$
DELIMITER ;

DROP TRIGGER IF EXISTS trg_pagos_before_delete;
DELIMITER $$
CREATE TRIGGER trg_pagos_before_delete
BEFORE DELETE ON pagos
FOR EACH ROW
BEGIN
  SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Los pagos no se eliminan; el historial de cobros debe conservarse.';
END$$
DELIMITER ;
