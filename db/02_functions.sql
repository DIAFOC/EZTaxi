-- =====================================================================
-- Sitio de Taxis Central — Funciones almacenadas
-- =====================================================================
USE taxi_central;
SET NAMES utf8mb4;

-- Normaliza un teléfono dejando solamente dígitos.
-- Se usa desde procedimientos y triggers; la aplicación replica la regla
-- para dar mensajes inmediatos.
DROP FUNCTION IF EXISTS fn_normalizar_telefono;
DELIMITER $$
CREATE FUNCTION fn_normalizar_telefono(p_telefono VARCHAR(50))
RETURNS VARCHAR(20)
    DETERMINISTIC
    SQL SECURITY DEFINER
BEGIN
  RETURN LEFT(REGEXP_REPLACE(COALESCE(p_telefono, ''), '[^0-9]', ''), 20);
END$$
DELIMITER ;

-- Normaliza una placa: mayúsculas y solo caracteres A-Z/0-9.
-- Estándar inspirado en el control vehicular de la CDMX.
DROP FUNCTION IF EXISTS fn_normalizar_placa;
DELIMITER $$
CREATE FUNCTION fn_normalizar_placa(p_placa VARCHAR(50))
RETURNS VARCHAR(10)
    DETERMINISTIC
    SQL SECURITY DEFINER
BEGIN
  RETURN LEFT(UPPER(REGEXP_REPLACE(COALESCE(p_placa, ''), '[^A-Za-z0-9]', '')), 10);
END$$
DELIMITER ;

-- Importe total cobrado de un viaje (0 si aún no tiene pago).
DROP FUNCTION IF EXISTS fn_total_cobrado_viaje;
DELIMITER $$
CREATE FUNCTION fn_total_cobrado_viaje(p_id_viaje BIGINT UNSIGNED)
RETURNS DECIMAL(10,2)
    READS SQL DATA
    SQL SECURITY DEFINER
BEGIN
  DECLARE v_total DECIMAL(10,2) DEFAULT 0.00;

  SELECT COALESCE(SUM(p.importe), 0.00)
    INTO v_total
    FROM pagos p
   WHERE p.id_viaje = p_id_viaje;

  RETURN v_total;
END$$
DELIMITER ;

-- Ingresos cobrados en un intervalo inclusivo de fechas.
-- Devuelve 0.00 cuando no hay pagos o el intervalo es inválido.
DROP FUNCTION IF EXISTS fn_ingresos_periodo;
DELIMITER $$
CREATE FUNCTION fn_ingresos_periodo(p_desde DATE, p_hasta DATE)
RETURNS DECIMAL(10,2)
    READS SQL DATA
    SQL SECURITY DEFINER
BEGIN
  DECLARE v_total DECIMAL(10,2) DEFAULT 0.00;

  IF p_desde IS NULL OR p_hasta IS NULL OR p_desde > p_hasta THEN
    RETURN 0.00;
  END IF;

  SELECT COALESCE(SUM(p.importe), 0.00)
    INTO v_total
    FROM pagos p
   WHERE DATE(p.fecha_pago) BETWEEN p_desde AND p_hasta;

  RETURN v_total;
END$$
DELIMITER ;

-- Cantidad de viajes COMPLETADOS de un conductor en un intervalo de fechas.
-- Los viajes cancelados no se cuentan.
DROP FUNCTION IF EXISTS fn_viajes_completados_conductor;
DELIMITER $$
CREATE FUNCTION fn_viajes_completados_conductor(
    p_id_conductor INT UNSIGNED,
    p_desde DATE,
    p_hasta DATE
)
RETURNS INT UNSIGNED
    READS SQL DATA
    SQL SECURITY DEFINER
BEGIN
  DECLARE v_total INT UNSIGNED DEFAULT 0;

  IF p_id_conductor IS NULL OR p_desde IS NULL OR p_hasta IS NULL OR p_desde > p_hasta THEN
    RETURN 0;
  END IF;

  SELECT COUNT(*)
    INTO v_total
    FROM viajes v
   WHERE v.id_conductor = p_id_conductor
     AND v.estado = 'COMPLETADO'
     AND v.fecha_hora_fin IS NOT NULL
     AND DATE(v.fecha_hora_fin) BETWEEN p_desde AND p_hasta;

  RETURN v_total;
END$$
DELIMITER ;

-- Ingresos cobrados de un conductor en un intervalo inclusivo.
DROP FUNCTION IF EXISTS fn_ingresos_conductor_periodo;
DELIMITER $$
CREATE FUNCTION fn_ingresos_conductor_periodo(
    p_id_conductor INT UNSIGNED,
    p_desde DATE,
    p_hasta DATE
)
RETURNS DECIMAL(10,2)
    READS SQL DATA
    SQL SECURITY DEFINER
BEGIN
  DECLARE v_total DECIMAL(10,2) DEFAULT 0.00;

  IF p_id_conductor IS NULL OR p_desde IS NULL OR p_hasta IS NULL OR p_desde > p_hasta THEN
    RETURN 0.00;
  END IF;

  SELECT COALESCE(SUM(p.importe), 0.00)
    INTO v_total
    FROM pagos p
    JOIN viajes v ON v.id_viaje = p.id_viaje
   WHERE v.id_conductor = p_id_conductor
     AND DATE(p.fecha_pago) BETWEEN p_desde AND p_hasta;

  RETURN v_total;
END$$
DELIMITER ;
