# Registro de cambios de la colección `rasty94.dex`

Solo lo que cambia en la colección. El registro del fork entero está en la raíz del
repositorio.

## [2.4.0] — 2026-12-12

La `2.3.0` no llegó a publicarse; esta versión la incluye.

### Añadido

- **Validación de secretos.** `dex`, `dex_dashboard`, `mariadb`, `valkey` y
  `orchestrator` fallan antes de tocar nada si un secreto está vacío o conserva el valor
  del inventario de ejemplo (`cambiame…`, o la clave de cookie de sesión de ejemplo).
- **El healthcheck del compose de `dex` usa `docker-entrypoint healthcheck`**, que
  funciona también en la imagen distroless.

### Cambiado

- **`mariadb_allow_no_password` y `valkey_allow_no_password` solo eximen de la contraseña
  vacía**, ya no de los valores de ejemplo. Quien desplegara con las contraseñas de
  ejemplo y esas opciones activadas verá fallar el rol hasta que las cambie.
- La imagen por defecto del inventario de ejemplo pasa a `fork-v2.4.0`.

## [2.3.0] — 2026-11-27

### Añadido

- **`orchestrator` avisa de las recuperaciones sin confirmar.** Tras un failover, una
  línea `ORCHESTRATOR RECOVERY NEEDS ACK` en el log del contenedor, con la orden para
  confirmarla; si no promovió a nadie, `ORCHESTRATOR RECOVERY FAILED`. Hasta que se
  confirma, orchestrator no recupera otra caída del mismo clúster.

### Cambiado

- **`haproxy` sondea el panel en `/readyz`, no en `/healthz`.** `/readyz` da 503 si el
  panel no llega a dex o a Valkey, así que el balanceador deja de mandar tráfico a un
  panel vivo pero inútil. `haproxy_dashboard_health_path` sigue permitiendo cambiarlo.

### Arreglado

- **`mariadb_bind_address` con espacios se rechaza con el mensaje correcto.** MariaDB
  11.4 aborta al arrancar con `"127.0.0.1, 10.0.0.1"`; antes el rol lo rechazaba
  diciendo que faltaba `127.0.0.1`, que sí estaba.

## [2.2.0] — 2026-10-11

Primera versión como colección. Los ocho roles (`internal_ca`, `valkey`, `dex`,
`dex_dashboard`, `haproxy`, `keepalived`, `mariadb`, `orchestrator`) y el playbook
`site.yml`, tal como se entregaron en las fases 1 a 4 del despliegue.

### Añadido

- **Política TLS del balanceador.** `haproxy_ssl_min_ver`, `haproxy_ssl_ciphers` y
  `haproxy_ssl_curves`, vacías por defecto, se traducen a `ssl-default-bind-*` en el
  `global` de HAProxy. Es donde termina el TLS en este despliegue: los
  `web.tlsCiphers`/`web.tlsCurvePreferences` que dex trae de upstream no tienen efecto
  aquí, porque dex sirve HTTP detrás del balanceador.

### Cambiado

- **`internal_ca_dir` se ancla en el inventario** (`{{ inventory_dir }}/.internal-ca`)
  y ya no en el repositorio. La CA es del despliegue, no del código: instalada la
  colección, el ancla anterior la mandaba a `~/.ansible/collections`. **Migración:**
  quien desplegara desde el checkout con `.internal-ca/` en la raíz del repositorio
  tiene que moverlo junto a su inventario antes de volver a desplegar; si no, el rol
  emite una CA nueva y reemite todos los certificados.
