# Scripts de base de datos

La vía recomendada es `taxi-setup`, que aplica los scripts, crea las cuentas,
verifica privilegios y escribe la configuración local:

```bash
TAXI_DB_ADMIN_PASSWORD='<contraseña-admin>' \
  ./bin/taxi-setup --host 127.0.0.1 --port 3306 --reset \
  --config-out "$HOME/.config/taxi-central/config.env" \
  --config-readout "$HOME/.config/taxi-central/consulta.env"
```

Orden de aplicación:

1. `01_schema.sql` — base `taxi_central`, tablas, constraints e índices.
2. `02_functions.sql` — funciones deterministas y de informes.
3. `03_views.sql` — 13 vistas de consulta e informes.
4. `04_procedures.sql` — procedimientos de negocio.
5. `05_triggers.sql` — validaciones y automatización.
6. `06_seed.sql` — datos ficticios (opcional; `taxi-setup --seed=false` lo omite).
7. `07_app_users.sql.template` — crear usuarios/grants. **No ejecutar tal cual**:
   sustituya `__APP_PASSWORD__`, `__READ_PASSWORD__` y los hosts por valores seguros
   fuera del repositorio, o use `taxi-setup`.

## Ejecución manual con el cliente MariaDB

```bash
mariadb -u root -p < db/01_schema.sql
mariadb -u root -p < db/02_functions.sql
mariadb -u root -p < db/03_views.sql
mariadb -u root -p < db/04_procedures.sql
mariadb -u root -p < db/05_triggers.sql
mariadb -u root -p < db/06_seed.sql
# Aplicar la plantilla 07 con contraseñas locales y un host apropiado.
```

Los scripts usan `DELIMITER`, por lo que deben aplicarse con el cliente MariaDB
(no mediante una API que no entienda esa directiva). `taxi-setup` implementa su
propio divisor de scripts y no requiere el cliente CLI.

## Advertencias

- `01_schema.sql` elimina y recrea las tablas del esquema si se ejecuta sobre una
  base existente; para producción use respaldos y migraciones.
- No incluya contraseñas reales en este directorio ni en Git.
- La cuenta de aplicación no debe tener privilegios sobre tablas base; use la
  plantilla de grants o `taxi-setup`.
