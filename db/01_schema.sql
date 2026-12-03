-- =====================================================================
-- Sitio de Taxis Central — Esquema de base de datos
-- Motor: MariaDB 10.5+ / MySQL 8+ (InnoDB, utf8mb4)
-- Ejecutar SIEMPRE como cuenta administradora de preparación.
-- La aplicación NUNCA utiliza esta cuenta.
-- =====================================================================

CREATE DATABASE IF NOT EXISTS taxi_central
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE taxi_central;

SET NAMES utf8mb4;
SET SESSION sql_mode = 'STRICT_TRANS_TABLES,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION';

SET FOREIGN_KEY_CHECKS = 0;

DROP TABLE IF EXISTS pagos;
DROP TABLE IF EXISTS viajes;
DROP TABLE IF EXISTS vehiculos;
DROP TABLE IF EXISTS conductores;
DROP TABLE IF EXISTS clientes;
DROP TABLE IF EXISTS tarifas;

SET FOREIGN_KEY_CHECKS = 1;

-- ---------------------------------------------------------------------
-- Clientes registrados.
-- El retiro es lógico (activo = 0) para conservar el historial.
-- El teléfono se guarda normalizado a dígitos (estándar del sistema).
-- ---------------------------------------------------------------------
CREATE TABLE clientes (
  id_cliente      INT UNSIGNED NOT NULL AUTO_INCREMENT,
  nombre          VARCHAR(120) NOT NULL,
  telefono        VARCHAR(20)  NOT NULL COMMENT 'Solo dígitos, 7 a 15 caracteres',
  direccion       VARCHAR(200) NULL,
  activo          TINYINT(1)   NOT NULL DEFAULT 1,
  motivo_baja     VARCHAR(200) NULL,
  fecha_baja      DATETIME     NULL,
  creado_en       TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  actualizado_en  TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id_cliente),
  UNIQUE KEY uq_clientes_telefono (telefono),
  KEY idx_clientes_nombre (nombre),
  CONSTRAINT chk_clientes_nombre CHECK (CHAR_LENGTH(TRIM(nombre)) >= 2),
  CONSTRAINT chk_clientes_telefono CHECK (telefono REGEXP '^[0-9]{7,15}$'),
  CONSTRAINT chk_clientes_direccion CHECK (direccion IS NULL OR CHAR_LENGTH(direccion) <= 200),
  CONSTRAINT chk_clientes_activo CHECK (activo IN (0,1)),
  CONSTRAINT chk_clientes_baja CHECK (
    (activo = 1 AND motivo_baja IS NULL AND fecha_baja IS NULL)
    OR (activo = 0 AND motivo_baja IS NOT NULL)
  )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
  COMMENT='Clientes registrados; retiro lógico conserva historial';

