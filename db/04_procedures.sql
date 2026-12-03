-- =====================================================================
-- Sitio de Taxis Central — Procedimientos almacenados
-- La cuenta de aplicación recibe EXECUTE sobre estos procedimientos.
-- Cada procedimiento valida reglas y emite mensajes con SIGNAL.
-- =====================================================================
USE taxi_central;
SET NAMES utf8mb4;

-- =====================================================================
-- CLIENTES
-- =====================================================================

DROP PROCEDURE IF EXISTS sp_cliente_crear;
DELIMITER $$
CREATE PROCEDURE sp_cliente_crear(
  IN  p_nombre    VARCHAR(120),
  IN  p_telefono  VARCHAR(50),
  IN  p_direccion VARCHAR(220),
  OUT p_id_cliente INT UNSIGNED
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_nombre   VARCHAR(120);
  DECLARE v_telefono VARCHAR(20);
  DECLARE v_dir      VARCHAR(200);

  SET v_nombre = TRIM(p_nombre);
  SET v_telefono = fn_normalizar_telefono(p_telefono);
  SET v_dir = NULLIF(TRIM(COALESCE(p_direccion, '')), '');

  IF v_nombre IS NULL OR CHAR_LENGTH(v_nombre) < 2 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El nombre del cliente es obligatorio (mínimo 2 caracteres).';
  END IF;
  IF CHAR_LENGTH(v_nombre) > 120 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El nombre del cliente no puede exceder 120 caracteres.';
  END IF;
  IF v_telefono IS NULL OR CHAR_LENGTH(v_telefono) < 7 OR CHAR_LENGTH(v_telefono) > 15 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El teléfono es obligatorio: entre 7 y 15 dígitos.';
  END IF;
  IF v_dir IS NOT NULL AND CHAR_LENGTH(v_dir) > 200 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La dirección no puede exceder 200 caracteres.';
  END IF;
  IF EXISTS (SELECT 1 FROM clientes c WHERE c.telefono = v_telefono) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Ya existe un cliente con ese teléfono.';
  END IF;

  INSERT INTO clientes (nombre, telefono, direccion)
  VALUES (v_nombre, v_telefono, v_dir);

  SET p_id_cliente = LAST_INSERT_ID();
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_cliente_actualizar;
DELIMITER $$
CREATE PROCEDURE sp_cliente_actualizar(
  IN p_id_cliente INT UNSIGNED,
  IN p_nombre     VARCHAR(120),
  IN p_telefono   VARCHAR(50),
  IN p_direccion  VARCHAR(220)
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_nombre   VARCHAR(120);
  DECLARE v_telefono VARCHAR(20);
  DECLARE v_dir      VARCHAR(200);
  DECLARE v_activo   TINYINT;

  SET v_nombre = TRIM(p_nombre);
  SET v_telefono = fn_normalizar_telefono(p_telefono);
  SET v_dir = NULLIF(TRIM(COALESCE(p_direccion, '')), '');

  SELECT activo INTO v_activo FROM clientes WHERE id_cliente = p_id_cliente;
  IF v_activo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El cliente indicado no existe.';
  END IF;
  IF v_activo = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El cliente está retirado; reactive antes de modificarlo.';
  END IF;
  IF v_nombre IS NULL OR CHAR_LENGTH(v_nombre) < 2 OR CHAR_LENGTH(v_nombre) > 120 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El nombre del cliente debe tener entre 2 y 120 caracteres.';
  END IF;
  IF v_telefono IS NULL OR CHAR_LENGTH(v_telefono) < 7 OR CHAR_LENGTH(v_telefono) > 15 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El teléfono debe contener entre 7 y 15 dígitos.';
  END IF;
  IF v_dir IS NOT NULL AND CHAR_LENGTH(v_dir) > 200 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La dirección no puede exceder 200 caracteres.';
  END IF;
  IF EXISTS (SELECT 1 FROM clientes c
              WHERE c.telefono = v_telefono AND c.id_cliente <> p_id_cliente) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Ya existe otro cliente con ese teléfono.';
  END IF;

  UPDATE clientes
     SET nombre = v_nombre,
         telefono = v_telefono,
         direccion = v_dir
   WHERE id_cliente = p_id_cliente;
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_cliente_retirar;
DELIMITER $$
CREATE PROCEDURE sp_cliente_retirar(
  IN p_id_cliente INT UNSIGNED,
  IN p_motivo     VARCHAR(200)
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_activo TINYINT;
  DECLARE v_activos INT;
  DECLARE v_motivo VARCHAR(200);

  SET v_motivo = NULLIF(TRIM(COALESCE(p_motivo, '')), '');
  SELECT activo INTO v_activo FROM clientes WHERE id_cliente = p_id_cliente;
  IF v_activo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El cliente indicado no existe.';
  END IF;
  IF v_activo = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El cliente ya está retirado.';
  END IF;
  IF v_motivo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Indique el motivo del retiro del cliente.';
  END IF;
  IF CHAR_LENGTH(v_motivo) > 200 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El motivo no puede exceder 200 caracteres.';
  END IF;
  SELECT COUNT(*) INTO v_activos
    FROM viajes v
   WHERE v.id_cliente = p_id_cliente
     AND v.estado IN ('SOLICITADO','ASIGNADO','EN_CURSO');
  IF v_activos > 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No se puede retirar: el cliente tiene viajes activos.';
  END IF;

  UPDATE clientes
     SET activo = 0,
         motivo_baja = v_motivo,
         fecha_baja = NOW()
   WHERE id_cliente = p_id_cliente;
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_cliente_reactivar;
DELIMITER $$
CREATE PROCEDURE sp_cliente_reactivar(IN p_id_cliente INT UNSIGNED)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_activo TINYINT;

  SELECT activo INTO v_activo FROM clientes WHERE id_cliente = p_id_cliente;
  IF v_activo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El cliente indicado no existe.';
  END IF;
  IF v_activo = 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El cliente ya está activo.';
  END IF;

  UPDATE clientes
     SET activo = 1,
         motivo_baja = NULL,
         fecha_baja = NULL
   WHERE id_cliente = p_id_cliente;
END$$
DELIMITER ;

-- =====================================================================
-- CONDUCTORES
-- =====================================================================

DROP PROCEDURE IF EXISTS sp_conductor_crear;
DELIMITER $$
CREATE PROCEDURE sp_conductor_crear(
  IN  p_nombre      VARCHAR(120),
  IN  p_telefono    VARCHAR(50),
  IN  p_licencia    VARCHAR(40),
  OUT p_id_conductor INT UNSIGNED
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_nombre   VARCHAR(120);
  DECLARE v_telefono VARCHAR(20);
  DECLARE v_licencia VARCHAR(30);

  SET v_nombre = TRIM(p_nombre);
  SET v_telefono = fn_normalizar_telefono(p_telefono);
  SET v_licencia = UPPER(TRIM(COALESCE(p_licencia, '')));

  IF v_nombre IS NULL OR CHAR_LENGTH(v_nombre) < 2 OR CHAR_LENGTH(v_nombre) > 120 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El nombre del conductor debe tener entre 2 y 120 caracteres.';
  END IF;
  IF v_telefono IS NULL OR CHAR_LENGTH(v_telefono) < 7 OR CHAR_LENGTH(v_telefono) > 15 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El teléfono del conductor debe tener entre 7 y 15 dígitos.';
  END IF;
  IF v_licencia NOT REGEXP '^[A-Z0-9-]{5,30}$' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La licencia debe tener de 5 a 30 caracteres (A-Z, 0-9 o guion).';
  END IF;
  IF EXISTS (SELECT 1 FROM conductores c WHERE c.num_licencia = v_licencia) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Ya existe un conductor con ese número de licencia.';
  END IF;

  INSERT INTO conductores (nombre, telefono, num_licencia, disponible, activo)
  VALUES (v_nombre, v_telefono, v_licencia, 1, 1);

  SET p_id_conductor = LAST_INSERT_ID();
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_conductor_actualizar;
DELIMITER $$
CREATE PROCEDURE sp_conductor_actualizar(
  IN p_id_conductor INT UNSIGNED,
  IN p_nombre       VARCHAR(120),
  IN p_telefono     VARCHAR(50),
  IN p_licencia     VARCHAR(40)
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_nombre   VARCHAR(120);
  DECLARE v_telefono VARCHAR(20);
  DECLARE v_licencia VARCHAR(30);
  DECLARE v_activo   TINYINT;

  SET v_nombre = TRIM(p_nombre);
  SET v_telefono = fn_normalizar_telefono(p_telefono);
  SET v_licencia = UPPER(TRIM(COALESCE(p_licencia, '')));

  SELECT activo INTO v_activo FROM conductores WHERE id_conductor = p_id_conductor;
  IF v_activo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor indicado no existe.';
  END IF;
  IF v_activo = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor está retirado; reactive antes de modificarlo.';
  END IF;
  IF v_nombre IS NULL OR CHAR_LENGTH(v_nombre) < 2 OR CHAR_LENGTH(v_nombre) > 120 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El nombre del conductor debe tener entre 2 y 120 caracteres.';
  END IF;
  IF v_telefono IS NULL OR CHAR_LENGTH(v_telefono) < 7 OR CHAR_LENGTH(v_telefono) > 15 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El teléfono del conductor debe tener entre 7 y 15 dígitos.';
  END IF;
  IF v_licencia NOT REGEXP '^[A-Z0-9-]{5,30}$' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La licencia debe tener de 5 a 30 caracteres (A-Z, 0-9 o guion).';
  END IF;
  IF EXISTS (SELECT 1 FROM conductores c
              WHERE c.num_licencia = v_licencia AND c.id_conductor <> p_id_conductor) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Ya existe otro conductor con esa licencia.';
  END IF;

  UPDATE conductores
     SET nombre = v_nombre,
         telefono = v_telefono,
         num_licencia = v_licencia
   WHERE id_conductor = p_id_conductor;
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_conductor_disponibilidad;
DELIMITER $$
CREATE PROCEDURE sp_conductor_disponibilidad(
  IN p_id_conductor INT UNSIGNED,
  IN p_disponible   TINYINT
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_activo   TINYINT;
  DECLARE v_en_viaje INT;

  IF p_disponible NOT IN (0,1) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La disponibilidad debe ser 0 o 1.';
  END IF;

  SELECT activo INTO v_activo FROM conductores WHERE id_conductor = p_id_conductor;
  IF v_activo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor indicado no existe.';
  END IF;
  IF v_activo = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No se puede cambiar la disponibilidad de un conductor retirado.';
  END IF;

  SELECT COUNT(*) INTO v_en_viaje
    FROM viajes v
   WHERE v.id_conductor = p_id_conductor AND v.estado = 'EN_CURSO';
  IF v_en_viaje > 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor tiene un viaje en curso; finalícelo primero.';
  END IF;

  UPDATE conductores SET disponible = p_disponible WHERE id_conductor = p_id_conductor;
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_conductor_retirar;
DELIMITER $$
CREATE PROCEDURE sp_conductor_retirar(
  IN p_id_conductor INT UNSIGNED,
  IN p_motivo       VARCHAR(200)
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_activo TINYINT;
  DECLARE v_activos INT;
  DECLARE v_motivo VARCHAR(200);

  SET v_motivo = NULLIF(TRIM(COALESCE(p_motivo, '')), '');
  SELECT activo INTO v_activo FROM conductores WHERE id_conductor = p_id_conductor;
  IF v_activo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor indicado no existe.';
  END IF;
  IF v_activo = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor ya está retirado.';
  END IF;
  IF v_motivo IS NULL OR CHAR_LENGTH(v_motivo) > 200 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Indique un motivo de retiro (máximo 200 caracteres).';
  END IF;
  SELECT COUNT(*) INTO v_activos
    FROM viajes v
   WHERE v.id_conductor = p_id_conductor
     AND v.estado IN ('ASIGNADO','EN_CURSO');
  IF v_activos > 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No se puede retirar: el conductor tiene viajes activos.';
  END IF;

  UPDATE conductores
     SET activo = 0,
         disponible = 0,
         motivo_baja = v_motivo,
         fecha_baja = NOW()
   WHERE id_conductor = p_id_conductor;
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_conductor_reactivar;
DELIMITER $$
CREATE PROCEDURE sp_conductor_reactivar(IN p_id_conductor INT UNSIGNED)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_activo TINYINT;

  SELECT activo INTO v_activo FROM conductores WHERE id_conductor = p_id_conductor;
  IF v_activo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor indicado no existe.';
  END IF;
  IF v_activo = 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor ya está activo.';
  END IF;

  UPDATE conductores
     SET activo = 1,
         disponible = 1,
         motivo_baja = NULL,
         fecha_baja = NULL
   WHERE id_conductor = p_id_conductor;
END$$
DELIMITER ;

-- =====================================================================
-- VEHÍCULOS
-- =====================================================================

DROP PROCEDURE IF EXISTS sp_vehiculo_crear;
DELIMITER $$
CREATE PROCEDURE sp_vehiculo_crear(
  IN  p_placa      VARCHAR(30),
  IN  p_marca      VARCHAR(60),
  IN  p_modelo     VARCHAR(60),
  IN  p_capacidad  TINYINT UNSIGNED,
  OUT p_id_vehiculo INT UNSIGNED
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_placa VARCHAR(10);
  DECLARE v_marca VARCHAR(60);
  DECLARE v_modelo VARCHAR(60);

  SET v_placa = fn_normalizar_placa(p_placa);
  SET v_marca = TRIM(p_marca);
  SET v_modelo = TRIM(p_modelo);

  IF v_placa NOT REGEXP '^[A-Z0-9]{5,8}$' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Placa inválida: use de 5 a 8 letras o números (estándar CDMX).';
  END IF;
  IF v_marca IS NULL OR CHAR_LENGTH(v_marca) < 2 OR CHAR_LENGTH(v_marca) > 60 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La marca debe tener entre 2 y 60 caracteres.';
  END IF;
  IF v_modelo IS NULL OR CHAR_LENGTH(v_modelo) < 1 OR CHAR_LENGTH(v_modelo) > 60 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El modelo debe tener entre 1 y 60 caracteres.';
  END IF;
  IF p_capacidad IS NULL OR p_capacidad < 1 OR p_capacidad > 8 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La capacidad debe estar entre 1 y 8 pasajeros.';
  END IF;
  IF EXISTS (SELECT 1 FROM vehiculos v WHERE v.activo = 1 AND v.placa = v_placa) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Ya existe un vehículo activo con esa placa.';
  END IF;

  INSERT INTO vehiculos (placa, marca, modelo, capacidad, disponible, activo)
  VALUES (v_placa, v_marca, v_modelo, p_capacidad, 1, 1);

  SET p_id_vehiculo = LAST_INSERT_ID();
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_vehiculo_actualizar;
DELIMITER $$
CREATE PROCEDURE sp_vehiculo_actualizar(
  IN p_id_vehiculo INT UNSIGNED,
  IN p_placa       VARCHAR(30),
  IN p_marca       VARCHAR(60),
  IN p_modelo      VARCHAR(60),
  IN p_capacidad   TINYINT UNSIGNED
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_placa VARCHAR(10);
  DECLARE v_marca VARCHAR(60);
  DECLARE v_modelo VARCHAR(60);
  DECLARE v_activo TINYINT;
  DECLARE v_exceden INT;

  SET v_placa = fn_normalizar_placa(p_placa);
  SET v_marca = TRIM(p_marca);
  SET v_modelo = TRIM(p_modelo);

  SELECT activo INTO v_activo FROM vehiculos WHERE id_vehiculo = p_id_vehiculo;
  IF v_activo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo indicado no existe.';
  END IF;
  IF v_activo = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo está retirado; reactive antes de modificarlo.';
  END IF;
  IF v_placa NOT REGEXP '^[A-Z0-9]{5,8}$' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Placa inválida: use de 5 a 8 letras o números.';
  END IF;
  IF v_marca IS NULL OR CHAR_LENGTH(v_marca) < 2 OR CHAR_LENGTH(v_marca) > 60 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La marca debe tener entre 2 y 60 caracteres.';
  END IF;
  IF v_modelo IS NULL OR CHAR_LENGTH(v_modelo) < 1 OR CHAR_LENGTH(v_modelo) > 60 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El modelo debe tener entre 1 y 60 caracteres.';
  END IF;
  IF p_capacidad IS NULL OR p_capacidad < 1 OR p_capacidad > 8 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La capacidad debe estar entre 1 y 8 pasajeros.';
  END IF;
  IF EXISTS (SELECT 1 FROM vehiculos v
              WHERE v.activo = 1 AND v.placa = v_placa AND v.id_vehiculo <> p_id_vehiculo) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Ya existe otro vehículo activo con esa placa.';
  END IF;
  SELECT COUNT(*) INTO v_exceden
    FROM viajes t
   WHERE t.id_vehiculo = p_id_vehiculo
     AND t.estado IN ('ASIGNADO','EN_CURSO')
     AND t.num_pasajeros > p_capacidad;
  IF v_exceden > 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La nueva capacidad es menor a la de viajes activos asignados.';
  END IF;

  UPDATE vehiculos
     SET placa = v_placa,
         marca = v_marca,
         modelo = v_modelo,
         capacidad = p_capacidad
   WHERE id_vehiculo = p_id_vehiculo;
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_vehiculo_disponibilidad;
DELIMITER $$
CREATE PROCEDURE sp_vehiculo_disponibilidad(
  IN p_id_vehiculo INT UNSIGNED,
  IN p_disponible   TINYINT
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_activo TINYINT;
  DECLARE v_en_viaje INT;

  IF p_disponible NOT IN (0,1) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La disponibilidad debe ser 0 o 1.';
  END IF;

  SELECT activo INTO v_activo FROM vehiculos WHERE id_vehiculo = p_id_vehiculo;
  IF v_activo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo indicado no existe.';
  END IF;
  IF v_activo = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No se puede cambiar la disponibilidad de un vehículo retirado.';
  END IF;

  SELECT COUNT(*) INTO v_en_viaje
    FROM viajes t
   WHERE t.id_vehiculo = p_id_vehiculo AND t.estado = 'EN_CURSO';
  IF v_en_viaje > 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo está en un viaje en curso; finalícelo primero.';
  END IF;

  UPDATE vehiculos SET disponible = p_disponible WHERE id_vehiculo = p_id_vehiculo;
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_vehiculo_retirar;
DELIMITER $$
CREATE PROCEDURE sp_vehiculo_retirar(
  IN p_id_vehiculo INT UNSIGNED,
  IN p_motivo       VARCHAR(200)
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_activo TINYINT;
  DECLARE v_activos INT;
  DECLARE v_motivo VARCHAR(200);

  SET v_motivo = NULLIF(TRIM(COALESCE(p_motivo, '')), '');
  SELECT activo INTO v_activo FROM vehiculos WHERE id_vehiculo = p_id_vehiculo;
  IF v_activo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo indicado no existe.';
  END IF;
  IF v_activo = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo ya está retirado.';
  END IF;
  IF v_motivo IS NULL OR CHAR_LENGTH(v_motivo) > 200 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Indique un motivo de retiro (máximo 200 caracteres).';
  END IF;
  SELECT COUNT(*) INTO v_activos
    FROM viajes t
   WHERE t.id_vehiculo = p_id_vehiculo
     AND t.estado IN ('ASIGNADO','EN_CURSO');
  IF v_activos > 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No se puede retirar: el vehículo tiene viajes activos.';
  END IF;

  UPDATE vehiculos
     SET activo = 0,
         disponible = 0,
         motivo_baja = v_motivo,
         fecha_baja = NOW()
   WHERE id_vehiculo = p_id_vehiculo;
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_vehiculo_reactivar;
DELIMITER $$
CREATE PROCEDURE sp_vehiculo_reactivar(IN p_id_vehiculo INT UNSIGNED)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_activo TINYINT;
  DECLARE v_placa  VARCHAR(10);
  DECLARE v_otro   INT;

  SELECT activo, placa INTO v_activo, v_placa
    FROM vehiculos WHERE id_vehiculo = p_id_vehiculo;
  IF v_activo IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo indicado no existe.';
  END IF;
  IF v_activo = 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo ya está activo.';
  END IF;
  SELECT COUNT(*) INTO v_otro
    FROM vehiculos v
   WHERE v.activo = 1 AND v.placa = v_placa AND v.id_vehiculo <> p_id_vehiculo;
  IF v_otro > 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No se puede reactivar: otro vehículo activo usa esa placa.';
  END IF;

  UPDATE vehiculos
     SET activo = 1,
         disponible = 1,
         motivo_baja = NULL,
         fecha_baja = NULL
   WHERE id_vehiculo = p_id_vehiculo;
END$$
DELIMITER ;

-- =====================================================================
-- TARIFAS DE REFERENCIA
-- =====================================================================

DROP PROCEDURE IF EXISTS sp_tarifa_crear;
DELIMITER $$
CREATE PROCEDURE sp_tarifa_crear(
  IN  p_nombre VARCHAR(80),
  IN  p_monto  DECIMAL(10,2),
  OUT p_id_tarifa INT UNSIGNED
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_nombre VARCHAR(80);

  SET v_nombre = TRIM(p_nombre);
  IF v_nombre IS NULL OR CHAR_LENGTH(v_nombre) < 2 OR CHAR_LENGTH(v_nombre) > 80 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El nombre de la tarifa debe tener entre 2 y 80 caracteres.';
  END IF;
  IF p_monto IS NULL OR p_monto < 0 OR p_monto > 99999999.99 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El monto de la tarifa no es válido.';
  END IF;
  IF EXISTS (SELECT 1 FROM tarifas t WHERE t.nombre = v_nombre) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Ya existe una tarifa con ese nombre.';
  END IF;

  INSERT INTO tarifas (nombre, monto, activa) VALUES (v_nombre, p_monto, 1);
  SET p_id_tarifa = LAST_INSERT_ID();
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_tarifa_actualizar;
DELIMITER $$
CREATE PROCEDURE sp_tarifa_actualizar(
  IN p_id_tarifa INT UNSIGNED,
  IN p_nombre    VARCHAR(80),
  IN p_monto     DECIMAL(10,2),
  IN p_activa    TINYINT
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_nombre VARCHAR(80);
  DECLARE v_existe INT;

  SET v_nombre = TRIM(p_nombre);
  SELECT COUNT(*) INTO v_existe FROM tarifas t WHERE t.id_tarifa = p_id_tarifa;
  IF v_existe = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La tarifa indicada no existe.';
  END IF;
  IF v_nombre IS NULL OR CHAR_LENGTH(v_nombre) < 2 OR CHAR_LENGTH(v_nombre) > 80 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El nombre de la tarifa debe tener entre 2 y 80 caracteres.';
  END IF;
  IF p_monto IS NULL OR p_monto < 0 OR p_monto > 99999999.99 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El monto de la tarifa no es válido.';
  END IF;
  IF p_activa NOT IN (0,1) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El estado de la tarifa debe ser 0 o 1.';
  END IF;
  IF EXISTS (SELECT 1 FROM tarifas t WHERE t.nombre = v_nombre AND t.id_tarifa <> p_id_tarifa) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Ya existe otra tarifa con ese nombre.';
  END IF;

  UPDATE tarifas
     SET nombre = v_nombre,
         monto = p_monto,
         activa = p_activa
   WHERE id_tarifa = p_id_tarifa;
END$$
DELIMITER ;

-- =====================================================================
-- VIAJES Y ASIGNACIONES
-- =====================================================================

DROP PROCEDURE IF EXISTS sp_viaje_crear;
DELIMITER $$
CREATE PROCEDURE sp_viaje_crear(
  IN  p_id_cliente          INT UNSIGNED,
  IN  p_telefono            VARCHAR(50),
  IN  p_origen              VARCHAR(200),
  IN  p_destino             VARCHAR(200),
  IN  p_modalidad           VARCHAR(20),
  IN  p_fecha_solicitada    DATETIME,
  IN  p_num_pasajeros       TINYINT UNSIGNED,
  IN  p_id_tarifa           INT UNSIGNED,
  IN  p_tarifa_acordada     DECIMAL(10,2),
  OUT p_id_viaje            BIGINT UNSIGNED
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_telefono    VARCHAR(20);
  DECLARE v_tel_cliente VARCHAR(20);
  DECLARE v_origen      VARCHAR(200);
  DECLARE v_destino     VARCHAR(200);
  DECLARE v_modalidad   VARCHAR(20);
  DECLARE v_fecha       DATETIME;
  DECLARE v_tarifa      DECIMAL(10,2);
  DECLARE v_monto_ref   DECIMAL(10,2);

  SET v_telefono = fn_normalizar_telefono(p_telefono);
  SET v_origen = TRIM(p_origen);
  SET v_destino = TRIM(p_destino);
  SET v_modalidad = UPPER(TRIM(COALESCE(p_modalidad, '')));
  SET v_fecha = COALESCE(p_fecha_solicitada, NOW());
  SET v_tarifa = p_tarifa_acordada;

  IF p_id_cliente IS NOT NULL THEN
    SET v_tel_cliente = NULL;
    SELECT c.telefono INTO v_tel_cliente
      FROM clientes c
     WHERE c.id_cliente = p_id_cliente AND c.activo = 1;
    IF v_tel_cliente IS NULL THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El cliente no existe o está retirado.';
    END IF;
    IF v_telefono = '' THEN
      SET v_telefono = v_tel_cliente;
    END IF;
  END IF;

  IF v_telefono = '' OR CHAR_LENGTH(v_telefono) < 7 OR CHAR_LENGTH(v_telefono) > 15 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El teléfono de contacto es obligatorio (7 a 15 dígitos).';
  END IF;
  IF v_origen IS NULL OR CHAR_LENGTH(v_origen) < 3 OR CHAR_LENGTH(v_origen) > 200 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El origen es obligatorio (entre 3 y 200 caracteres).';
  END IF;
  IF v_destino IS NULL OR CHAR_LENGTH(v_destino) < 3 OR CHAR_LENGTH(v_destino) > 200 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El destino es obligatorio (entre 3 y 200 caracteres).';
  END IF;
  IF v_modalidad NOT IN ('INMEDIATO','PROGRAMADO') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La modalidad debe ser INMEDIATO o PROGRAMADO.';
  END IF;
  IF v_modalidad = 'PROGRAMADO' AND v_fecha <= NOW() THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje programado debe tener fecha y hora futuras.';
  END IF;
  IF v_modalidad = 'INMEDIATO' AND v_fecha < (NOW() - INTERVAL 15 MINUTE) THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje inmediato no puede registrarse con más de 15 minutos de atraso.';
  END IF;
  IF p_num_pasajeros IS NULL OR p_num_pasajeros < 1 OR p_num_pasajeros > 8 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El número de pasajeros debe estar entre 1 y 8.';
  END IF;

  IF p_id_tarifa IS NOT NULL THEN
    SET v_monto_ref = NULL;
    SELECT t.monto INTO v_monto_ref
      FROM tarifas t
     WHERE t.id_tarifa = p_id_tarifa AND t.activa = 1;
    IF v_monto_ref IS NULL THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La tarifa de referencia no existe o está inactiva.';
    END IF;
    IF v_tarifa IS NULL THEN
      SET v_tarifa = v_monto_ref;
    END IF;
  END IF;

  IF v_tarifa IS NULL OR v_tarifa < 0 OR v_tarifa > 99999999.99 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La tarifa acordada es obligatoria y no puede ser negativa.';
  END IF;

  INSERT INTO viajes (
    id_cliente, telefono_contacto, origen, destino, modalidad,
    fecha_hora_solicitud, fecha_hora_solicitada, num_pasajeros,
    id_tarifa, tarifa_acordada, estado
  ) VALUES (
    p_id_cliente, v_telefono, v_origen, v_destino, v_modalidad,
    NOW(), v_fecha, p_num_pasajeros,
    p_id_tarifa, v_tarifa, 'SOLICITADO'
  );

  SET p_id_viaje = LAST_INSERT_ID();
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_viaje_actualizar;
DELIMITER $$
CREATE PROCEDURE sp_viaje_actualizar(
  IN p_id_viaje          BIGINT UNSIGNED,
  IN p_telefono          VARCHAR(50),
  IN p_origen            VARCHAR(200),
  IN p_destino           VARCHAR(200),
  IN p_modalidad         VARCHAR(20),
  IN p_fecha_solicitada  DATETIME,
  IN p_num_pasajeros     TINYINT UNSIGNED,
  IN p_id_tarifa         INT UNSIGNED,
  IN p_tarifa_acordada   DECIMAL(10,2)
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_estado      VARCHAR(20);
  DECLARE v_telefono    VARCHAR(20);
  DECLARE v_tel_cliente VARCHAR(20);
  DECLARE v_origen      VARCHAR(200);
  DECLARE v_destino     VARCHAR(200);
  DECLARE v_modalidad   VARCHAR(20);
  DECLARE v_fecha       DATETIME;
  DECLARE v_tarifa      DECIMAL(10,2);
  DECLARE v_monto_ref   DECIMAL(10,2);

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  START TRANSACTION;
  SET v_telefono = fn_normalizar_telefono(p_telefono);
  SET v_origen = TRIM(p_origen);
  SET v_destino = TRIM(p_destino);
  SET v_modalidad = UPPER(TRIM(COALESCE(p_modalidad, '')));
  SET v_fecha = p_fecha_solicitada;
  SET v_tarifa = p_tarifa_acordada;

  SET v_estado = NULL;
  SELECT v.estado, v.telefono_contacto
    INTO v_estado, v_tel_cliente
    FROM viajes v
   WHERE v.id_viaje = p_id_viaje
   FOR UPDATE;
  IF v_estado IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El viaje indicado no existe.';
  END IF;
  IF v_estado <> 'SOLICITADO' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Solo se puede editar una solicitud que aún no ha sido asignada.';
  END IF;
  IF v_telefono = '' THEN
    SET v_telefono = v_tel_cliente;
  END IF;
  IF v_telefono = '' OR CHAR_LENGTH(v_telefono) < 7 OR CHAR_LENGTH(v_telefono) > 15 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El teléfono de contacto es obligatorio (7 a 15 dígitos).';
  END IF;
  IF v_origen IS NULL OR CHAR_LENGTH(v_origen) < 3 OR CHAR_LENGTH(v_origen) > 200 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El origen es obligatorio (entre 3 y 200 caracteres).';
  END IF;
  IF v_destino IS NULL OR CHAR_LENGTH(v_destino) < 3 OR CHAR_LENGTH(v_destino) > 200 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El destino es obligatorio (entre 3 y 200 caracteres).';
  END IF;
  IF v_modalidad NOT IN ('INMEDIATO','PROGRAMADO') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La modalidad debe ser INMEDIATO o PROGRAMADO.';
  END IF;
  IF v_fecha IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La fecha y hora solicitada es obligatoria.';
  END IF;
  IF v_modalidad = 'PROGRAMADO' AND v_fecha <= NOW() THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje programado debe tener fecha y hora futuras.';
  END IF;
  IF p_num_pasajeros IS NULL OR p_num_pasajeros < 1 OR p_num_pasajeros > 8 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El número de pasajeros debe estar entre 1 y 8.';
  END IF;

  IF p_id_tarifa IS NOT NULL THEN
    SET v_monto_ref = NULL;
    SELECT t.monto INTO v_monto_ref
      FROM tarifas t
     WHERE t.id_tarifa = p_id_tarifa AND t.activa = 1;
    IF v_monto_ref IS NULL THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La tarifa de referencia no existe o está inactiva.';
    END IF;
    IF v_tarifa IS NULL THEN
      SET v_tarifa = v_monto_ref;
    END IF;
  END IF;
  IF v_tarifa IS NULL OR v_tarifa < 0 OR v_tarifa > 99999999.99 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'La tarifa acordada es obligatoria y no puede ser negativa.';
  END IF;

  UPDATE viajes
     SET telefono_contacto = v_telefono,
         origen = v_origen,
         destino = v_destino,
         modalidad = v_modalidad,
         fecha_hora_solicitada = v_fecha,
         num_pasajeros = p_num_pasajeros,
         id_tarifa = p_id_tarifa,
         tarifa_acordada = v_tarifa
   WHERE id_viaje = p_id_viaje;

  COMMIT;
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_viaje_asignar;
DELIMITER $$
CREATE PROCEDURE sp_viaje_asignar(
  IN p_id_viaje    BIGINT UNSIGNED,
  IN p_id_conductor INT UNSIGNED,
  IN p_id_vehiculo  INT UNSIGNED
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_estado       VARCHAR(20);
  DECLARE v_pasajeros    TINYINT UNSIGNED;
  DECLARE v_inicio       DATETIME;
  DECLARE v_fin          DATETIME;
  DECLARE v_dur_driver   INT;
  DECLARE v_disp_driver  TINYINT;
  DECLARE v_activo_driver TINYINT;
  DECLARE v_disp_veh     TINYINT;
  DECLARE v_activo_veh   TINYINT;
  DECLARE v_capacidad    TINYINT UNSIGNED;
  DECLARE v_traslape_c   INT;
  DECLARE v_traslape_v   INT;
  DECLARE v_estado_viaje VARCHAR(20) DEFAULT NULL;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  START TRANSACTION;

  SET v_estado = NULL;
  SELECT v.estado, v.num_pasajeros, v.fecha_hora_solicitada, v.duracion_estimada_min
    INTO v_estado, v_pasajeros, v_inicio, v_dur_driver
    FROM viajes v
   WHERE v.id_viaje = p_id_viaje
   FOR UPDATE;
  IF v_estado IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El viaje indicado no existe.';
  END IF;
  IF v_estado <> 'SOLICITADO' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Solo se pueden asignar viajes en estado SOLICITADO.';
  END IF;

  SET v_disp_driver = NULL;
  SELECT c.disponible, c.activo INTO v_disp_driver, v_activo_driver
    FROM conductores c
   WHERE c.id_conductor = p_id_conductor
   FOR UPDATE;
  IF v_disp_driver IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor indicado no existe.';
  END IF;
  IF v_activo_driver = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor está retirado y no puede asignarse.';
  END IF;
  IF v_disp_driver = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor no está disponible.';
  END IF;

  SET v_disp_veh = NULL;
  SELECT v.disponible, v.activo, v.capacidad
    INTO v_disp_veh, v_activo_veh, v_capacidad
    FROM vehiculos v
   WHERE v.id_vehiculo = p_id_vehiculo
   FOR UPDATE;
  IF v_disp_veh IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo indicado no existe.';
  END IF;
  IF v_activo_veh = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo está retirado y no puede asignarse.';
  END IF;
  IF v_disp_veh = 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo no está disponible.';
  END IF;
  IF v_capacidad < v_pasajeros THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo no tiene capacidad suficiente para los pasajeros.';
  END IF;

  SET v_fin = DATE_ADD(v_inicio, INTERVAL v_dur_driver MINUTE);

  SELECT COUNT(*) INTO v_traslape_c
    FROM viajes x
   WHERE x.id_conductor = p_id_conductor
     AND x.id_viaje <> p_id_viaje
     AND x.estado IN ('ASIGNADO','EN_CURSO')
     AND x.fecha_hora_solicitada < v_fin
     AND DATE_ADD(x.fecha_hora_solicitada, INTERVAL x.duracion_estimada_min MINUTE) > v_inicio;
  IF v_traslape_c > 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor tiene otro viaje que se traslapa (ventana de 60 min).';
  END IF;

  SELECT COUNT(*) INTO v_traslape_v
    FROM viajes x
   WHERE x.id_vehiculo = p_id_vehiculo
     AND x.id_viaje <> p_id_viaje
     AND x.estado IN ('ASIGNADO','EN_CURSO')
     AND x.fecha_hora_solicitada < v_fin
     AND DATE_ADD(x.fecha_hora_solicitada, INTERVAL x.duracion_estimada_min MINUTE) > v_inicio;
  IF v_traslape_v > 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El vehículo tiene otro viaje que se traslapa (ventana de 60 min).';
  END IF;

  -- Guardia adicional de concurrencia: el conductor no puede tener otro
  -- viaje en curso mientras se le asigna uno nuevo.
  SELECT estado INTO v_estado_viaje
    FROM viajes x
   WHERE x.id_conductor = p_id_conductor
     AND x.estado = 'EN_CURSO'
   LIMIT 1;
  IF v_estado_viaje = 'EN_CURSO' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor tiene un viaje en curso.';
  END IF;

  UPDATE viajes
     SET id_conductor = p_id_conductor,
         id_vehiculo = p_id_vehiculo,
         estado = 'ASIGNADO'
   WHERE id_viaje = p_id_viaje;

  COMMIT;
END$$
DELIMITER ;

DROP PROCEDURE IF EXISTS sp_viaje_actualizar_estado;
DELIMITER $$
CREATE PROCEDURE sp_viaje_actualizar_estado(
  IN p_id_viaje   BIGINT UNSIGNED,
  IN p_nuevo_estado VARCHAR(20)
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_estado      VARCHAR(20);
  DECLARE v_conductor   INT UNSIGNED;
  DECLARE v_vehiculo    INT UNSIGNED;
  DECLARE v_nuevo       VARCHAR(20);
  DECLARE v_otro        INT;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  START TRANSACTION;
  SET v_nuevo = UPPER(TRIM(COALESCE(p_nuevo_estado, '')));
  IF v_nuevo NOT IN ('ASIGNADO','EN_CURSO','COMPLETADO','CANCELADO','SOLICITADO') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Estado de viaje no válido.';
  END IF;

  SET v_estado = NULL;
  SELECT v.estado, v.id_conductor, v.id_vehiculo
    INTO v_estado, v_conductor, v_vehiculo
    FROM viajes v
   WHERE v.id_viaje = p_id_viaje
   FOR UPDATE;
  IF v_estado IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El viaje indicado no existe.';
  END IF;
  IF v_estado = v_nuevo THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El viaje ya se encuentra en ese estado.';
  END IF;

  IF v_nuevo = 'ASIGNADO' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Para asignar recursos use la opción de asignación.';
  ELSEIF v_nuevo = 'SOLICITADO' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Un viaje no puede regresar al estado SOLICITADO.';
  ELSEIF v_nuevo = 'EN_CURSO' THEN
    IF v_estado <> 'ASIGNADO' THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Solo un viaje ASIGNADO puede pasar a EN_CURSO.';
    END IF;
    SELECT COUNT(*) INTO v_otro
      FROM viajes x
     WHERE x.id_viaje <> p_id_viaje
       AND x.estado = 'EN_CURSO'
       AND (x.id_conductor = v_conductor OR x.id_vehiculo = v_vehiculo);
    IF v_otro > 0 THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El conductor o vehículo ya tiene otro viaje en curso.';
    END IF;
    UPDATE viajes
       SET estado = 'EN_CURSO',
           fecha_hora_inicio = NOW()
     WHERE id_viaje = p_id_viaje;
  ELSEIF v_nuevo = 'COMPLETADO' THEN
    IF v_estado <> 'EN_CURSO' THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Solo un viaje EN_CURSO puede completarse.';
    END IF;
    UPDATE viajes
       SET estado = 'COMPLETADO',
           fecha_hora_fin = NOW()
     WHERE id_viaje = p_id_viaje;
  ELSEIF v_nuevo = 'CANCELADO' THEN
    IF v_estado NOT IN ('SOLICITADO','ASIGNADO','EN_CURSO') THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El viaje ya está completado o cancelado.';
    END IF;
    IF EXISTS (SELECT 1 FROM pagos p WHERE p.id_viaje = p_id_viaje) THEN
      SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No se puede cancelar un viaje con pago registrado.';
    END IF;
    UPDATE viajes
       SET estado = 'CANCELADO',
           fecha_hora_fin = CASE WHEN v_estado = 'EN_CURSO' THEN NOW() ELSE fecha_hora_fin END
     WHERE id_viaje = p_id_viaje;
  END IF;

  COMMIT;
END$$
DELIMITER ;

-- =====================================================================
-- PAGOS
-- =====================================================================

DROP PROCEDURE IF EXISTS sp_pago_registrar;
DELIMITER $$
CREATE PROCEDURE sp_pago_registrar(
  IN p_id_viaje BIGINT UNSIGNED,
  IN p_importe  DECIMAL(10,2),
  IN p_metodo   VARCHAR(20)
)
SQL SECURITY DEFINER
BEGIN
  DECLARE v_estado    VARCHAR(20);
  DECLARE v_pagado    TINYINT;
  DECLARE v_tarifa    DECIMAL(10,2);
  DECLARE v_metodo    VARCHAR(20);
  DECLARE v_pago_existente INT;

  DECLARE EXIT HANDLER FOR SQLEXCEPTION
  BEGIN
    ROLLBACK;
    RESIGNAL;
  END;

  SET v_metodo = UPPER(TRIM(COALESCE(p_metodo, '')));
  IF v_metodo NOT IN ('EFECTIVO','TARJETA','TRANSFERENCIA') THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Método de pago inválido (EFECTIVO, TARJETA o TRANSFERENCIA).';
  END IF;
  IF p_importe IS NULL OR p_importe < 0 OR p_importe > 99999999.99 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El importe del pago no es válido.';
  END IF;

  START TRANSACTION;
  SET v_estado = NULL;
  SELECT v.estado, v.pagado, v.tarifa_acordada
    INTO v_estado, v_pagado, v_tarifa
    FROM viajes v
   WHERE v.id_viaje = p_id_viaje
   FOR UPDATE;
  IF v_estado IS NULL THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'No existe el viaje indicado.';
  END IF;
  IF v_estado <> 'COMPLETADO' THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Solo se puede pagar un viaje COMPLETADO.';
  END IF;
  IF v_pagado = 1 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El viaje ya tiene un pago registrado.';
  END IF;
  SELECT COUNT(*) INTO v_pago_existente FROM pagos p WHERE p.id_viaje = p_id_viaje;
  IF v_pago_existente > 0 THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El viaje ya tiene un pago registrado.';
  END IF;
  IF p_importe <> v_tarifa THEN
    SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'El importe debe ser exactamente igual a la tarifa acordada.';
  END IF;

  INSERT INTO pagos (id_viaje, importe, metodo, fecha_pago)
  VALUES (p_id_viaje, p_importe, v_metodo, NOW());

  COMMIT;
END$$
DELIMITER ;