-- ---------------------------------------------------------------------
-- Conductores.
-- num_licencia es dato sensible de operación académica y es único.
-- disponible es la disponibilidad operativa administrable.
-- ---------------------------------------------------------------------
CREATE TABLE conductores (
  id_conductor    INT UNSIGNED NOT NULL AUTO_INCREMENT,
  nombre          VARCHAR(120) NOT NULL,
  telefono        VARCHAR(20)  NOT NULL COMMENT 'Solo dígitos, 7 a 15 caracteres',
  num_licencia    VARCHAR(30)  NOT NULL COMMENT 'Dato sensible; unicidad global',
  disponible      TINYINT(1)   NOT NULL DEFAULT 1,
  activo          TINYINT(1)   NOT NULL DEFAULT 1,
  motivo_baja     VARCHAR(200) NULL,
  fecha_baja      DATETIME     NULL,
  creado_en       TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  actualizado_en  TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id_conductor),
  UNIQUE KEY uq_conductores_licencia (num_licencia),
  KEY idx_conductores_nombre (nombre),
  KEY idx_conductores_disponibles (activo, disponible),
  CONSTRAINT chk_conductores_nombre CHECK (CHAR_LENGTH(TRIM(nombre)) >= 2),
  CONSTRAINT chk_conductores_telefono CHECK (telefono REGEXP '^[0-9]{7,15}$'),
  CONSTRAINT chk_conductores_licencia CHECK (num_licencia REGEXP '^[A-Z0-9-]{5,30}$'),
  CONSTRAINT chk_conductores_disponible CHECK (disponible IN (0,1)),
  CONSTRAINT chk_conductores_activo CHECK (activo IN (0,1)),
  CONSTRAINT chk_conductores_baja CHECK (
    (activo = 1 AND motivo_baja IS NULL AND fecha_baja IS NULL)
    OR (activo = 0 AND motivo_baja IS NOT NULL)
  ),
  CONSTRAINT chk_conductores_inactivo_no_disponible CHECK (activo = 1 OR disponible = 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
  COMMENT='Conductores del sitio; retiro lógico conserva historial';

-- ---------------------------------------------------------------------
-- Vehículos.
-- placa se normaliza a mayúsculas sin separadores (referencia CDMX).
-- Solo puede existir una placa activa a la vez; al retirar se libera.
-- ---------------------------------------------------------------------
CREATE TABLE vehiculos (
  id_vehiculo     INT UNSIGNED NOT NULL AUTO_INCREMENT,
  placa           VARCHAR(10)  NOT NULL COMMENT 'Mayúsculas A-Z0-9, 5 a 8 caracteres',
  placa_activa    VARCHAR(10)  GENERATED ALWAYS AS (
                    CASE WHEN activo = 1 THEN placa ELSE NULL END
                  ) STORED COMMENT 'Auxiliar para unicidad solo de placas activas',
  marca           VARCHAR(60)  NOT NULL,
  modelo          VARCHAR(60)  NOT NULL,
  capacidad       TINYINT UNSIGNED NOT NULL,
  disponible      TINYINT(1)   NOT NULL DEFAULT 1,
  activo          TINYINT(1)   NOT NULL DEFAULT 1,
  motivo_baja     VARCHAR(200) NULL,
  fecha_baja      DATETIME     NULL,
  creado_en       TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  actualizado_en  TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id_vehiculo),
  UNIQUE KEY uq_vehiculos_placa_activa (placa_activa),
  KEY idx_vehiculos_placa (placa),
  KEY idx_vehiculos_disponibles (activo, disponible),
  CONSTRAINT chk_vehiculos_placa CHECK (placa REGEXP '^[A-Z0-9]{5,8}$'),
  CONSTRAINT chk_vehiculos_marca CHECK (CHAR_LENGTH(TRIM(marca)) >= 2),
  CONSTRAINT chk_vehiculos_modelo CHECK (CHAR_LENGTH(TRIM(modelo)) >= 1),
  CONSTRAINT chk_vehiculos_capacidad CHECK (capacidad BETWEEN 1 AND 8),
  CONSTRAINT chk_vehiculos_disponible CHECK (disponible IN (0,1)),
  CONSTRAINT chk_vehiculos_activo CHECK (activo IN (0,1)),
  CONSTRAINT chk_vehiculos_baja CHECK (
    (activo = 1 AND motivo_baja IS NULL AND fecha_baja IS NULL)
    OR (activo = 0 AND motivo_baja IS NOT NULL)
  ),
  CONSTRAINT chk_vehiculos_inactivo_no_disponible CHECK (activo = 1 OR disponible = 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
  COMMENT='Vehículos; solo se restringe la duplicidad de placas activas';

-- ---------------------------------------------------------------------
-- Tarifas de referencia.
-- El importe de cada viaje se copia en viajes.tarifa_acordada, de modo
-- que cambiar o retirar una tarifa de referencia no altera el historial.
-- ---------------------------------------------------------------------
CREATE TABLE tarifas (
  id_tarifa       INT UNSIGNED NOT NULL AUTO_INCREMENT,
  nombre          VARCHAR(80)  NOT NULL,
  monto           DECIMAL(10,2) NOT NULL,
  activa          TINYINT(1)   NOT NULL DEFAULT 1,
  creado_en       TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  actualizado_en  TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id_tarifa),
  UNIQUE KEY uq_tarifas_nombre (nombre),
  CONSTRAINT chk_tarifas_monto CHECK (monto >= 0),
  CONSTRAINT chk_tarifas_activa CHECK (activa IN (0,1))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
  COMMENT='Tarifas de referencia; el viaje conserva una copia del importe';

-- ---------------------------------------------------------------------
-- Viajes / solicitudes.
-- Regla de traslape: ventana de 60 minutos (duracion_estimada_min) a
-- partir de fecha_hora_solicitada. Solo cuentan ASIGNADO y EN_CURSO.
-- Estado coherente se refuerza con CHECK + trigger + procedimientos.
-- ---------------------------------------------------------------------
CREATE TABLE viajes (
  id_viaje                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  id_cliente              INT UNSIGNED NULL COMMENT 'NULL = cliente ocasional',
  telefono_contacto       VARCHAR(20)  NOT NULL,
  origen                  VARCHAR(200) NOT NULL,
  destino                 VARCHAR(200) NOT NULL,
  modalidad               ENUM('INMEDIATO','PROGRAMADO') NOT NULL,
  fecha_hora_solicitud    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  fecha_hora_solicitada   DATETIME     NOT NULL,
  num_pasajeros           TINYINT UNSIGNED NOT NULL DEFAULT 1,
  id_conductor            INT UNSIGNED NULL,
  id_vehiculo             INT UNSIGNED NULL,
  id_tarifa               INT UNSIGNED NULL COMMENT 'Referencia; el importe se copia abajo',
  tarifa_acordada         DECIMAL(10,2) NOT NULL COMMENT 'Instantánea del importe acordado',
  duracion_estimada_min   SMALLINT UNSIGNED NOT NULL DEFAULT 60,
  estado                  ENUM('SOLICITADO','ASIGNADO','EN_CURSO','COMPLETADO','CANCELADO')
                            NOT NULL DEFAULT 'SOLICITADO',
  pagado                  TINYINT(1)   NOT NULL DEFAULT 0,
  fecha_hora_inicio       DATETIME     NULL,
  fecha_hora_fin          DATETIME     NULL,
  creado_en               TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  actualizado_en          TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id_viaje),
  KEY idx_viajes_estado_fecha (estado, fecha_hora_solicitada),
  KEY idx_viajes_fecha (fecha_hora_solicitada),
  KEY idx_viajes_cliente (id_cliente),
  KEY idx_viajes_conductor (id_conductor),
  KEY idx_viajes_vehiculo (id_vehiculo),
  KEY idx_viajes_telefono (telefono_contacto),
  CONSTRAINT fk_viajes_cliente FOREIGN KEY (id_cliente)
    REFERENCES clientes (id_cliente) ON UPDATE CASCADE ON DELETE RESTRICT,
  CONSTRAINT fk_viajes_conductor FOREIGN KEY (id_conductor)
    REFERENCES conductores (id_conductor) ON UPDATE CASCADE ON DELETE RESTRICT,
  CONSTRAINT fk_viajes_vehiculo FOREIGN KEY (id_vehiculo)
    REFERENCES vehiculos (id_vehiculo) ON UPDATE CASCADE ON DELETE RESTRICT,
  CONSTRAINT fk_viajes_tarifa FOREIGN KEY (id_tarifa)
    REFERENCES tarifas (id_tarifa) ON UPDATE CASCADE ON DELETE SET NULL,
  CONSTRAINT chk_viajes_contacto CHECK (telefono_contacto REGEXP '^[0-9]{7,15}$'),
  CONSTRAINT chk_viajes_origen CHECK (CHAR_LENGTH(TRIM(origen)) >= 3),
  CONSTRAINT chk_viajes_destino CHECK (CHAR_LENGTH(TRIM(destino)) >= 3),
  CONSTRAINT chk_viajes_pasajeros CHECK (num_pasajeros BETWEEN 1 AND 8),
  CONSTRAINT chk_viajes_tarifa CHECK (tarifa_acordada >= 0),
  CONSTRAINT chk_viajes_duracion CHECK (duracion_estimada_min BETWEEN 15 AND 240),
  CONSTRAINT chk_viajes_pagado CHECK (pagado IN (0,1)),
  CONSTRAINT chk_viajes_pagado_solo_completado CHECK (pagado = 0 OR estado = 'COMPLETADO'),
  CONSTRAINT chk_viajes_fechas CHECK (
    fecha_hora_fin IS NULL OR fecha_hora_inicio IS NULL
    OR fecha_hora_fin >= fecha_hora_inicio
  )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
  COMMENT='Solicitudes y viajes; historial inmutable una vez completado';

-- ---------------------------------------------------------------------
-- Pagos.
-- Exactamente un pago por viaje completado (UNIQUE id_viaje).
-- No se almacena ningún dato de tarjeta; solo método e importe.
-- ---------------------------------------------------------------------
CREATE TABLE pagos (
  id_pago       BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  id_viaje      BIGINT UNSIGNED NOT NULL,
  importe       DECIMAL(10,2) NOT NULL,
  metodo        ENUM('EFECTIVO','TARJETA','TRANSFERENCIA') NOT NULL,
  fecha_pago    DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
  registrado_en TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id_pago),
  UNIQUE KEY uq_pagos_viaje (id_viaje),
  KEY idx_pagos_fecha (fecha_pago),
  CONSTRAINT fk_pagos_viaje FOREIGN KEY (id_viaje)
    REFERENCES viajes (id_viaje) ON UPDATE CASCADE ON DELETE RESTRICT,
  CONSTRAINT chk_pagos_importe CHECK (importe >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
  COMMENT='Un único pago por viaje completado; sin datos de tarjeta';
