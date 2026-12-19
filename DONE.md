# DONE — Dex Fork (rasty94/dex)

> Tareas completadas. Se separan de [TODO.md](TODO.md) para que allí solo quede
> trabajo vivo. La numeración de secciones es la histórica del TODO original, así
> que las referencias antiguas siguen resolviendo.
>
> Última actualización: 2026-12-19

---

## ✅ Completado — Alta Prioridad

### 1. ✅ Keystone Connector — TOTP/MFA y mejoras

- [x] Soporte completo de **TOTP (Multi-Factor Authentication)**: `ErrTOTPRequired`, `TOTPContextKey`, `ReceiptContextKey`
- [x] Flujo MFA en dos pasos: detección de `openstack-auth-receipt`, re-renderizado del formulario con campo TOTP
- [x] **Multi-dominio dinámico**: el dominio puede venir del formulario o estar fijo en config
- [x] **`TokenIdentity()`**: validación de tokens Keystone existentes vía `GET /v3/auth/tokens`
- [x] **`UserIDKey`**: permite usar `email` o `username` como identificador (UUID SHA1)
- [x] Manejo mejorado de errores en `getAdminToken()` y `getTokenResponse()`
- [x] Corrección de bug: `defer resp.Body.Close()` reordenado correctamente
- [x] Tests añadidos: `key_test.go` y `validate_test.go`

### 2. ✅ i18n — Sistema de internacionalización

- [x] `server/i18n.go`: mapa de traducciones EN/ES con fallback automático
- [x] `server/templates.go`: todos los renders inyectan `Tr` via `Accept-Language`
- [x] `web/templates/`: plantillas HTML actualizadas para usar `{{ .Tr.xxx }}`
- [x] `web/templates/password.html`: campos TOTP, dominio, receipt, backlick integrados

### 3. ✅ Refactor interfaz `CallbackConnector`

- [x] Eliminado parámetro `connData []byte` de `LoginURL` y `HandleCallback`
- [x] Eliminado `UserNotInRequiredGroupsError` de `connector/connector.go`
- [x] Todos los connectors adaptados a la nueva interfaz:
    - bitbucketcloud, gitea, github, gitlab, google, linkedin, microsoft, mock, oidc, openshift

### 4. ✅ UI / Themes

- [x] CSS actualizado para temas `dark` y `light`
- [x] Nuevo `robots.txt`
- [x] SVG icons actualizados en `web/static/img/`
- [x] Archivos `*OLD.png` eliminados de los themes

### 5. ✅ Docker y distribución

- [x] Imagen publicada en `ghcr.io/rasty94/dex:latest`
- [x] `.dockerignore` ampliado para excluir artefactos innecesarios
- [x] `Ejemplos/docker-compose.yml` apunta a la imagen GHCR

### 6. ✅ Documentación y repositorio

- [x] `documentacion/keystone_connector.md`: análisis de permisos OpenStack
- [x] `documentacion/Permisos base keystone.md`: referencia completa de políticas
- [x] `documentacion/policy_modificado.yml`: política Keystone ajustada para Dex
- [x] `.gitignore` actualizado con `dex_mod`
- [x] `Dependabot` ya configurado para Go, Docker y GitHub Actions

---

---

## 🟠 Completado — Prioridad Media

### 7. ✅ CI/CD — Publicación automática a GHCR

- [x] Workflow `.github/workflows/ghcr-publish.yaml` creado
- [x] Login a GHCR con `GITHUB_TOKEN` nativo (sin secretos extra)
- [x] Tags automáticos: `latest`, `sha-<short>`, `vX.Y.Z`, `vX.Y`, `vX`
- [x] Build multi-arquitectura: `linux/amd64` + `linux/arm64`
- [x] Caché de build con GitHub Actions Cache

### 8. ✅ UI — Pulir plantillas HTML

- [x] Todos los strings hardcoded en `password.html` sustituidos por claves i18n
      (`totp_label`, `totp_verify_button`, `totp_invalid`, `invalid_credentials`, `signing_in`, `domain_label`)
- [x] Iconos SVG añadidos en `login.html` para todos los connectors:
      github, gitlab, google, microsoft, linkedin, bitbucket, gitea, ldap, keystone, saml, oidc, atlassiancrowd
- [x] Verificar diseño responsive en móvil para ambos temas
    - `main.css` reescrito mobile-first: `clamp()`, media queries, `100dvh`, tamaños táctiles correctos
    - `dark/styles.css` y `light/styles.css`: tokens via CSS variables, iconos SVG de connectors
    - `header.html`: `viewport-fit=cover`, `theme-color` dual (claro/oscuro), `lang`, SEO meta

### 9. ✅ i18n — Ampliar idiomas

- [x] Añadidos 3 idiomas: `fr` (francés), `de` (alemán), `pt` (portugués)
- [x] Nuevas claves TOTP (`totp_label`, `totp_verify_button`, `totp_invalid`, `signing_in`) en los 5 idiomas
- [x] `domain_label` añadida en todos los idiomas
- [x] Mejorado parsing de `Accept-Language` (soporta cabeceras completas: `es-ES,es;q=0.9,en;q=0.8`)
- [x] Evaluar externalizar traducciones a YAML/JSON en lugar de Go hardcodeado
    - Implementado: `server/i18n/*.yaml` embebidos con `//go:embed`
    - Añadir idioma = soltar un `.yaml` y recompilar, sin tocar Go

---

### 10. ✅ Seguridad

- [x] Eliminar credenciales hardcodeadas en `Ejemplos/config.yaml`
- [x] Añadir headers de seguridad por defecto en `config.docker.yaml`:
    ```yaml
    headers:
        X-Frame-Options: "DENY"
        X-Content-Type-Options: "nosniff"
        Content-Security-Policy: "default-src 'self'"
        Strict-Transport-Security: "max-age=31536000; includeSubDomains"
    ```
- [x] Verificar que los tokens no se loguean completos (Keystone logs omiten secretos)

### 11. ✅ Testing

- [x] Tests unitarios para flujo TOTP completo (mock del endpoint Keystone) en `keystone_test.go`
- [x] Tests de `TokenIdentity()` con mocks en `keystone_test.go`
- [x] Arreglado mismatch de asignación en `introspectionhandler_test.go`
- [x] Sincronizado `go.mod` y `go.sum` tras implementar YAML i18n
- [x] Añadida validación de URL en `redirectedAuthErr.Handler()`

### 12. ✅ Documentación

- [x] Ampliar `keystone_connector.md` con flujo TOTP/MFA, `TokenIdentity`, `UserIDKey`, `showDomain` y guia de permisos OpenStack
- [x] Guía de despliegue en `documentacion/despliegue-docker-tls.md`: TLS (autofirmado, CA, Let's Encrypt), docker-compose con healthcheck, config.yaml anotada, troubleshooting
- [x] `CHANGELOG.md` creado con historial completo desde el upstream
- [x] `README.md` actualizado:
    - Badges del fork (CI + imagen Docker GHCR)
    - Sección "Fork Enhancements": TOTP/MFA, TokenIdentity, i18n, imagen Docker
    - Keystone elevado de `alpha` a `beta` con notas de funcionalidades

- [x] Eliminar `dex_mod/` (Completado)
- [x] Eliminar `Ejemplos-Oasix/` (Completado)

---

---

## 🚀 Mejoras entregadas

### 14. 📊 Métrica y Telemetría

- [x] Métricas Prometheus del conector Keystone en `/metrics` (`connector/keystone/metrics.go`),
      registradas desde `cmd/dex` porque `ConnectorConfig.Open` no ve el registry.
    - Contadores: `keystone_login_attempts_total` (por paso y resultado), `keystone_refresh_total`,
      `keystone_token_validations_total` y `keystone_token_cache_lookups_total`.
    - Histograma: `keystone_token_validation_duration_seconds`, latencia de validación contra la API de Keystone.
    - También `dex_login_rate_limited_total`, para distinguir un límite que frena un ataque
      de uno que está dejando fuera a usuarios reales.

### 15. ✅ Mejoras en Keystone Connector

- [x] **Application Credentials**: Permitir autenticación mediante `application_credential_id` y `application_credential_secret` como método alternativo a contraseñas o TOTP.
- [x] Soporte de caché local para tokens de Keystone (reducir llamadas a `GET /v3/auth/tokens` mediante Redis o memoria en caché LRU con TTL adaptativo).
- [x] Mapeo dinámico de Grupos: Permitir mapear roles específicos de un proyecto (tenant) de OpenStack a grupos de Dex en lugar de devolver solo los grupos nativos del usuario.

### 16. ✅ Seguridad y DevSecOps

- [x] Escaneo de dependencias en cada release con Trivy o SonarQube.
- [x] Análisis estático de código de seguridad (SAST) usando Gosec en las Actions.
- [x] Auditoría de logs estructurados: Guardar eventos de auditoría (ej. IP del intento de login fallido).

### 17. ✅ UI / UX

- [x] **Tematización Dinámica por Cliente**: `frontend.clientThemes[<client_id>]` permite logo y `primaryColor` por cliente; si no hay `logoURL` en el tema se usa el `logoURL` del propio cliente en storage. El color se valida como hex al arrancar (se inyecta en un `<style>`) y sobrescribe `--primary-color`.
    - `server.Brand` lleva ahora `ReqPath`, `Tr`, `LogoURL` y `PrimaryColor` a todas las plantillas
- [x] Checkbox "Recordar este dispositivo" (MFA Trust) — `mfaTrust.enabled`
    - ⚠️ **No son 30 días reales**: Keystone impone el segundo factor y no tiene concepto de dispositivo de confianza, así que Dex no puede pedir solo la contraseña. En su lugar guarda el token emitido tras el TOTP en una cookie `HttpOnly`/`SameSite=Lax` y lo revalida con `TokenIdentity()` en el siguiente login.
    - La confianza dura lo que dure el token en Keystone (`[token] expiration`, por defecto 1h), no lo que diga `mfaTrust.duration`, y se corta al revocar el token
- [x] Botón de "Mostrar Contraseña" (ojo) en el input de password.

### 18. 🚀 Rendimiento y Alta Disponibilidad (HA)

- [x] Rate Limiting en Backend: `loginRateLimit` (`enabled`, `attempts`, `window`) limita los intentos **fallidos** por pareja IP + usuario antes de llamar a Keystone, tanto en el formulario de login como en el grant `password`. Un login correcto pone el contador a cero.
    - Los buckets en memoria del proceso, con `N` réplicas el límite efectivo `attempts × N`, siguen siendo el comportamiento por defecto. Con Valkey configurado (más abajo) el límite es correcto entre réplicas.

### 19. 🧊 Estado compartido entre réplicas (Valkey)

> Lo que en la sección 2 del TODO se llamaba «caché distribuida»: un almacén Valkey
> opcional (`pkg/valkey`), apagado salvo que `valkey.address` se configure. Cierra
> también «sesiones compartidas entre réplicas» del panel, sección 6 del TODO.

- [x] **Cliente compartido en `pkg/valkey`.** Abre y verifica la conexión al arrancar
      —`Ping` antes de servir, no en el primer login— y expone dos formas de nombrar
      claves: `Key` para lo que no lleva secreto y `HashKey` para lo que sí (un token,
      un id de sesión): el hash sha256 va en la clave, nunca el valor original.
      `Address` vacío es `(nil, nil)`: todo se queda en memoria, que sigue siendo el
      valor por defecto. `TLS.caCert` e `insecureSkipVerify` opcionales. El cliente
      `valkey-go` corre con `DisableCache: true` a propósito: cada llamador aquí lee y
      escribe sus propias claves, así que la caché de cliente no ahorra nada y además
      miniredis —lo que usan los tests— no implementa la invalidación que necesitaría.
      Queda anotado en el TODO como mejora futura, no como pendiente bloqueante.
- [x] **El limitador de login cuenta en Valkey cuando hay almacén compartido.** El
      contador local es un cubo de fichas (`x/time/rate`), que no se puede repartir
      entre procesos sin cambiar de algoritmo; el compartido es una **ventana fija**
      (`INCR` + `PEXPIRE` en un script Lua, atómico para que un proceso no muera entre
      los dos comandos y deje una clave sin caducar) — admite hasta `2 × attempts` a
      caballo entre dos ventanas, el trade-off aceptado a cambio de que el límite sea
      correcto entre réplicas y no `attempts × réplicas`. Si Valkey deja de responder el
      limitador cae de vuelta a los cubos locales en vez de dejar pasar todo, contado en
      la métrica nueva `dex_login_rate_limit_backend_errors_total` — sin ella una caída
      del almacén compartido se ve exactamente igual que uno que funciona.
- [x] **Caché de tokens del conector Keystone, compartida con `cacheShared: true`.**
      Guarda correo y grupos —datos personales— indexados por un hash del token, nunca
      el token en claro. `cacheShared` decide *dónde* vive la caché, no si existe: eso
      lo sigue decidiendo `cacheTTL` como siempre, y pedir `cacheShared` sin
      `valkey.address` configurado es ahora un error de arranque en vez de una caché
      local silenciosa donde se esperaba una compartida.
      **De paso, un bug de antes de esta tarea**: la caché local comprobaba la
      caducidad al leer pero nunca borraba la entrada caducada, así que crecía sin
      límite mientras el proceso viviera — corregido con el mismo cambio, y afecta
      también a despliegues de una sola réplica.
      **Y una segunda corrección de comportamiento**: un `cacheTTL` que no parseaba, o
      que no era positivo, apagaba la caché en silencio. Ahora es un error de arranque
      que dice qué valor no entendió dex.
- [x] **Sesiones de administrador del panel, compartidas con `valkey.address`.** Sin
      él siguen en memoria del proceso, como siempre — un reinicio pide login otra vez
      y el panel no sobrevive replicado sin más. Con Valkey, la caducidad por
      inactividad la lleva el TTL de la propia clave, refrescado en cada lectura y
      capado por la vida máxima de la sesión, así que no hace falta escribir un
      `LastSeen` en cada petición. El prefijo de clave por defecto es
      `dex-dashboard:`, distinto del de dex (`dex:`), para que un Valkey compartido
      entre los dos procesos no mezcle sus claves.
      **La frase que importa, documentada junto a `valkey.address` en las dos guías**:
      lo que se guarda en esa clave decide quién entra en el panel, así que quien pueda
      escribir en ese Valkey se hace administrador. Esa conexión necesita autenticación
      y TLS igual que cualquier otro credencial de administración. (El `CanWrite`
      guardado dejó de decidir nada al cerrar los bordes, más abajo; el correo y los
      grupos sí siguen decidiendo.)
- [x] **Verificado en vivo contra dos réplicas reales.** Ejemplo ampliado
      (`Ejemplos/dashboard/docker-compose.yml`) con un Valkey y una segunda réplica de
      dex (`dex-replica`, puerto 5566) que comparte Valkey pero tiene su propia base de
      datos. Con `loginRateLimit` a `attempts: 3` se agotó el límite contra la primera
      réplica y la segunda rechazó su primer intento **sin haber recibido ninguno
      propio** — la prueba de que el presupuesto es de verdad compartido y no
      `attempts × réplicas`. Transcripción completa en
      `.superpowers/sdd/2026-09-03-estado-compartido-valkey-plan/task-7-report.md`.

#### 19.1 Los bordes operativos de Valkey, cerrados

> Entregar el estado compartido dejó tres bordes abiertos que solo se ven cuando el
> almacén está encendido de verdad. Los tres son la misma clase de fallo: algo que
> antes era imposible pasó a ser posible, y nada lo decía.

- [x] **El permiso de administrador se recalcula en cada petición.** Con las sesiones en
      memoria había una revocación tosca pero real: reiniciar el panel las tiraba todas.
      En Valkey sobreviven, así que quitar a alguien de `admin.writeGroups` le dejaba la
      escritura hasta ocho horas más. Ahora `requireAdmin` recalcula el permiso con la
      configuración cargada y el correo y los grupos guardados: sin escritura en el
      siguiente clic, y si pierde también la lectura se le borra la sesión y se le retira
      la cookie. El almacén en memoria devuelve una copia, así que dos peticiones no se
      pisan la misma estructura.
      **El límite, documentado**: los grupos son los del ID token de cuando esa persona
      entró. Una baja hecha en el proveedor de identidad no se ve hasta que vuelva a
      autenticarse; la que corta de inmediato es sacarla de `admin.groups`.
      **Verificado en vivo**: sesión abierta con el conector mock, se le quita `authors`
      de `writeGroups`, se recrea el panel —la sesión sobrevive, que es el escenario— y
      el `POST` se lleva un 403 con la página ya marcada *read only*. Quitándole también
      la lectura, la clave desaparece de Valkey y el intento de volver a entrar lo
      rechaza el panel: **dos puertas distintas y las dos dejaron su línea en el log**.
- [x] **Un Valkey caído ya no se disfraza de fallo de caché.** La caché de tokens de
      Keystone devolvía cualquier error como «no estaba», así que una caída se veía igual
      que una racha de tokens nuevos mientras cada login pagaba el viaje entero. `get`
      devuelve ahora el error aparte y `keystone_token_cache_lookups_total` tiene una
      etiqueta `error`. Sigue fallando abierto: ningún login se rompe por esto.
      **Lo que destapó escribirlo**: nadie había mirado nunca `IsValkeyNil`. Cada fallo
      de caché normal venía como error de `AsBytes()` y el código lo doblaba en el mismo
      `false` que un servidor muerto. Funcionaba de casualidad, y solo se vio al dar al
      error un significado propio.
- [x] **`context.Canceled` deja de contar como fallo del almacén.** Un cliente que corta
      su petición sumaba en `dex_login_rate_limit_backend_errors_total` igual que un
      Valkey inalcanzable, lo que convertía la alarma en un contador de pestañas
      cerradas. Un plazo agotado sí sigue contando: ahí el almacén fue demasiado lento.
- [x] **Aviso al arrancar si el servidor puede desalojar las claves de dex.** Todo lo que
      dex guarda ahí lleva caducidad, y esa es la trampa: bajo un `maxmemory`, `allkeys-*`
      tira cualquier clave y `volatile-*` tira justo las que tienen TTL —todas las
      nuestras—. Con ellas se van los contadores del limitador, o sea que **el presupuesto
      de intentos se reinicia solo bajo presión de memoria**, que es exactamente lo que el
      límite existe para impedir. Es fácil de incumplir sin querer: mucha gente ya tiene
      un Valkey levantado como caché, con su política de desalojo, y apuntar dex ahí
      parece gratis. Solo un aviso, porque el servidor puede no ser suyo, y ninguno si no
      responde a `CONFIG` —los servicios gestionados suelen desactivarlo y un aviso sobre
      el que nadie puede actuar es ruido—. Con su propio plazo de 2 segundos: es una
      lectura, y el cliente reintenta contra un servidor muerto sin rendirse.
      **Probado en el ejemplo** con `volatile-lru` y 64 MB: avisan los dos procesos; con
      `noeviction`, ninguno.
- [x] **Una página propia para Valkey** ([documentacion/valkey.md](documentacion/valkey.md)):
      lo que el servidor tiene que cumplir estaba repartido entre la guía de Keystone, la
      del panel y la spec. Recoge la política de memoria, qué se pierde en un reinicio, la
      elección de cada componente cuando el almacén se cae y las dos métricas que lo
      dicen.
      **Lo que destapó leer el log en vivo**: el aviso, tal y como lo escribí, le contaba
      al panel que sus contadores del limitador estaban en peligro. El panel no guardaba
      ninguno —su `attemptLimiter` era local; hoy solo lo es cuando el panel no tiene
      `valkey` configurado, ver la entrada del despliegue con Ansible más abajo—. Un
      mensaje compartido por dos procesos no puede nombrar lo que solo tiene uno.

### 21. 🛠️ API de Gestión gRPC (con Autenticación)

- [x] Extender la API gRPC existente para permitir cambios de configuración en tiempo real sin reiniciar.
- [x] Añadir capa de autenticación y autorización al servidor gRPC (interceptor/middlewares).
- [x] Definir los protobufs necesarios para administrar clientes y configuraciones.

### 22. ✅ CI — Ejecución de tests

- [x] `ci.yaml` ejecutaba lint + SonarCloud + build de Docker pero **ningún test**, así que los fallos pasaban desapercibidos. Añadido job `test` (`go test -race ./...`) del que ahora depende el job `docker`.
- [x] `TestHandlePassword`: el `// NOSONAR` de `dc6ebdcf` quedó dentro de un literal JSON, invalidando la config del conector mock. El conector no abría y el grant `password` respondía 400 en vez de 401 ante credenciales inválidas.
- [x] `TestVerifyUnsignedMessageAndSignedAssertionWithRootXmlNs`: `testdata/oam-ca.pem` caducó en junio de 2026 y no tenemos la clave privada para refirmar los fixtures. El reloj de validación se fija a 2020 para seguir verificando la firma.
    - ⏰ `testdata/idp-cert.pem` caduca en enero de 2027, pero ya queda cubierto por el mismo reloj fijo.

### 23. 🚀 Despliegue con Ansible — Valkey en alta disponibilidad y el compose de producción

> Fases 1 y 2 de la
> [hoja de ruta del despliegue](documentacion/specs/2026-09-03-despliegue-hoja-de-ruta.md).
> Cierra las tres entradas del TODO «Valkey es hoy un punto único de fallo», «Rol de
> Ansible para desplegar el fork» y «Un `docker compose` de producción, separado de los
> ejemplos». Documentación completa en
> [despliegue-ansible.md](documentacion/despliegue-ansible.md); spec en
> [2026-09-03-despliegue-ansible-valkey-ha.md](documentacion/specs/2026-09-03-despliegue-ansible-valkey-ha.md).

- [x] **`pkg/valkey` ya no admite una sola dirección.** `Config.Mode` explícito
      (`standalone`/`sentinel`/`cluster` — deducirlo del número de direcciones falla en
      silencio: con varias direcciones que no forman un cluster, `valkey-go` cae a
      hablar con una sola sin decirlo) y `Config.Addresses` como lista, con
      `Config.MasterSet` para sentinel. `valkey-go` sigue el failover de sentinel y las
      redirecciones del cluster sin que dex tenga que hacer nada; verificado en vivo
      contra las dos topologías, incluido matar el master de sentinel y comprobar que
      el limitador de login sigue contando el mismo presupuesto tras la promoción.
      **Lo que destapó probarlo**: el campo lápida `Config.Address string` —cuyo único
      papel es que `Validate` falle con un mensaje claro ante la forma vieja del
      config, no un alias silencioso— se pagó solo a los pocos minutos de escribirlo:
      al reconstruir `Ejemplos/dashboard`, `config.dashboard.docker.yaml` —que ningún
      brief de esta tanda de tareas nombraba— seguía renderizando `address:` singular,
      y el panel se cayó con el error nuevo en vez de arrancar callado y sin almacén
      compartido, que es exactamente el fallo silencioso que la lápida existe para
      convertir en ruidoso.
- [x] **Rol de Ansible que despliega dex, el panel y Valkey** (`ansible/`): cuatro
      roles (`internal_ca`, `valkey`, `dex`, `dex_dashboard`) y un playbook que los
      ordena, las tres topologías de Valkey, secretos en `ansible-vault` con el fichero
      de configuración como el secreto (modo `0600`), y TLS de punta a punta con una CA
      interna propia. Idempotente de verdad, no solo de palabra: converge dos veces sin
      cambios, y lo comprobado en vivo va más allá —disparar `CONFIG REWRITE` en un
      Valkey vivo y volver a converger deja el fichero reescrito con el mismo md5;
      formar un cluster real de dos nodos y repetir da `changed=0`.
      **Lo que destaparon las dos rondas de arreglos, las dos invisibles bajo
      `--check`** (el propio `docker_container_exec` se salta bajo `--check`, así que
      la verificación de estos dos solo se pudo hacer contra infraestructura real):
      - Un `split('\n')` dentro de un escalar de bloque YAML (`>-`) no partía nada
        —los bloques no interpretan escapes de barra invertida, solo los escalares
        entre comillas dobles lo hacen—, así que comparaba el resultado de un sentinel
        contra el texto literal de dos caracteres `\n` en vez de partirlo. Habría
        escrito una línea `sentinel monitor` rota **la primera vez que un sentinel
        contestara de verdad**, es decir en el segundo despliegue de una instalación
        real: justo el escenario que la tarea existe para proteger.
      - La contraseña del cluster viajaba en el argv de `docker_container_exec` y se
        leía con `docker top` desde el host durante la ventana del exec, pese al
        `no_log` de Ansible —que solo tapa la salida del propio Ansible—. Era la
        tercera puerta a la misma habitación, tras cerrar `docker inspect` (secretos
        fuera del compose) y el `-v`/`--diff` de Ansible (`no_log` en las tareas que
        tocan secretos): cerrada pasando la contraseña por `REDISCLI_AUTH` en el
        entorno del exec en vez de por `-a`.
- [x] **Un `docker compose` de producción, renderizado por máquina, separado de los
      ejemplos.** Secretos fuera del compose, TLS con la CA interna, actualización con
      `serial: 1` y la imagen fijada a una etiqueta `fork-vX.Y.Z`, nunca `latest`.
      **Lo que destapó probarlo**: MariaDB verificado contra este fork por primera vez
      —hasta ahora la inferencia era que el dialecto conservador de `storage/sql`
      funcionaría, nunca comprobado—. 11.4 pasa entero (20 subtests) sin la ruta de
      compatibilidad, lo esperado porque ya trae `transaction_isolation`; 10.11 pasa
      entero y la línea «reconnecting with MySQL pre-5.7.20 compatibility mode» sale
      **18 veces, una por conexión**, con `SERIALIZABLE` aceptado sin rechazo ni
      degradación silenciosa —la preocupación que dejó fuera a Galera en la fase 4—.
      Reproducido de primera mano en un contenedor `mariadb:10.11` aparte, mismo
      resultado.
- [x] **El panel replicado sí comparte sesiones y presupuesto de login a través del
      rol**, no solo en el código. `ansible/roles/dex_dashboard/templates/config.yaml.j2`
      renderiza ahora el mismo bloque `valkey:` que ya renderizaba la plantilla de `dex`
      —mismas variables `dex_valkey_*` del grupo `valkey`/`valkey_sentinel`, sin
      inventar una segunda convención—, con `dex_dashboard_valkey_key_prefix:
      "dex-dashboard:"` como única variable propia de este rol, para no mezclar sus
      claves con las de dex.
      **Lo que destapó escribir la documentación, por segunda vez en este plan** (la
      primera fue el campo lápida de arriba): al describir «qué hace el balanceador» en
      `despliegue-ansible.md` tocó comparar las dos plantillas línea a línea, y la de
      `dex_dashboard` sencillamente no tenía bloque `valkey:` — el panel desplegado con
      dos hosts, tal cual trae el propio inventario de ejemplo, se quedaba con sesiones y
      presupuesto de login **por proceso**, exactamente el agujero que la Task 8 había
      cerrado en el código y que ningún test de esa tarea podía ver, porque no toca
      Ansible. Ningún brief anterior lo pedía.
      **Probado de extremo a extremo**, no solo el renderizado: converge local dos veces
      con `changed=0` en las dos plays (`dex` y `dex_dashboard`); con un Valkey de
      verdad alcanzable en la dirección que la plantilla calcula, `dex-dashboard-converge`
      arranca, se queda arriba y sirve (`302` en `/`, sin sesión, lo esperable); y la
      prueba que de verdad importa, una clave real en Valkey tras esa petición:
      `dex-dashboard:dl:<hash>` —el contador del `attemptLimiter`, con el prefijo
      correcto y sin pisar el `dex:` de dex—.

Un límite que queda, documentado y sin cerrar en falso: la sonda de disponibilidad del
panel sigue sin decir la verdad. En TODO.md y en
[despliegue-ansible.md](documentacion/despliegue-ansible.md#qué-no-cubre-este-despliegue).

---

### 24. 🔐 Certificado de cliente en Valkey, y el bus del cluster autenticado

> Cierra las dos entradas del TODO «La conexión con Valkey no presenta certificado de
> cliente» y «En topología cluster, el bus queda sin autenticar». Iban por separado
> porque parecían arreglos distintos; resultaron ser el mismo cambio.

- [x] **`tls.cert` y `tls.key` en el bloque `valkey` de dex y del panel.**
      `pkg/valkey` presenta ahora su propio certificado, no solo la CA. El par se lee
      al arrancar y no en cada handshake: una ruta equivocada para dex diciendo cuál es
      el fichero, en vez de fallar cada conexión con un error que solo ve el servidor.
      `Validate` rechaza medio par —`cert` sin `key` o al revés— antes de mirar
      `addresses`, porque es un error con o sin almacén compartido.
- [x] **`tls-auth-clients` vuelve al `yes` de fábrica** en `managed.conf.j2` y en
      `sentinel.conf.j2`. Dex reaprovecha el par que ya tenía para el TLS del gRPC; al
      panel, que no sirve TLS propio, el rol le copia el suyo y lo monta.
- [x] **El bus del cluster queda autenticado.** No hacía falta nada más: era
      consecuencia directa de lo anterior.

**Lo que destapó probarlo**, y es lo que convirtió dos entradas en una: `tls-auth-clients`
**no es una directiva de clientes**. Es global, y gobierna también las conexiones que los
nodos se hacen entre sí. La entrada del TODO la trataba como una concesión a `pkg/valkey`
—«el cliente no sabe presentar certificado, así que se lo quitamos»— y en realidad era la
única autenticación que el bus del cluster puede tener: el bus no tiene un `requirepass`
equivalente. Con `no` puesto, bastaba con tener la CA para unirse al cluster. Por eso la
segunda entrada decía «se cierra con la mitad de arriba» y por eso no había una mitad:
había un solo cambio.

Lo segundo: los cuatro `valkey-cli` del rol **ya pasaban `--cert` y `--key`** desde que se
escribieron. Estaban mandando un certificado a un servidor configurado para no pedirlo ni
aceptarlo. No era un fallo —no rompía nada— pero es la clase de línea que se lee como
prueba de que algo está autenticado cuando no lo está.

Lo tercero, del lado del test: ninguno de los dos binarios rechaza campos desconocidos,
así que un tag `json` mal puesto en `TLSConfig` no habría fallado. Habría dejado el
certificado sin cargar y el servidor rechazando todo, con el motivo solo en su log. De ahí
el test que desmonta el bloque YAML **tal cual lo escribe el rol**, en vez de construir la
struct en Go. Saboteado cambiando `cert` por `clientCert`: cae. Efecto lateral que no se
buscaba: la validación del par a medias también lo caza.

Verificado contra un `valkey/valkey:8-alpine` con `tls-auth-clients yes` y una CA de usar
y tirar: con el par, `pkg/valkey.New` conecta y el `PING` responde; sin el par,
`connect to valkey: remote error: tls: certificate required`. Las dos plantillas de
configuración renderizadas con Jinja2 en las tres topologías más el caso sin certificado
de cliente —ocho renders—, todas YAML válido y con el bloque `tls:` correcto.

Queda documentado en despliegue-ansible.md un límite de migración que este cambio crea:
**un sentinel ya desplegado no recibe el `yes`**, porque su fichero no se reescribe nunca.
Sigue aceptando clientes sin certificado hasta que alguien lo migre a mano.

---

### 25. 🚪 El balanceador: HAProxy y keepalived

> Fase 3 de la
> [hoja de ruta](documentacion/specs/2026-09-03-despliegue-hoja-de-ruta.md).
> Spec en
> [2026-09-04-balanceador-haproxy-keepalived.md](documentacion/specs/2026-09-04-balanceador-haproxy-keepalived.md).

- [x] **Roles `haproxy` y `keepalived`**, en la última tanda del playbook. HAProxy
      termina el TLS público y reparte; keepalived mantiene la IP flotante con VRRP.
- [x] **El gRPC pasa en `mode tcp`, sin terminarse.** El 5557 ya sirve TLS con la CA
      interna y el panel lo verifica.
- [x] **`internal_ca_extra_sans`**, que es lo que hace posible ese passthrough.
- [x] **`dex_http_bind`, `dex_grpc_bind`, `dex_dashboard_bind`**: atar los puertos a la
      interfaz privada deja de ser un ajuste y pasa a ser requisito.
- [x] **El panel deja de hablar con el dex de su propia máquina** y pasa por el
      balanceador.

**Lo que destapó probarlo**, y es lo que más valió de toda la fase: **el panel no sabe
servirse bajo un prefijo**. Registra todas sus rutas en la raíz y su `baseURL` solo
construye el `redirect_uri` de OIDC. Publicado como `https://sso.interno/dex-dashboard`
—que es lo que el inventario de la **fase 2** ya traía— recibe `/dex-dashboard/callback`,
eso cae en su catch-all `"/"`, no hay sesión, arranca un login, dex devuelve al callback,
y vuelta. Bucle infinito de redirecciones. **11 intentos de login por cada intento de
entrar**, y lo único que lo paraba era el limitador que se añadió en la fase anterior.

O sea: el inventario de ejemplo llevaba desde la fase 2 describiendo un despliegue en el
que no se puede entrar al panel, y ninguna prueba de renderizado ni ningún `ansible-lint`
lo habría dicho nunca. Solo apareció al hacer un login de verdad contra contenedores de
verdad.

Lo que costó atribuirlo bien: el bucle pasa **igual con un solo panel**, así que no era el
balanceo; y pasa **igual con `curl` que con `urllib`**, así que no era el cliente ni las
reglas del prefijo `__Host-` en las cookies. Y el primer arreglo —quitarle el prefijo con
`replace-path`— fue una trampa: el callback completaba y parecía resuelto, pero el panel
redirigía a `https://sso.interno/`, sin prefijo, porque **cada enlace de cada plantilla
tiene el mismo problema**. Arreglar la entrada sin la salida se ve como un éxito durante
exactamente una petición.

La salida elegida es darle un nombre propio y repartir por cabecera `Host`. Cuesta un
nombre DNS más y un certificado que cubra los dos. Hacer el panel consciente del prefijo
queda como entrada propia del TODO.

**Lo demás que salió de las pruebas:**

- **`set-header` contra `add-header` no es un detalle de estilo.** Con `add`, el panel
  contó `1.2.3.4` —la dirección que yo puse a mano en la cabecera— como clave del
  limitador: el atacante elige su propio cubo en un Valkey que corre con `noeviction`.
  Con `set`, contó la real. Comprobado mirando qué clave existía y comparando su SHA-256,
  no leyendo la configuración.
- **`option httplog` en `defaults` hace que HAProxy avise en cada arranque** de que
  `fe_grpc` es TCP y no le sirve. Funciona igual, pero un aviso constante es donde se
  esconde el que sí importa.
- **keepalived arranca soltando «SECURITY VIOLATION - scripts are being executed but
  script_security not enabled»** si no se declara la política. Con
  `enable_script_security` el arranque sale limpio.
- **`map('extract', hostvars, 'clave')` revienta cuando la clave falta**, no devuelve
  `Undefined`, así que el `assert` de las prioridades fallaba con un error interno de
  Jinja en vez de con su propio mensaje —el que dice cómo arreglarlo—. Con
  `selectattr(..., 'defined')` el hueco se puede contar. `map(attribute=..., default=...)`
  tampoco sirve.
- **HAProxy resuelve las direcciones de `server` al arrancar y se niega a empezar** si un
  nombre no resuelve. Con las IP del inventario no pasa; con nombres, sí.
- **Levantar dos dex a la vez contra la misma base los hace competir por la migración**
  (`Table 'client' already exists`). Es exactamente lo que el `serial: 1` del playbook
  evita, visto de primera mano.

**Probado contra contenedores, con sabotaje donde había algo que demostrar:** el reparto
sin afinidad (9/9 entre los dos paneles con la misma sesión, ocho páginas autenticadas,
todas 200), el `X-Forwarded-For`, el passthrough del gRPC verificado contra el nombre del
balanceador —y saboteado quitando la SAN: `x509: certificate is valid for
t13-dex-1-sinsan, not sso.interno`—, la sonda sacando un nodo (`Layer4 timeout`) y
devolviéndolo (`Layer7 check passed, code: 200`), y la reemisión de certificados al
cambiar las SAN, con `changed=0` en la segunda pasada.

**VRRP no.** Necesita dos máquinas y una L2; dos contenedores con `NET_ADMIN` en el mismo
host comparten pila de red y el resultado no diría nada. Está en la lista ejecutable de
[despliegue-ansible.md](documentacion/despliegue-ansible.md), con los del failover de
sentinel.

### 39. 🔑 SSO de Keystone desde el panel, y el timeout del conector

- [x] **`keystoneSSO`** (`server/authflow/keystonesso.go`): un panel que ya tiene el
      token de Keystone lo envía a `POST /sso/keystone` y las aplicaciones OIDC entran sin
      formulario; pensado para abrir Commvault desde el panel sin segundo login. Sale por
      `finalizeLogin`, así que MFA y consentimiento siguen aplicando; `prompt=login` no lo
      usa. Documentado en [keystone_connector.md](documentacion/keystone_connector.md), §3b.
- [x] **Timeout de 30 s en el cliente HTTP del conector**, traído de la rama
      `fix/keystone-http-timeout`. Con `http.DefaultClient`, un Keystone que no respondía
      colgaba el login sin límite; con el SSO, además, cada `/auth` con cookie.

Lo que destapó probarlo en vivo contra `Ejemplos/keystone` (dex local, `cacheTTL: 1m`):

- **`TokenIdentity` escribía el token entero en el log cuando Keystone lo rechazaba**
  (`subject_token=gAAAA…`). Un rechazo no siempre es un token muerto (un 5xx o un error de
  política caen en el mismo sitio), y con el SSO ese camino se recorre con cada cookie
  caducada. Ya no se registra, y un test lo vigila.
- **Con la caché, un token revocado sigue entrando hasta que caduca su entrada.** Lo
  comprobé: revocado en Keystone, siguió dando `code` durante el minuto de caché; después
  dex enseña el formulario y borra la cookie. Ya estaba documentado como límite.
- **El admin sin scope no puede revocar tokens ajenos** en las políticas de 2026.2: la
  revocación se probó con el propio token del usuario.


### 40. 🏷️ Claims de Keystone configurables por cliente

- [x] **`keystoneClaims`**: `keystone_user_id`, `domain_id`, `domain_name` y `roles` para
      los clientes del conector; `upn`, `email` con el UPN y `openstack_token` solo para
      los que lo pidan. Los datos viajan en un campo genérico `Extra` de los claims
      guardados (columna `claims_extra` en SQL, ent, etcd y kubernetes), y qué recibe
      cada cliente se decide al firmar. Diseño y plan en
      [documentacion/specs/2026-12-19-claims-keystone.md](documentacion/specs/2026-12-19-claims-keystone.md);
      uso en [keystone_connector.md](documentacion/keystone_connector.md), §3c.

Lo que destapó probarlo en vivo contra `Ejemplos/keystone`:

- **Con `fetchRoles`, el login no ha llevado nunca roles en `groups`; el refresh sí.**
  `Login` pedía los roles con el token del usuario, Keystone respondía 403 y el error se
  descartaba sin avisar. Los claims nuevos piden los roles con el token del usuario de
  servicio y salen bien. Arreglado: `groups` toma ahora los roles de esos claims, en
  login, intercambio de token y refresh, y el refresh deja de arrastrar `roles` si se
  apaga `fetchRoles`. `TestRealKeystoneFetchRolesGroups` lo comprueba contra el
  Keystone del ejemplo; sin el arreglo, el login sale sin `member@demo`.
- **El token de Keystone no llega a disco salvo en las filas de vida corta.** Comprobado
  en el sqlite tras un login, un refresh y un SSO: ni `refresh_token` ni
  `user_identity` lo contienen.
- **Al cerrar la sección del SSO se le dio el número 26, que ya era el del panel.** Ahora
  es la 39.
- **La revisión final encontró el token de Keystone guardado en la caché de
  identidades.** `TokenIdentity` metía `openstack_token` en la identidad y la cacheaba
  entera, también en Valkey, que puede compartirse con otros servicios: un token
  reutilizable en claro, aunque `keystoneClaims` no estuviera configurado. Ahora la
  caché guarda la identidad sin el token y se repone al leerla; probado en vivo con
  `cacheTTL`. La misma revisión cerró que `Extra` pudiera colar claims no previstos
  (`email` sin scope): solo se emiten los de Keystone.

---

## 🔄 Sincronización con upstream — bloques cerrados

> Divergencia de partida: **313 commits de upstream / 52 nuestros** desde `99c4233`
> (último merge `5366eefa`, 2026-03-01). **Todos los bloques cerrados**, F incluido: el
> re-port es ya la línea principal del fork.

- [x] **Bloque A — Parche de seguridad inmediato.** Cinco fallos que upstream ya había arreglado: binding del auth code en el device callback (canje entre clientes), `client_secret` filtrado en el redirect del navegador, comparaciones de secreto a tiempo constante en refresh y device flow, y saneado del parámetro `back` (open redirect). Con test de inyección entre clientes.
- [x] **Bloque B — Dependencias de seguridad.** x/crypto, x/net, go-jose, goxmldsig, etree, go-ldap, go-sqlite3, grpc, go-oidc y mapstructure. Deliberadamente **sin** cel-go/webauthn/otp/gokrb5, que son features y no fixes.
- [x] **Bloque C — CI y build.** Quitado el `continue-on-error` del job de lint (el gate era decorativo), los tres pins de golangci-lint alineados en 2.13.1, e imágenes base al día.
- [x] **Bloque D — P1 y debilidades propias.** Doble decodificación de `redirect_uri`, nil-deref en `CreateConnector`, doble-submit de aprobación, y eliminación del campo oculto con la contraseña en el paso TOTP.
- [x] **Bloque E — El `sub` plano.** Decidido: cedemos al formato de upstream. El `sub` vuelve a ser el par `(userID, connectorID)` en protobuf-base64, y con él se va el escaneo de conectores de `api.go`, que solo existía para compensarlo. Es un cambio incompatible para quien indexe por `sub`; documentado en el `CHANGELOG`. A cambio quedamos alineados para heredar `sid`, back-channel logout y revocación con alcance de sesión en el bloque F.
- [x] **Bloque G — Devolver a upstream.** [dexidp/dex#4986](https://github.com/dexidp/dex/pull/4986) enviado: el fixture de `connector/oidc/oidc_test.go` publica `"RSA"` como `alg` y `kty`, lo que les romperá los tests en cuanto suban a go-oidc 3.20. El otro candidato (nuestro fix de token exchange, `21c99b5e`) resultó innecesario: el refactor de upstream a `server/grants/tokenexchange.go` ya no persiste refresh token ni offline session, así que el bug murió por el camino. **Cerrado sin entrar** el 2026-10-11: upstream hizo el mismo cambio por su cuenta en `901d6d29`, al subir go-oidc a 3.21; se cerró con una nota que enlaza su commit.
- [x] **Bloque H — Sincronización de octubre (2026-10-11).** Merge de 53 commits de upstream hasta `ef96b8ad` (base `ab64ed77`), en la rama `sync/upstream-2026-10`. Trae gRPC 1.84, `invalid_grant` en refresh tokens rechazados, `rootCAs` en el conector OIDC con `providerDiscoveryOverrides`, TLS web configurable, grupos en contraseñas, el GC de Kubernetes tolerante a borrados concurrentes y gomplate fijado por digest. Encima: Go 1.27.2 en todo, x/net 0.60.0 (raíz y `api/v2`), golangci-lint 2.14.0, la política TLS en el rol `haproxy` y los grupos en el panel. Verificado con `go test ./...`, `govulncheck` sin hallazgos y contra `Ejemplos/dashboard`: imagen con go1.27.2 y gomplate 5.2.0, `invalid_grant` y `client_id` en el log en vivo, y grupos de punta a punta (sin grupos da 403; `solo-lectura` solo lee; `dex-admins` escribe; vaciarlos se rechaza).
  Lo que destapó probarlo:
  - **Un parche de Go rompe el linter.** golangci-lint 2.13.1, tanto el binario oficial como el del hook, está compilado con go1.27.0 y no sabe leer el export data de 1.27.2: falla en cualquier paquete con `export data version 5 is greater than maximum supported version 4`, y con `GOTOOLCHAIN=go1.27.0` da 0 incidencias. Subir el parche de Go obliga a subir el linter, y upstream (en 1.27.1) todavía no se ha topado con ello.
  - **El re-port había perdido un pin del bloque C.** El `Makefile`, que es lo que usa CI, lintaba con 2.4.0 mientras `pre-commit` iba en 2.13.1. Y el toolchain estaba en tres versiones a la vez (1.25.8 en `go.mod`, 1.25 en CI y 1.26.4 en la imagen): CI nunca había compilado lo que se publicaba.
  - **`web.tlsCiphers` no sirve en nuestro despliegue.** Con Ansible, dex sirve HTTP detrás de HAProxy, así que la opción de upstream no tenía efecto ahí; el ajuste correspondiente fue `ssl-default-bind-*` en el rol `haproxy`. Además, los nombres de curva de dex son los de Go (`CurveP256`) y los de HAProxy los de OpenSSL (`P-256`).
  - **Vaciar una lista no se puede tratar igual en grupos que en clientes.** En clientes, el panel acepta con una nota que una lista vaciada no cambie. En grupos eso dejaría un permiso puesto sin avisar, así que se rechaza: es la primera vez que la limitación de protobuf toca autorización (ver la revisión de la API en [TODO.md](TODO.md)).
  - **`go test` y lint no son lo que corre CI.** El primer CI del merge falló en
    `make verify`: el generador de ent usa `golang.org/x/tools`, y la v0.49.0 tampoco lee
    el export data de Go 1.27.2 (el mismo cambio de formato que rompía golangci-lint).
    Se arregló con x/tools 0.50.0, una sola línea. Al repetir `make verify` en local salió
    un segundo fallo que CI habría encontrado después: `examples/go.mod` tenía que seguir
    a `api/v2` en x/net. Antes de un push que toque dependencias o el toolchain hay que
    pasar `make verify`, no solo los tests.
  - **El `protoc` de `bin/` es x86_64 y aquí no hay Rosetta.** `api.pb.go` se regeneró con los mismos pins en arm64; que el resto de ficheros generados saliera idéntico confirmó las herramientas. Pendiente que el `Makefile` descargue el binario de la arquitectura de la máquina.
- [x] **Publicada `fork-v2.2.0` (2026-10-11), sobre el master de octubre.** Sustituye a
  `fork-v2.1.0`, que nunca llegó a subir y se borró en local. El inventario de ejemplo
  pasa a fijar `fork-v2.2.0`, y `galaxy.yml` ya decía 2.2.0, que es lo que comprueba
  `release.yaml`.
  Lo que destapó: **una etiqueta que espera el push se pudre.** La 2.1.0 se movió a
  propósito el 4 de septiembre para no publicar Valkey sin autenticar, y cinco semanas
  después habría salido con dos vulnerabilidades de gRPC alcanzables y sin los arreglos
  de octubre. Lo que se publica se decide al publicar, mirando el master de ese momento,
  no se deja preparado en una etiqueta.
  Y lo que destapó el primer intento: **el pipeline de release no había funcionado nunca
  con las etiquetas del fork.** Las reglas de `metadata-action` son las de upstream y
  solo etiquetan por semver; `fork-vX.Y.Z` no lo es, así que no salía ninguna etiqueta de
  imagen y el push fallaba con «tag is needed when pushing to registry». La release de
  `fork-v2.0.0` falló igual el 2 de septiembre, y su imagen nunca existió en GHCR: lo
  único publicado eran `latest` y `master`, desde el CI de master. Nadie lo vio porque
  un workflow en rojo tras una etiqueta no avisa a nadie. Se arregló con reglas
  `type=match`, probadas ejecutando en local la `metadata-action` fijada con un push
  simulado de la etiqueta. Como con la 2.2.0 no había salido ningún artefacto, la
  etiqueta se movió al commit arreglado en vez de sacar una 2.2.1 vacía.
  El segundo intento publicó las imágenes y falló en el job de la colección, el
  siguiente paso que nunca se había ejecutado: `ansible-galaxy install -p inst/` decía
  «Nothing to do», porque el `ansible.cfg` del repo resuelve `rasty94.dex` contra el
  checkout, y el playbook, buscando solo en `inst/`, no la encontraba. Como las imágenes
  ya existían, mover la etiqueta otra vez las habría sobrescrito con otro digest; en su
  lugar la release se completó a mano desde un worktree en la etiqueta, repitiendo los
  pasos del workflow ya arreglado (galaxy.yml contra la etiqueta, build, instalación
  limpia con sus dependencias, `--syntax-check`) y adjuntando el tarball con
  `gh release create --verify-tag`. El tarball descargado de la release es idéntico al
  construido, y las dos imágenes arrancan con go1.27.2 y el commit `206f452d`.
  Queda una marca de todo esto: las imágenes 2.2.0 dicen
  `v0.1.0-20261011195910-206f452d` en `dex version`, porque `scripts/git-version` solo
  reconocía etiquetas `v*`. Arreglado para la siguiente, sin reconstruir estas.
  **La lección: un pipeline que nunca ha llegado al final no está probado, por mucho
  que cada pieza lo esté.** Cada fallo tapaba el siguiente paso.
- [x] **Bloque I — Sincronización de noviembre (2026-11-27).** Merge de 95 commits de
  upstream hasta `2c8caf40` (base `05a27505`), en la rama `sync/upstream-2026-11`. Trae
  ID-JAG en el token exchange, `login_hint` en el formulario de contraseña, `allowedGroups`
  aplicado siempre en el conector OIDC (cambio incompatible, en el `CHANGELOG`), el
  rechazo del refresh para cuentas bloqueadas, la identidad persistida en el grant de
  password, la comprobación del `sub` de userinfo y una tanda de arreglos de refresh
  (bloqueo de `/token`, panic en la rotación, `invalid_grant` al desaparecer el usuario
  arriba). Dependencias a lo de upstream (gRPC 1.85, x/net 0.63, golangci-lint 2.15.0,
  Go 1.27.4 en la imagen), salvo `valkey-go`, que se queda en la 1.0.77 del fork; `go.mod`
  pasa a 1.27.4 para que coincida con la imagen. Conflictos de código en cinco sitios, todos
  de juntar ambos lados: el limitador del fork junto a los campos nuevos del grant de
  password; el `form` del paso TOTP junto al `login_hint`; y los clientes estáticos, que
  upstream envolvió en `staticClient{Client, IDJAGPolicy}`, con la recarga en caliente
  del fork. Esto último se resolvió con `staticClientsToStorage`, común al arranque y a
  la recarga; las políticas ID-JAG solo se leen al arrancar. Verificado con `go test
  ./...`, `go vet`, `make verify`, lint a cero y `govulncheck` sin hallazgos, y contra
  `Ejemplos/dashboard`: imagen con go1.27.4; `login_hint` rellena el usuario; grant de
  password con refresh 200, `last_login` actualizado y 429 al cuarto fallo con
  `attempts: 3`; recarga de un cliente estático renombrado, y uno sin nombre rechazado
  conservando el anterior.
  Lo que destapó probarlo:
  - **La recarga de configuración nunca ha funcionado en la imagen Docker.** El
    entrypoint de upstream renderiza la config con gomplate a un temporal en `/tmp`, y
    `ReloadConfig` relee ese temporal. Desde el panel, «Configuration reloaded.» y nada
    cambia. Para probar el refactor hubo que editar el temporal dentro del contenedor.
    Arreglado justo después, en la sección 33.
  - **`docker start dex-dashboard` no siempre basta.** Tras reiniciar dex, el panel
    puede seguir «Up» pero sin red, y `docker start` sobre un contenedor en marcha no
    hace nada: hace falta `docker restart`. Corregido en `CLAUDE.md`.
  - **Esta vez el linter no se rompió.** golangci-lint 2.15.0 también está compilado con
    go1.27.0, y aun así lee bien el export data de 1.27.4. El fallo de octubre era del
    formato de 1.27.2 frente a binarios anteriores a él, no de cualquier parche.

> Nota: era la última contribución prevista al repo público —a partir de ahí los arreglos
> se quedaban en el fork—, pero la purga RGPD resultó lo bastante grave para hacer una
> excepción: [dexidp/dex#5000](https://github.com/dexidp/dex/pull/5000). La regla sigue
> siendo esa; las excepciones las decide el usuario, caso por caso.

### Bloque F — El re-port sobre el layout nuevo de upstream

> El más largo de todos, y el único que no se podía hacer con un `git merge`. Terminó
> siendo la línea principal del fork: `master` es hoy este re-port, y el anterior queda
> respaldado en la rama `master-pre-upstream-sync` y en la etiqueta
> `pre-upstream-sync-2026-09-02`, ambas en `origin`.

- [x] **Re-port sobre `upstream/master`.** Se hizo en la rama
      `feat/upstream-sync-2026-08`, partiendo de `upstream/master` y en un worktree
      aparte para no mezclarla con la línea viva. Rebanada a rebanada:
      - [x] `connector/keystone/` completo, más el registro de sus colectores en `cmd/dex`.
            Entró **sin una sola edición**: compila contra el layout nuevo tal cual. Confirma la
            estimación de coste cero para esta pieza.
      - [x] Rate limiting de login, ahora en un paquete propio `server/ratelimit` compartido
            por el flujo interactivo y el grant de password, con test de extremo a extremo del
            throttling en el grant. Dos mejoras sobre el original: la IP se lee del resolutor
            de upstream (nuestro `clientIP` se fiaba del primer `X-Forwarded-For`, spoofeable),
            y los valores por defecto viven dentro de `ratelimit.New`. El router adjunta ahora
            siempre una IP al contexto, si no todos los clientes compartirían bucket.
      - [x] **i18n** → `server/templates/`. Las traducciones se aplican al marcado de
            upstream en vez de sustituirlo por el de master, así se conservan su tema,
            el `remember_me` y las páginas que el fork no tenía (logout, home,
            totp_verify). El juego de claves se rehace: donde el fork concatenaba en la
            plantilla ahora hay cadenas con marcador y `printf`, porque concatenar
            funcionaba en inglés y español por casualidad y se rompe en cuanto un idioma
            cambia el orden. 54 claves × 5 idiomas, con respaldo al inglés clave a clave.
      - [x] **Traducir `webauthn_verify.html`.** El mecanismo ya estaba en el propio
            fichero (`const mode = {{ .Mode }}`): `html/template` trata ese bloque como
            contexto JavaScript, así que un apóstrofo sale como apóstrofo dentro de
            comillas dobles en vez de como `&#39;`. 66 claves en total.
      - [x] **Theming por cliente** (`LogoURL`, `PrimaryColor` por `client_id`) →
            `server/templates/`. El `client_id` viaja por contexto y solo lo marcan los
            tres sitios que renderizan una página de un cliente concreto; reproducir el
            `Brand` posicional de master habría obligado a cambiar las doce firmas para
            que nueve pasaran un cliente vacío. El paquete de plantillas no depende de
            storage: el respaldo al `logoURL` del cliente entra como función estrecha.
            `primaryColor` se valida al cargar la config, porque se interpola en un
            `<style>` y CSS no es un contexto que `html/template` escape.
      - [x] Trusted device sobre la maquinaria de cookies de upstream. El token de
            Keystone ya no viaja en claro: va sellado con AES-GCM, reutilizando las
            primitivas de la cookie de sesión de upstream (exportadas, para no escribir
            un segundo cifrado). **Cambio incompatible**: con `mfaTrust` activado y sin
            `encryptionKey`, dex se niega a arrancar. La clave no puede salir de
            `sessions.cookieEncryptionKey` porque esa config vive tras el feature flag
            de sesiones, y los dispositivos de confianza son independientes de él.
      - [x] Flujo TOTP en el servidor (`ErrTOTPRequired`) → `server/authflow/`. El
            `server/mfa` de upstream **no sirve** para esto: su MFA es posterior a la
            identidad (corre tras `finalizeLogin`, con un usuario de dex y el secreto TOTP
            guardado por dex), mientras que el nuestro pasa dentro del intercambio de
            credenciales, sin identidad todavía y sin que dex vea nunca el secreto. Son
            ortogonales, así que el flujo Keystone se queda en `handlePasswordLogin` y el
            de upstream sigue intacto.
            El estado propio de la pantalla viaja en un `templates.PasswordForm`, porque
            juntar las dos firmas daba trece parámetros posicionales. El bloque TOTP entra
            con el marcado de upstream y en inglés: portar la plantilla de master habría
            revertido su tema nuevo y perdido `remember_me`.
      - [x] `.proto` y config dinámica de gRPC. Nuestra única extensión del `.proto`
            resultó ser `ReloadConfig`; el resto de la rebanada fueron los actualizadores
            de `storage/static.go` (upstream devuelve el envoltorio por valor y sin forma
            de cambiarlo) y la autenticación por token, que upstream no tiene en absoluto
            — se apoya solo en mTLS. Dos mejoras sobre el original: `mutatingPrefixes`
            suma `Terminate` y `Reset`, métodos nuevos de upstream que destruyen sesiones
            y segundos factores y habrían pasado sin auditoría; y tanto los actualizadores
            como los interceptores tienen ya test, que no tenían en `master`.
      - [x] **Portar el tooling del fork**: `.pre-commit-config.yaml`, el objetivo del
            `Makefile` que compila los tres binarios y `sonar-project.properties`.
      - [x] **Portar la documentación del fork**: `CHANGELOG.md`, `TODO.md`, `DONE.md`,
            `SECURITY_FIXES.md` y `documentacion/`. **No** se restauran `.envrc`,
            `.gitpod.yml`, `flake.nix`, `flake.lock` ni `MAINTAINERS`: son ficheros de un
            upstream antiguo que el fork heredó y que upstream ya sustituyó por `devenv`.
            Tampoco `fix_signatures.py`, un script de migración de un solo uso ya
            consumido — conviene borrarlo también de `master`.
      - [x] **Hecho el cambio: la rama es ya `master`.** Antes, un repaso de extremo a
            extremo sobre la imagen construida desde la rama: login completo hasta el
            panel, las siete vistas respondiendo, Conectores listando de verdad, Estado
            leyendo la telemetría real de dex, y un POST destructivo sin token CSRF
            rechazado con 403. Destapó una regresión, ya corregida: la etiqueta de
            usuario salía en inglés por haber adoptado el marcado de upstream.
            El master anterior queda recuperable por nombre, no solo por reflog, en la
            rama `master-pre-upstream-sync` y la etiqueta `pre-upstream-sync-2026-09-02`,
            ambas en `origin`. Son 87 commits que no están en esta línea, porque el
            re-port se rehízo sobre el layout nuevo en vez de fusionarse.
      - [x] `web/`: CSS, temas y plantillas. **Casi nada había que portar.** Los doce
            SVG de conector ya están en upstream byte a byte idénticos, y su mecanismo
            para pintarlos (reglas CSS por tipo con `dex-btn-icon--{{ $c.Type }}`) es
            mejor que la cadena `if/else` del fork, que no cubría `local` ni los mock y
            perdía los colores de marca. El resto del CSS del fork es de su propio
            maquetado, el que la reescritura de upstream sustituyó, y no lo referencia
            ninguna plantilla. Solo entró el pie de página, con un fallo corregido: en
            `master` la cadena lleva `%d` y la plantilla no lo interpola.
      - [x] **Arreglado un defecto propio**: el `primaryColor` por cliente no pintaba
            nada. `header.html` definía `--primary-color` y ningún selector del CSS de
            upstream la leía. El test comprobaba el mecanismo (que el `<style>` aparece)
            en vez del efecto. Ahora el botón primario, su hover y el foco del campo leen
            las variables con el hex del tema como respaldo, y el test lo exige por
            selector.
      - [x] **Portar `cmd/dex-dashboard` y la cadena Docker.** Inventariado: ~30
            ficheros, ~5100 líneas, de las que ~4800 son acarreo directo. `api/v2` no se
            mueve y los mensajes nuevos son aditivos, así que los literales con campos
            nombrados siguen compilando. Lo que necesita decisión real:
            - `server.EncodeSubject` **no existe** en upstream. Su equivalente exacto es
              `server/tokens.GenSubject(userID, connID)` — verificado, misma firma y
              mismo `internal.Marshal`. Es cambiar un import y una llamada.
            - `server.ConnectorsConfig` **sí** sigue en `github.com/dexidp/dex/server`;
              lo que se movió es la interfaz `ConnectorConfig` a `server/connectors`. El
              panel nunca la nombra, solo llama a la factoría, así que no le afecta.
            - **`config.docker.yaml` choca de verdad**: upstream sustituyó
              `expiry.signingKeys` por un bloque `signer:` completo. Hay que rehacer la
              mezcla sobre su estructura, sin perder nuestro `web.headers` ni el bloque
              `grpc:`, del que el panel depende para existir.
            - `cmd/docker-entrypoint` **ya existe** en upstream: es una mezcla, no un
              alta. Hay que llevar `needsTemplating`/`isCommand` y reconciliar los dos
              `main_test.go`.

            Resuelto todo. Dos hallazgos no previstos: el linter de la rama destapó que
            `handleLogin` era código muerto sin ruta que lo montara, y `.gitignore`
            ignoraba `.pre-commit-config.yaml` **a propósito** — no faltaba por descuido,
            upstream no lo versiona. Al pasarlo a versionado, `go mod tidy` pidió
            reclasificar tres dependencias de indirectas a directas; no entra ninguna
            nueva. Verificado construyendo la imagen y arrancando dex con ella.
      - [x] **`api_connectors_crud`.** Upstream mete las cuatro RPC de conector detrás
            de ese feature flag, que viene apagado, así que sin él la pestaña de
            Conectores no funciona. No se toca el valor por defecto —activarlo para todo
            el que encienda gRPC sería ampliar la superficie más de lo necesario—: lo
            activa el compose de ejemplo, y el panel ya explica el error con todas las
            letras cuando está apagado. Verificado en el despliegue: lista conectores de
            verdad.

  Por qué no es un `git merge`: upstream troceó `server/` en subpaquetes y los seis ficheros donde vive nuestro trabajo (`handlers.go`, `oauth2.go`, `api.go`, `templates.go`, `refreshhandlers.go`, `deviceflowhandlers.go`) ya no existen allí, así que git los ve como modify/delete. No activar de golpe lo nuevo de upstream (sesiones, `sid`, back-channel logout, PKCE configurable, CEL, Kerberos).

### 🧹 Deuda técnica cerrada

- [x] ~~**Coste de resolver el `sub` plano**~~: resuelto de raíz en el bloque E. Al volver al `sub` de upstream el connector id viaja dentro del subject, así que `ListRefresh`/`RevokeRefresh` lo decodifican en lugar de recorrer los conectores.
- [x] ~~`newAuthInterceptor` comparaba el token de administración con `!=`~~: es un secreto compartido validado antes de autenticar nada, ahora usa `subtle.ConstantTimeCompare`.

---

### 26. 🎛️ Dashboard de administración

Panel de administración en `cmd/dex-dashboard/`, binario aparte que habla gRPC con Dex.
Cómo funciona: [documentacion/dashboard-administracion.md](documentacion/dashboard-administracion.md).
Ejemplo listo para levantar: `Ejemplos/dashboard/`.

- [x] **Fase 1 — Solo lectura.** Login OIDC contra el propio Dex con gate por grupo o email de
      rescate. Vistas de clientes, conectores, usuarios locales, sesiones y versión. El token de
      administración se queda en el servidor y nunca llega al navegador; las sesiones son
      opacas y viven en memoria.
- [x] **Fase 2 — Escritura con dos niveles.** `admin.groups` da entrada, `admin.writeGroups`
      habilita los cambios, y con el segundo vacío el panel es de solo lectura para todos.
      Revocación de refresh tokens, CRUD de clientes OAuth2 y de usuarios locales. Lo
      destructivo pasa por una página de confirmación que explica qué se rompe. Las contraseñas
      se hashean con bcrypt en el panel, así que el texto plano no llega a la API de Dex.
- [x] **Auditoría con nombre.** La API gRPC autentica un token compartido, no a una persona, así
      que su log solo podía decir «lo hizo el token». El panel manda `x-dex-actor` y Dex la
      registra en cada operación que muta. No es identidad verificada por Dex: es un cliente ya
      de plena confianza atestiguando quién pidió qué.
- [x] **Fase 3 — Conectores.** Alta, edición y baja, más `ReloadConfig`. Los secretos se
      muestran como `__unchanged__` y se restauran al guardar, de modo que editar un campo no
      borra una contraseña. La configuración se valida contra la estructura real del tipo de
      conector, porque Dex solo comprueba que el JSON parsea y una config equivocada rompe
      todos los logins de ese conector.
- [x] **Fase 4 — Operación.** Vista de Status con la salud de Dex, tráfico y errores por
      endpoint, logins frenados por el rate limiter y contadores de Keystone, leídos del
      endpoint de telemetría desde el servidor.
- [x] **Búsqueda de sesiones sin pegar el `sub`.** Acepta también usuario + conector y construye
      el subject con `tokens.GenSubject`; el camino inverso, para un `sub` pegado, usa
      `tokens.ParseSubject`, exportada porque `server/internal` no es importable desde `cmd/`.
- [x] **Endurecimiento de sesión.** Caducidad por inactividad además de la absoluta,
      re-autenticación obligatoria para lo destructivo (`prompt=login`, con vuelta a donde
      ibas), prefijo `__Host-` en las cookies bajo HTTPS y límite de intentos en el login del
      panel, que hasta entonces no tenía freno.
- [x] **Esqueletos de conector por tipo**, sacados por reflexión del struct real y en orden de
      struct, para que lo esencial salga primero.
- [x] **Revocar todas las sesiones de un usuario** de una vez, que es el botón de un
      offboarding o un portátil perdido.
- [x] **Exportar la configuración** a YAML (clientes y conectores) para copia de seguridad,
      con confirmación y auditoría porque el fichero lleva credenciales vivas.
- [x] **Vista de Discovery**, lo que hay que entregar a quien integra una aplicación.
- [x] **Filtro por texto** en clientes, conectores y usuarios, distinguiendo una lista vacía de
      una lista filtrada.
- [x] **Docker.** El binario viaja en la misma imagen que Dex y corre como contenedor aparte;
      su configuración se renderiza con gomplate como la de Dex.
- [x] **Campos nuevos de `Client` y `Connector` en los formularios.** El cliente edita ya
      `allowedConnectors`, `ssoSharedWith`, `backchannelLogoutURI`,
      `postLogoutRedirectURIs` y `refreshTokenLifetime`; el conector, sus `grantTypes`.
      Son justo los mandos del logout y del SSO que acabamos de encender.
      **La asimetría importa**: los dos campos de valor único se vacían —upstream los
      declaró `optional` para eso— pero las listas no, porque una lista repetida vacía no
      viaja en protobuf y es indistinguible de «no toques este campo». El formulario lo
      avisa. Los grant types del conector sí se vacían: ahí la lista va envuelta en un
      mensaje. Comprobado sobre el despliegue, incluidos los dos casos de vaciar.

### 27. 🗄️ MariaDB en alta disponibilidad

> Fase 4 de la
> [hoja de ruta del despliegue](documentacion/specs/2026-09-03-despliegue-hoja-de-ruta.md).
> Spec en
> [2026-09-06-mariadb-alta-disponibilidad.md](documentacion/specs/2026-09-06-mariadb-alta-disponibilidad.md);
> documentación de uso en
> [despliegue-ansible.md](documentacion/despliegue-ansible.md).

- [x] **Roles `mariadb` y `orchestrator`.** El primero levanta el par primario/réplica
      en Docker con replicación semisíncrona
      (`rpl_semi_sync_master_wait_point=AFTER_SYNC`, corregido sobre el `AFTER_COMMIT`
      de fábrica de MariaDB) y GTID (`gtid_strict_mode=ON`), más el agente de sonda que
      dice por HTTP si un nodo es primario escribible (200) o no (503) — la réplica
      figura `DOWN` en HAProxy todo el rato, a propósito. El segundo corre en modo raft
      a tres, con el tercer voto en un balanceador y no en un nodo de datos, y detecta
      la caída y promueve.
- [x] **Frontend y backend `fe_mysql`/`be_mysql` nuevos en el rol `haproxy`**, en
      `mode tcp` con `balance first` y `check port {{ mariadb_probe_port }}`: un solo
      nodo activo a la vez, el que la sonda declara escribible.
- [x] **`dex_storage.host` pasa a apuntar al balanceador**, no a una máquina, y
      `ssl_mode` del inventario de ejemplo pasa a `"true"` porque la base ya es un
      componente propio, servido con el certificado de la CA interna.
- [x] **Orden de tandas del playbook**: CA interna → MariaDB → orchestrator → Valkey →
      dex → panel → balanceador. MariaDB antes que dex porque dex no arranca sin
      storage; orchestrator justo después porque no tiene nada que descubrir hasta que
      el par existe.

**Decisiones tomadas sobre la marcha, no en la hoja de ruta original:**

- **HAProxy y no ProxySQL**, corrigiendo la hoja de ruta: dex fija
  `transaction_isolation='SERIALIZABLE'` por conexión, y un proxy que multiplexa
  conexiones de cliente sobre las de backend tendría que rastrear esa variable o dex
  acabaría corriendo en el `REPEATABLE-READ` de fábrica sin decirlo — la misma pérdida
  silenciosa de corrección por la que se descartó Galera, entrando por otra puerta.
  HAProxy en `mode tcp` no multiplexa: es un tubo de bytes y no hay nada que rastrear.
- **Los tres privilegios de grano fino de MariaDB 10.5+ para orchestrator**
  (`SLAVE MONITOR`, `REPLICATION SLAVE ADMIN`, `READ_ONLY ADMIN`) más
  `log_slave_updates=ON` en los dos nodos: sin cualquiera de los cuatro, ningún
  failover promueve. Ninguno tiene equivalente en MySQL, así que ningún ejemplo
  pensado en MySQL los trae.

**Lo que destapó probarlo** — la parte que vale:

Un par recién creado no podía replicar con `gtid_slave_pos` vacío. La réplica se pone a
reproducir el bootstrap de la propia imagen, que ella misma ya ejecutó, y se para con:

```
Last_SQL_Error: Error 'Operation CREATE USER failed for 'dex'@'%'' on
query. Default database: 'mysql'. Query: 'CREATE USER 'dex'@'%'
IDENTIFIED BY 'convergesinsimbolo''
```

El arreglo: fijar `gtid_slave_pos` al `@@gtid_binlog_pos` del primario antes del
`CHANGE MASTER TO`, para que la réplica arranque su historia justo donde está el
primario y no la reproduzca desde el principio. Reproducido dos veces y saboteado
—quitando el fijado vuelve a salir el mismo error letra por letra— antes de darlo por
bueno.

Ligado a lo anterior: los usuarios de servicio (replicación, sonda, orchestrator) se
crean idempotentes en los DOS nodos, no solo en el primario. Una réplica que arranca
desde un GTID posterior a la creación del usuario en el primario nunca la recibe por
binlog, y orchestrator no podía conectarse a ella.

`Rpl_semi_sync_master_status` por sí solo miente. Medido contra un `mariadb:11.4` de
verdad:

| Momento | `..._status` | `..._clients` | Qué pasa de verdad |
| --- | --- | --- | --- |
| Recién arrancado, sin réplica | `ON` | `0` | La siguiente escritura bloquea 10 s y cae a asíncrono |
| Tras una escritura sin réplica | `OFF` | `0` | Ya cayó: `Rpl_semi_sync_master_no_tx` = 1 |
| Con la réplica enganchada | `ON` | `1` | Activa: `..._yes_tx` sube, `..._no_tx` se queda en 0 |

`status: ON` con `clients: 0` dice «habilitada», no «funcionando». La comprobación
correcta es la pareja, y el contador que vale para una alarma es
`Rpl_semi_sync_master_no_tx`.

El resto de lo que salió de probar, cada uno con su sitio propio en la documentación
de uso: `AFTER_COMMIT` es de verdad el valor de fábrica de MariaDB y no un error de
lectura de la spec —saboteado: sin la línea de la plantilla que fija `AFTER_SYNC`,
sale `AFTER_COMMIT`—; `mysql.slave_master_info` no existe en MariaDB, es de MySQL, y
el `GRANT` que lo suponía se retiró; el cliente `mariadb` reescribe su propio `argv`,
así que sabotear pasando la contraseña con `-p` no la deja visible en `docker top`
—la decisión de fichero-y-no-argv se mantiene igual, pero la prueba que la sostiene es
«el cliente se autocensura», no «se veía y ahora no»—; `split('\t')` dentro de un
escalar YAML plegado (`>-`) no interpreta el tabulador, hacen falta comillas dobles;
los defaults de un rol no son hechos del host —`hostvars[h].mariadb_probe_port` sale
indefinido desde la tanda del balanceador si el inventario no lo declara
explícitamente, aunque el propio rol `mariadb` tenga un valor por defecto, porque los
defaults de un rol solo están disponibles mientras ese rol corre—; con `serial: 1`,
una réplica que arranca primero en el grupo y no ve al primario un instante se habría
promovido sola de no ser porque la rama de arranque inicial solo se dispara para un
nodo pristino, sin replicar y sin datos —probado: primario parado, el rol se niega en
la réplica y el `read_only` queda intacto—; el primer arranque tarda ~10 s de más
mientras la semisíncrona espera una réplica que aún no existe, y deja
`Timeout waiting for reply of binlog` en el log, esperado; y Docker Desktop en macOS no
expone la red de host al propio Ansible, así que el `wait_for` del puerto se sustituyó
por `mariadb-admin ping` desde dentro del contenedor, que además es una sonda más
fuerte porque exige que el servidor conteste de verdad, no solo que el puerto esté
abierto.

Verificado en vivo un failover automático completo por el balanceador: `TestMySQL` de
`storage/sql` pasó contra el par a través de HAProxy (127.0.0.1:13300) en 15,4 s, y dex
se recuperó solo tras matar el primario, sin reiniciarlo — su pool de `database/sql`
reintentó conexión hasta que HAProxy tuvo un backend sano. Medido en un portátil con
los tres orchestrator en la misma máquina el 2026-09-06 —no representativo de un
despliegue real, solo cifras de referencia—: 4,64 s entre el `docker stop` del
primario y la sonda 200 del nodo promovido; 6,87 s hasta la primera petición de dex
con éxito (`/dex/auth`, que escribe en storage); tres peticiones de dex fallaron en
medio (`auth=500`); `healthz` no falló ninguna, porque no toca storage.

Tres huecos quedan abiertos y documentados como pasos del operador, no como bugs de
esta fase: un primario que reinicia vuelve en solo lectura y nada lo repone solo —ni
orchestrator (`set-writeable` es una orden manual) ni el rol (no promueve sobre
datos)—; `RecoveryPeriodBlockSeconds: 3600` bloquea una segunda promoción dentro de la
hora si la anterior no se confirmó —medido: 2 min 34 s bloqueado, ~3 s si se confirma
de antemano—; y el primario viejo que vuelve tras un failover queda huérfano, sin
`read_only=OFF` y sin replicar, observado cinco veces. Los tres, con las órdenes
exactas, en
[despliegue-ansible.md](documentacion/despliegue-ansible.md#lo-que-el-operador-tiene-que-hacer-a-mano)
y en [TODO.md](TODO.md).

**Lo que destapó la revisión final:** dos Critical y un tercero encontrado ya en la
tanda de arreglos. El primero, `mariadb_bind_address` del inventario de ejemplo atado
solo a la interfaz privada: el propio rol habla con su nodo por loopback (`root.cnf`,
la espera de arranque, el agente de sonda), así que ese valor dejaba al rol sin poder
hablar con el nodo que acababa de arrancar — se corrigió a una lista con el loopback
además de la interfaz privada, con un assert que lo exige antes de renderizar la
configuración. El segundo, orchestrator sin ninguna semilla de descubrimiento: arrancaba
con el backend vacío y nunca encontraba el par por su cuenta, así que el failover
automático no existía en un despliegue nuevo hasta un `api/discover` a mano — se
corrigió con `DiscoverySeeds` apuntando a los dos nodos del grupo. El tercero, ya en la
propia tanda de arreglos: un reinicio del rol podía caer en mitad del init de la propia
imagen de MariaDB (que arranca un servidor temporal en `--skip-networking` mientras crea
la base y el usuario de aplicación), matando el contenedor antes de que el `CREATE USER`
llegara a correr y dejando la base creada pero el usuario ausente para siempre y en
silencio — se corrigió esperando a que el init termine (`mariadb-admin ping`, que solo
contesta con el servidor definitivo arriba) tanto antes como después del reinicio, y
además garantizando el usuario de aplicación en el mismo bucle idempotente que ya
creaba los usuarios de servicio, para que un datadir a medias en cualquier otro momento
no lo deje sin dueño.

---

### 28. 📦 La colección de Ansible publicable

> Fase 5, y última, de la
> [hoja de ruta del despliegue](documentacion/specs/2026-09-03-despliegue-hoja-de-ruta.md).
> Spec en
> [2026-09-07-coleccion-ansible.md](documentacion/specs/2026-09-07-coleccion-ansible.md);
> documentación de uso en
> [despliegue-ansible.md](documentacion/despliegue-ansible.md) y en
> [ansible/README.md](ansible/README.md).

- [x] **`ansible/` es la colección `rasty94.dex`.** `galaxy.yml`, `meta/runtime.yml`,
      `README.md` y `CHANGELOG.md` propios; `ansible-galaxy collection build ansible/`
      produce `rasty94-dex-2.2.0.tar.gz` con los ocho roles, el playbook y el
      inventario de ejemplo dentro, y sin `.collections`, `inventories/local` ni
      ningún `.internal-ca`.
- [x] **El checkout resuelve la colección sin instalar nada.** Un enlace simbólico
      versionado, `ansible/.collections/ansible_collections/rasty94/dex → ../../..`,
      más `collections_path` en `ansible.cfg` (que sustituye a `roles_path`): desde la
      raíz del repositorio, `ansible-playbook rasty94.dex.site` resuelve al propio
      árbol; instalada en otra máquina, al `~/.ansible/collections` de esa máquina. Un
      solo nombre para las dos formas.
- [x] **El playbook pasa a `playbooks/site.yml`, invocado como `rasty94.dex.site`**, y
      cada tanda `roles:` va por FQCN (`rasty94.dex.mariadb`, `rasty94.dex.dex`…). "Solo
      FQCN" es una convención de este repositorio, no una regla de ninguna herramienta
      estándar (ver más abajo); la impone un hook local de `pre-commit`,
      `fqcn-en-playbooks`.
- [x] **`internal_ca_dir` se ancla en el inventario**
      (`{{ inventory_dir }}/.internal-ca`), no en el repositorio — el único cambio de
      comportamiento en un rol ya entregado, declarado como tal en el CHANGELOG con su
      migración. Un `assert` en la primera tarea del rol exige un inventario de
      verdad al que anclarse.
- [x] **`release.yaml` gana el trabajo `coleccion`**: construye el tarball, comprueba
      que la versión de `galaxy.yml` coincide con la etiqueta empujada, lo instala en
      un directorio limpio y corre `--syntax-check` contra la colección instalada (no
      el checkout) con el inventario de ejemplo. No publica: la colección se instala
      desde este repositorio, no desde Ansible Galaxy.
- [x] **Una sola versión de `ansible-lint`** (`26.8.0`) para el hook de `pre-commit` y
      el `.venv` documentado — antes convivían dos.

**Decisiones tomadas sobre la marcha, no en la spec original:**

- **El bump de `ansible-lint` (`v25.9.2` → `v26.8.0`) se adelantó de la tarea 5 a la
  tarea 1**, porque la versión vieja no podía convivir con el enlace `.collections`
  (ver más abajo): nada de `--no-verify` para meter el enlace en el repositorio.
- **La forma en bloque de `roles:` (cada rol en su propia `- rol`, debajo de
  `roles:` sin nada más en la línea) no se soporta: se prohíbe.** El hook de FQCN solo
  entiende `roles: [a, b]` en una sola línea; en vez de dejar pasar en silencio una
  lista en bloque que nunca llega a mirar, una línea `roles:` vacía hace fallar el
  hook con un mensaje que dice la única forma que sabe leer.

**Lo que destapó probarlo** — la parte que vale:

`ansible-lint` en su versión anclada por entonces (`v25.9.2`) entra en recursión sin
control al descubrir ficheros con el enlace `.collections` puesto: reconstruye el árbol
de colecciones y camina la propia colección como una raíz de lint adicional dentro de sí
misma, sin aplicar `exclude_paths` contra el `.collections` anidado que aparece dentro de
sí misma, y revienta con `OSError: [Errno 63] File name too long`, la ruta repetida
~89 veces. `26.8.0` del `.venv`, con el mismo `ansible/.ansible-lint`, el mismo enlace y
el mismo repositorio, no entra en recursión y pasa limpio: era un bug de la versión
anclada, no del enlace ni de la configuración de la tarea.

**Ninguna herramienta estándar impone "solo FQCN"**, y la spec (§3.2) afirmaba lo
contrario. `roles: [mariadb]` a secas pasa `ansible-lint` en perfil `production` sin un
solo aviso, porque `ansible/roles/mariadb` resuelve igual por directorio. Peor: con el
playbook invocado por FQCN (`rasty94.dex.site`), Ansible añade implícitamente la propia
colección (`rasty94.dex`) a la ruta de búsqueda de roles sueltos, así que ni siquiera
`--syntax-check` distingue una tanda con FQCN de una sin él — el sabotaje que la tarea 2
esperaba que fallara con «role not found» no falló. La garantía es de convención, no de
sintaxis, y quien la hace exigible es el hook local `fqcn-en-playbooks`, no
`ansible-lint` ni `--syntax-check`. La spec se corrigió para decirlo.

**`--syntax-check` no renderiza ninguna plantilla.** Comprueba estructura, YAML y que
cada rol y playbook por FQCN existan en la colección instalada — cazaría un rol o un
playbook mal nombrados al empaquetar, que es lo que la tarea 4 demostró renombrando
`roles/mariadb` a propósito (`[ERROR]: The role 'rasty94.dex.mariadb' was not found`).
Lo que no cazaría es un `bind_address` mal escrito: eso sigue exigiendo `--check --diff`
contra el inventario de ejemplo, que se queda fuera de CI porque
`community.docker.docker_compose_v2` no es un modo de comprobación de verdad — el propio
intento de demostrarlo en local levantó de verdad dos contenedores,
`mariadb`/`mariadb-probe`, con los nombres por defecto del rol, en vez de simular nada;
tuvieron que borrarse a mano junto con su volumen.

**`inventory_dir` puede valer la cadena literal `"None"`.** Con `-i host1,host2,` (el
inventario en línea, plugin `host_list`, sin fichero) `inventory_dir` no es un directorio
real: es la cadena `"None"`, y sin el `assert` que la tarea 3 añadió, la CA interna
caería en `./None/.internal-ca` bajo el directorio de lanzamiento, en silencio —
protegida de un commit por el `.gitignore`, pero incumpliendo la intención de "vive junto
al inventario" sin que nadie lo notara.

**Un `-p` limpio no es un entorno limpio.** `ansible-galaxy collection install` resuelve
las dependencias contra **todas** las rutas de colecciones configuradas, no solo la que
recibe `-p`: si `community.crypto` ya está en `~/.ansible/collections`, no la vuelve a
copiar («already installed, skipping»). Una instalación que parece limpia por tener un
`-p` a un directorio vacío puede estar usando dependencias de fuera sin decirlo.

**`tags` y `repository` son obligatorios en la práctica**, aunque `galaxy.yml` no los
marque como tales: un `galaxy.yml` mínimo salta con `galaxy[tags]` (el perfil
`production` de `ansible-lint` exige que al menos una etiqueta pertenezca a una lista
cerrada de categorías — ninguna de las etiquetas que describen el propio despliegue lo
es, hizo falta añadir `infrastructure`) y `galaxy[no-repository]`. Quitar
`CHANGELOG.md` añade además `galaxy[no-changelog]`.

**El primer intento del hook de FQCN, con `grep -v`, dejaba pasar un nombre corto junto
a uno cualificado.** `grep -v` descarta la línea **entera** en cuanto encuentra un FQCN
válido en ella, así que `roles: [rasty94.dex.mariadb, keepalived]` pasaba sin que nadie
viera el `keepalived` sin cualificar: la línea ya tenía un FQCN, y ese bastaba para que
`grep -v` la descartara completa. Se cambió a un `awk` que separa la lista por comas y
exige el FQCN elemento a elemento, no línea a línea — y una revisión posterior encontró
que ese mismo `awk`, con su patrón `/roles:[ \t]*\[/`, solo disparaba cuando el `[` iba
en la misma línea que `roles:`, así que la forma en bloque (`roles:` y cada rol debajo,
en su propia `- rol`) nunca se visitaba y pasaba en silencio; se corrigió prohibiéndola
en vez de intentar parsearla.

**`ansible-lint` tiene que correr desde la raíz del repositorio.** Desde dentro de
`ansible/` no ve `ansible.cfg`, no resuelve el FQCN de los roles y los hallazgos
cambian — comprobado antes de fijarlo así en la documentación y en el hook de
`pre-commit`.

**Lo que destapó la revisión final:** dos *Important*, uno por tarea. El primero, ya
descrito arriba: `inventory_dir` vale `"None"` con una lista de hosts en `-i`, y la CA
caería fuera del inventario sin ningún aviso — corregido con el `assert` de la tarea 3.
El segundo: el hook de FQCN, tras su primera corrección (el `awk` elemento a elemento),
seguía sin ver la forma en bloque de `roles:`, así que un rol sin cualificar dentro de
esa forma pasaba el hook sin que ni el comentario ni el informe lo dijeran — corregido
prohibiendo la forma en bloque en vez de intentar parsearla, con un mensaje de fallo que
dice la única forma que el hook sabe leer.

**Lo que destapó la revisión final de la fase 5** (opus, sobre la rama completa): cero
*Critical*, cuatro *Important*, arreglados todos en una única tanda de arreglos. Los
cuatro: el job `coleccion` de `release.yaml` publicaba la Release de GitHub aunque el
job `artifacts` fallara — es el único job que la crea, y sin `needs: artifacts` una
etiqueta con imágenes rotas quedaba publicada igual, con el tarball y sin imágenes;
`build_ignore` no cubría `.internal-ca` fuera de `inventories/`, así que `-i
ansible/hosts.yml` metía la clave privada de una CA real en el tarball; el mismo
`build_ignore` tampoco excluía `.ansible/`, la caché que `ansible-galaxy`/`ansible-lint`
dejan dentro de `ansible/`, así que un build local podía empaquetar la colección
duplicada dentro de sí misma; y ni `ansible-lint` ni el hook `fqcn-en-playbooks` corrían
en ningún workflow de CI, pese a que `CLAUDE.md` decía que CI lintea todo.

### 29. 🧭 Revisión de la API gRPC (2026-10-11)

Era la sección 7 del TODO. Alcance decidido: un documento de convenciones y los códigos
de error; vaciar campos y paginar se aplican solo a lo nuevo.

- [x] **Convenciones** en
      [documentacion/api-grpc-convenciones.md](documentacion/api-grpc-convenciones.md):
      lo nuestro fuera de los ficheros de upstream; campos propios en mensajes suyos, a
      partir del 1000; `optional` o lista envuelta para lo que haya que vaciar, sin
      `FieldMask`; validación en la API; paginación desde el principio en listados nuevos.
- [x] **Códigos de error.** Un interceptor en `cmd/dex/grpc_codes.go`, el más interno de
      la cadena, convierte el `Unknown` de siempre en `InvalidArgument`, `NotFound`,
      `AlreadyExists`, `FailedPrecondition`, `Unimplemented` o `Internal`, sin tocar el
      mensaje ni los booleanos `not_found`/`already_exists`. No toca ningún fichero de
      `server/apiserver`, así que no añade conflictos con upstream.
      Verificado en vivo contra `Ejemplos/dashboard`: campo que falta → `InvalidArgument`;
      contraseña estática → `FailedPrecondition`; `sub` basura → `InvalidArgument`;
      cliente inexistente → `NotFound`; token malo → `Unauthenticated` intacto. El panel
      repite sus 13 comprobaciones sin cambios, y el log de auditoría muestra el código.
      Los cuatro tests saboteados fallan: sin la regla de validación, con un interceptor
      que no pone código, con uno que pisa el que ya venía y con el recorrido roto.

Lo que destapó:

- **Clasificar por mensaje solo es seguro si algo lo vigila.** Los handlers aplanan los
  errores con `%v` y pierden el tipo, así que el interceptor tiene que leer el texto. Lo
  que lo sostiene es `TestEveryAPIServerMessageIsClassified`, que recorre el AST de
  `server/apiserver` y falla si un mensaje construido allí acabaría en `Internal`. Si
  upstream añade uno nuevo, el aviso llega en el merge y no en producción. En su primera
  pasada ya encontró `errIdentityUnchanged`, un centinela que nunca sale del handler y
  que ahora figura excluido con su motivo. El test también exige un mínimo de 40
  mensajes, para no pasar en verde sobre un recorrido roto.
- **Había un cuarto estilo de error**, el nuestro: `ReloadConfigResp` devuelve `success`
  y `error` con la llamada en OK. Se queda por compatibilidad, pero la convención lo
  descarta para lo nuevo.
- **La auditoría cubre las 32 RPCs por casualidad de nombres.** Todas las que cambian
  estado empiezan por un prefijo de `mutatingPrefixes`; una nueva con otro verbo
  (`Purge…`) pasaría sin registrarse. Queda escrito en las convenciones.
- **La validación de clientes vive en el panel, no en la API**: quien tenga el token
  guarda URIs vacías o mal formadas. Queda en el TODO como candidato a upstream.

### 30. 🧹 Pendientes rápidos (2026-10-11)

- [x] **`make generate-proto` en Apple Silicon.** El `Makefile` elige con `uname -m` el
      asset de protoc (`aarch_64`) y de sus plugins (`arm64`). Con `bin/` vacío baja los
      tres en arm64 y la regeneración deja el árbol igual; en x86_64 las URL son las de
      siempre.
- [x] **`Client.Key` retirado de `pkg/valkey`.** No tenía más uso que sus tests, y un
      ayudante de clave sin hashear invitaba a meter un secreto en el nombre de una clave.
- [x] **Lo de `cacheTTL`, documentado como es.** Comprobado en vivo: con
      `continue_on_connector_failure` en su valor por defecto, un `cacheTTL: "5min"` (o
      `cacheShared` sin Valkey) deja el error en el log a nivel `ERROR` y dex arranca sin
      Keystone; solo con `DEX_CONTINUE_ON_CONNECTOR_FAILURE=false` se niega a arrancar. La
      guía de Keystone y el CHANGELOG decían lo segundo sin matizar.
- [x] **El assert de `mariadb_bind_address`, con el mensaje correcto.**
- [x] **El panel distingue la clase de error por el código gRPC**: `Unauthenticated` y
      `Unavailable` por código; el texto solo elige la explicación dentro de una clase.

Lo que destapó:

- **La tarea del `bind_address` partía de una premisa falsa.** Pedía que el assert
  tolerase espacios tras la coma e IPv6 porque esos valores eran «funcionalmente
  correctos». Medido contra `mariadb:11.4`, ninguno lo es: con `"127.0.0.1, 127.0.0.2"`
  MariaDB aborta al arrancar, y con `::` o `::1` arranca pero no contesta por
  127.0.0.1, que es por donde el rol habla con su nodo. El assert hacía bien en
  rechazarlos; aflojarlo habría cambiado un fallo claro por un contenedor que no arranca.
  Lo único mal era el mensaje: con un espacio decía que faltaba 127.0.0.1. Ahora un assert
  previo lo explica. La primera medición, además, salió mal: 12 segundos no bastan,
  porque el entrypoint inicializa con la red apagada, y había que esperar a
  «ready for connections» con el puerto.
- **Un test que fingía la forma del error.** `TestRenderListShowsTheError` usaba un tipo
  cuyo `Error()` imitaba el texto de gRPC sin llevar código; en cuanto el panel miró el
  código, dejó de pasar. Era el doble el que estaba mal, no el código: se comprobó que el
  panel no envuelve con `%v` ningún error de dex. Ahora el test usa un cliente gRPC real
  contra un puerto cerrado. Y el fallo solo salió en la pasada completa: el test filtrado
  que se corrió primero no lo incluía.

### 31. 🩺 Fiabilidad en producción (2026-10-11)

- [x] **`/readyz` en el panel**, y HAProxy la usa en vez de `/healthz`: 503 si no llega a la
      API gRPC de dex (con su propio token, así que también cae si dex lo rechaza) o a
      Valkey, nombrando la dependencia pero no el error. En vivo: con Valkey parado da 503
      «valkey» y `/healthz` sigue en 200; al volver Valkey, vuelve a 200 sin reiniciar.
- [x] **Métricas de MFA y de sesiones**, solo en el fork: `dex_mfa_verifications_total`,
      `dex_auth_sessions_created_total` y `dex_auth_sessions_expired_total`. Los tipos van en
      ficheros propios; en los de upstream, 10 líneas añadidas y ninguna cambiada.
- [x] **Aviso de recuperaciones de orchestrator sin confirmar**: hooks que escriben
      `ORCHESTRATOR RECOVERY NEEDS ACK` en el log del contenedor, con la orden exacta.
- [x] **El pool de dex contra MariaDB, medido y documentado** en vez de acotado.

Lo que destapó:

- **El pool que había que acotar no existía.** La tarea pedía `connMaxLifetime` o
  keepalive para conexiones ociosas que vivirían más de una hora a través de HAProxy, y el
  comentario de `be_mysql` justificaba el timeout de 1h con ellas. Medido: por defecto dex
  no deja ninguna (0 conexiones tras 30 peticiones), porque con MySQL fuerza
  `maxIdleConns` a 0. Y detrás, un fallo de upstream: **con MySQL, dex ignora
  `connMaxLifetime` y `maxOpenConns`**, que solo aplica a Postgres. Con `connMaxLifetime: 2`
  la conexión seguía viva a los 15 s. Queda en el TODO como candidato a llevarles.
- **orchestrator se traga la salida de sus hooks.** De tres variantes probadas con un
  failover real (stdout, stderr y `/proc/1/fd/2`), solo la última llega a `docker logs`.
  Con un `echo` normal la alarma habría existido en la configuración y en ningún sitio más.
- **El endpoint TOTP no tiene limitador.** Ahora se cuenta; el limitador quedó como lo
  más urgente de la sección 4 del TODO (cerrado en la sección 32). **Corrección:** aquí
  y en el CHANGELOG se dijo que un código erróneo devolvía 200 y que por eso la métrica
  HTTP no lo veía. Es falso: devuelve 401 (`TOTPVerify` escribe la cabecera), así que un
  ataque ya aparecía como 401 en `/mfa/totp`. Salió al escribir los tests del limitador,
  que esperaban 200 y recibieron 401.
- **Un replay de TOTP lo para la validación, no la escritura.** El sabotaje de la rama de
  replay dentro de la actualización de almacenamiento no hizo fallar el test: el replay
  secuencial lo rechaza antes `validateTOTPCode`, y esa rama solo atrapa dos envíos
  simultáneos. Queda escrito en el test, que no la ejercita.

### 32. 🔐 Límite de intentos para los códigos TOTP (2026-10-11)

- [x] **`mfaRateLimit`**, con el formato de `loginRateLimit` y apagado por defecto (decisión
      del usuario: mismo comportamiento que el de login). Encendido: 5 fallos cada 15
      minutos por usuario y autenticador, compartido en Valkey si lo hay; un acierto
      resetea; agotado, el código correcto también recibe 429 sin comprobarse. Rechazos en
      `dex_mfa_rate_limited_total`. Limitador propio, no el de login: compartir presupuesto
      dejaría que uno agotara el otro.
      Verificado en vivo con el binario local, conector `mock`, MFA y `attempts: 3`: tres
      códigos erróneos en tres logins nuevos dan 401, y el cuarto, con el código bueno
      calculado a partir del secreto en el sqlite, da 429; `dex_mfa_rate_limited_total` 1 y
      la línea `mfa rate limit exceeded` en el log. Control con el limitador apagado: el
      mismo código bueno entra (302 a la aplicación), así que el 429 era el limitador.
      Tests saboteados: sin la comprobación, sin el reset y con la clave por login.

Lo que destapó:

- **Una afirmación falsa del bloque anterior.** Se dijo que un TOTP erróneo devolvía 200 y
  que la métrica HTTP no lo veía; devuelve 401. Corregido en la sección 31 y en el
  CHANGELOG. Lo cazó un test que esperaba lo que se había afirmado.
- **La clave no lleva la IP, a propósito.** La del login sí (IP + usuario), para que un
  atacante no bloquee a todos desde una IP. Aquí quien adivina ya pasó la contraseña:
  con la IP en la clave, rotar de dirección daría presupuesto nuevo. El precio es que un
  atacante con la contraseña puede bloquear el TOTP de ese usuario durante 15 minutos.
  Tampoco lleva el ID del login: el test con la clave por login falla, porque abrir
  logins nuevos es gratis.
- **Sin `defaultMFAChain` no hay MFA.** Con un autenticador TOTP configurado pero sin
  cadena por defecto ni en el cliente, el primer intento de la prueba en vivo emitió el
  código sin pedir segundo factor. No es un fallo, pero sorprende: la configuración
  parece activar MFA y no lo hace.
- **Docker no estaba disponible**, así que la prueba en vivo se hizo con el binario y no
  contra `Ejemplos/dashboard`; el limitador es código del servidor y el panel no
  interviene.

### 33. 🔁 La recarga de configuración en la imagen Docker (2026-11-27)

- [x] **`ReloadConfig` vuelve a renderizar la plantilla.** El entrypoint pasaba la config
      por gomplate a un temporal en `/tmp` y hacía `exec` de dex sobre él; la recarga
      releía ese temporal, así que en la imagen nunca vio un cambio: el panel decía
      «Configuration reloaded.» y nada cambiaba. Ahora el entrypoint deja la ruta
      absoluta de la plantilla en `DEX_CONFIG_TEMPLATE`, y la recarga, si la encuentra,
      la renderiza de nuevo con gomplate (con el entorno del proceso, el mismo que al
      arrancar) en vez de leer el fichero. Sin la variable, como antes.
      Verificado contra `Ejemplos/dashboard` con la imagen reconstruida: dex arranca con
      `DEX_CONFIG_TEMPLATE=/etc/dex/config.yaml`; un cliente renombrado en el `dex.yaml`
      del host aparece tras «Recargar» en el panel; una plantilla rota (`{{ roto`) se
      rechaza con el error de gomplate y se conserva la configuración anterior. Tests
      saboteados: sin la rama de la plantilla, la recarga lee la copia; sin el `Setenv`,
      el entrypoint no exporta nada.

Lo que destapó:

- **`docker exec … env` no enseña el entorno de dex.** El entrypoint pone la variable
  en su propio proceso antes del `exec`, así que solo está en `/proc/1/environ`; un
  `docker exec` hereda el del contenedor y la ve vacía. Fácil de tomar por un fallo.
- **El error decía que fallaba la lectura del temporal** cuando fallaba el renderizado
  de la plantilla. Ahora el mensaje nombra la plantilla y trae la salida de gomplate.


### 34. 🔄 Merge de upstream, CI de vuelta y limpieza del TODO (2026-12-11/12)

- [x] **Merge de 14 commits de `upstream/master`** (4bd240ea): CSS versionado con caché
      inmutable, rutas de assets con issuer anidado, firmas RS384/RS512/ES384/ES512/ML-DSA,
      arreglos OAuth2 y Keystone. Conflicto solo en imports de `server/templates`.
      Verificado con `go test ./...` y contra `Ejemplos/dashboard` (caché por versión,
      logins de los tres usuarios, escritura real y rechazo de solo lectura).
- [x] **La portada del panel dice el acceso real** (c262d66a): antes «Read only» para
      todos. Comentarios, README del panel (ya en español) y tabla de rutas de
      `dashboard-administracion.md` (33 rutas, contrastadas con `main.go`) al día.
- [x] **CI**: `workflow_dispatch` en `ci.yaml`; acciones de Node 20 a Node 24
      (`setup-python` v7.1.0, `action-gh-release` v3.0.5, `action-cond` sustituida por
      shell); `actionlint` de 16 avisos a 0.
- [x] **Limpieza del TODO**: x/net de `api/v2` ya en v0.62.0; tokens de
      `Ejemplos/test-*.sh` sustituidos por variables (e267ec78) y credenciales rotadas el
      2026-11-29, SonarQube incluido (queda abierta la decisión de purgar la historia);
      estado git y divergencia con upstream resueltos por el merge.
- [x] **(2026-12-05)** Diff de `TODO.md`, plan de tareas y hallazgo movido desde
      vyos-build commiteados; corregida la atribución de las claves SSH demo (eran de
      `VyOS/vyos-automation`).

Lo que destapó:

- **GitHub Actions estuvo desactivado en el repo del 2026-10-14 al 2026-12-11** sin que
  nada avisara: `actions/permissions` decía `enabled: true` y un `workflow_dispatch`
  devolvía 422. La cuenta seguía ejecutando en otros repos. Ningún push de esos dos
  meses pasó CI; la primera ejecución tras arreglarlo (f2568fc9) salió verde entera.
- **`upstream/master` venía con un test roto**: `TestHomeAssetURLsUnderNestedIssuerPath`
  (#5265) se escribió antes de que #5226 añadiera `?v=`. Arreglado aquí; candidato en
  el TODO.
- **El test de Keystone de upstream pasaba aun sin su arreglo**: nuestro `getUser` ya
  devolvía error ante un no-200, así que el pánico que corrigen no existía en el fork.
- **El «BUG» de los puertos de actionlint era falso positivo**: con `ports[3306]` la CI
  ya resolvía los puertos y corría `TestMySQL`/`TestPostgres`. Se cambió a
  `ports['3306']` por forma, no por fallo. Un `Test` en verde no lo demostraba: los
  tests de base de datos se saltan si falta su configuración; hubo que mirar el log.
- **La documentación decía que faltaban los tokens con nombre en la API gRPC**, cuando
  `grpc.tokens` ya existe y dex registra `caller`. Corregido en el README del panel y en
  `dashboard-administracion.md`.
- **`gh` sin `-R rasty94/dex` consulta `dexidp/dex`**: las primeras ejecuciones de CI
  que aparecieron eran de upstream.

### 35. 🔑 El refresh de Keystone con un Keystone actual (2026-12-12)

- [x] **El token del usuario de servicio se pide con scope de sistema.** Con las
      políticas de serie de Keystone 2026.2, el token sin scope que pedía
      `getAdminToken` recibía `403` en `GET /v3/users/{id}` y sus grupos aunque la cuenta
      tuviera `reader` de sistema, que es lo que recomienda la documentación: cada
      `refresh_token` de un usuario de Keystone fallaba. Ahora pide
      `scope: {system: {all: true}}` y, ante un `401`, repite sin scope; con credencial
      de aplicación no pide scope. Verificado contra `Ejemplos/keystone`: los cuatro
      `TestRealKeystone*` pasan; con `dex-service` el token sale con scope a la primera,
      con una cuenta sin rol de sistema se ven el `401` y el `201` sin scope, y con una
      contraseña mala falla como antes. `TestRefresh_AdminTokenScope` saboteado tres
      veces (sin scope, sin marcha atrás, scope con credencial de aplicación): cada
      sabotaje lo detecta su caso.
- [x] **La documentación de TOTP en Keystone** decía `credential create … --blob
      '{"seed": …}'`; ahora da el secreto tal cual y la regla
      `--multi-factor-auth-rule password,totp`, como siembra `Ejemplos/keystone`.

Lo que destapó:

- **Keystone contesta igual a «sin rol de sistema» que a «contraseña mala»**: `401` con
  el mismo mensaje. No hay forma de saber si el scope se negó por falta de rol, así que
  la marcha atrás va con cualquier `401`; una contraseña mala cuesta una petición más.
- **Una cuenta sin rol de sistema también refresca si se lee a sí misma**: un usuario
  puede ver su propio registro con un token sin scope. Para probar la marcha atrás hay
  que mirar las peticiones en el log de Keystone, no solo si el refresh pasa.
- **En zsh, `set -- $var` no parte en palabras**: el primer intento de probar con otra
  cuenta mandó «ana ana-pass» como nombre de usuario, y el 401 parecía un fallo de la
  marcha atrás. El log de Keystone («Could not find user: ana ana-pass») lo aclaró.

### 36. 🧰 CI de Keystone real, sondas sin wget y guardas de secretos (2026-12-12)

- [x] **Job `Keystone (real)` en CI.** Construye y arranca `Ejemplos/keystone` en el
      runner (`docker compose up --build --wait`) y corre los cuatro `TestRealKeystone*`
      con `DEX_KEYSTONE_URL`; vuelca los logs si falla y lo tira siempre. Los servicios
      de Actions no se construyen desde un Dockerfile, de ahí los pasos. Reproducido en
      local con los cuatro en PASS y ninguno saltado.
- [x] **`docker-entrypoint healthcheck <url>`.** La variante distroless no tiene shell,
      wget ni curl. GET con 3 s de límite, 0 con 2xx y 1 en otro caso. Las sondas de
      `Ejemplos/dashboard`, de la plantilla de Ansible y de `despliegue-docker-tls.md` lo
      usan. Verificado en vivo: dex pasa a `healthy`, y la sonda devuelve 1 ante un 404,
      un puerto cerrado o la falta de URL. Tests saboteados.
- [x] **Los roles de Ansible rechazan los secretos de ejemplo.** `tasks/validate.yml` en
      dex, dex_dashboard, mariadb, valkey y orchestrator: fallan nombrando la variable
      (nunca su valor) si está vacía o lleva `cambiame`, y dex también si
      `dex_session_cookie_key` es la del ejemplo. Probado con el inventario `ejemplo`
      (falla), con valores reales (pasa), con uno vacío (falla) y con el inventario
      `local` del laboratorio (pasa). `ansible-lint` perfil production, 0 fallos.
- [x] **`writes_test.go` en el panel**: validación de `handleUserSave` sin llamar a dex,
      hash bcrypt verificable, puertas de escritura/CSRF/login reciente compuestas como
      en `main.go` comprobando que dex no recibe nada, y borrado de un segundo factor.
      Seis sabotajes (cinco del agente que lo escribió, uno de revisión), cada uno
      detectado por su caso.
- [x] **El ejemplo usa un token gRPC con nombre** (`grpc.tokens`, `name: dashboard`): el
      panel no necesitaba código, solo configuración. Verificado: una alta y una baja
      desde el panel dejan `caller=dashboard actor=admin@example.com` en el log.
- [x] **La cookie `Secure` del panel tras un proxy TLS: no es un problema.** `baseURL`
      es la URL pública y con ella se construye el `redirect_uri` del login; tras un
      proxy TLS tiene que ser `https://`, o el login falla a la vista. El aviso al
      arrancar que se proponía saltaría siempre en el ejemplo de Docker.

Lo que destapó:

- **La sonda de `despliegue-docker-tls.md` nunca funcionó**: probaba
  `localhost:5556/healthz`, y con issuer `/dex` las rutas web cuelgan de `/dex/`; en
  vivo da 404. `/healthz` sin prefijo solo está en el listener de telemetría (5558).
- **Un `HEALTHCHECK` en el Dockerfile habría sido un error**: la misma imagen corre dex
  y el panel, con puertos distintos; uno de los dos saldría siempre `unhealthy`.
- **`dex_session_cookie_key` tiene un valor de ejemplo sin `cambiame`**, así que una
  búsqueda de esa palabra no lo caza; se compara con su literal.
- **`mariadb_allow_no_password` y `valkey_allow_no_password` ahora solo eximen del
  valor vacío**, no de los de ejemplo: un converge desechable tampoco debe desplegar
  los valores públicos.

### 37. 🧭 El panel bajo una ruta y esperando a Valkey (2026-12-12)

- [x] **El panel se sirve bajo el path de `baseURL`.** Con
      `https://sso.interno/dex-dashboard` antes recibía `/dex-dashboard/callback`, caía en
      su catch-all y entraba en un bucle de logins hasta el limitador. Ahora las rutas se
      montan con `http.StripPrefix` bajo el prefijo, los 46 enlaces y acciones de las
      plantillas pasan por `{{ path … }}`, y las redirecciones y el `next` del login lo
      llevan; `/healthz` y `/readyz` responden también en la raíz para las sondas. Sin
      path, todo igual que antes. Un prefijo con caracteres que no admite un patrón de
      `ServeMux` se rechaza al validar la configuración. Verificado en
      `Ejemplos/dashboard` con `baseURL` `…/admin`: el login vuelve a la página pedida en
      tres saltos, ninguna de nueve páginas tiene un enlace fuera de `/admin/`, una alta y
      una baja con CSRF y el logout se quedan dentro. Las 32 rutas conservan su
      envoltorio (comparado contra el `main.go` anterior). Tests saboteados.
- [x] **El panel espera a Valkey al arrancar**: 12 intentos cada 5 s, como con dex, con
      un límite por intento para que una dirección que descarta paquetes no lo bloquee
      en el timeout del sistema. Una configuración inválida falla al momento.
      Verificado en vivo: con Valkey parado el panel sigue vivo, con 0 reinicios del
      contenedor y un aviso por intento; al arrancar Valkey, `/readyz` da 200.
- [x] **`getPagination` del conector de GitHub**: confirmado que sigue la cabecera `Link`
      sin mirar el host, de riesgo bajo; queda como candidato para upstream en el TODO.

Lo que destapó:

- **Con Valkey parado, Docker no resuelve ni su nombre** (`no such host`), no es un
  rechazo de conexión; también se reintenta, porque solo los errores de validación de
  la configuración se dan por definitivos.
- **El `next` del login es la puerta de una redirección abierta**: con prefijo, solo se
  aceptan rutas bajo `prefijo/`; `//evil`, `/\evil` y `https://evil` siguen fuera.
- **El traslado de la tabla de rutas a `newRoutes` era el cambio más arriesgado**: se
  comprobó que cada una de las 32 rutas conserva exactamente su envoltorio
  (`write`, `form`, `destructive`, `requireAdmin`).

### 38. 📦 Notas de release, argument_specs y la rama vieja (2026-12-12)

- [x] **Las releases salen con notas.** `release.yaml` saca la sección de la versión de
      `CHANGELOG.md` con `.github/scripts/changelog-section.sh` y la pasa como cuerpo;
      si falta o está vacía, la release no se publica. La cabecera se compara como
      prefijo literal, así que `2x4x0` no casa con `2.4.0`.
- [x] **`meta/argument_specs.yml` en los ocho roles.** Ansible valida los tipos al
      entrar en cada rol. Verificado con la validación real de `site.yml` (no una
      reproducción) sobre los inventarios `ejemplo` y `local`: los ocho roles pasan, y
      `mariadb_port=tres` falla con error de tipo.
- [x] **El hook `fqcn-en-playbooks` revisa `import_role` e `include_role`**, en bloque
      y en línea, y rechaza las formas que no sabe leer en vez de dejarlas pasar.
- [x] **Rama `master-pre-upstream-sync` revisada y borrada en local.** De sus 87
      commits, lo que falta en `master` queda en el TODO; la rama sigue en `origin` y
      en la etiqueta `pre-upstream-sync-2026-09-02`.

Lo que destapó:

- **`type: str` en un argument_spec acepta cualquier cosa**: Ansible convierte una lista
  o un diccionario a texto sin quejarse. Solo `int`, `bool`, `list` y `dict` rechazan
  valores malos, así que los specs protegen sobre todo puertos, banderas y listas.
- **Ejecutar `ansible-playbook` desde `ansible/` no carga el `ansible.cfg` del repo** y
  resuelve `rasty94.dex` contra una copia vieja instalada en `~/.ansible` (2.2.0, sin
  specs): la primera comprobación pasó sin validar nada. Hay que lanzarlo desde la
  raíz.
- **`fork-v2.3.0` nunca se publicó**: la entrada del CHANGELOG y la versión estaban,
  pero no el tag; las referencias del inventario de ejemplo apuntaban a una imagen que
  no existía.
---

## 🎁 Heredado del re-port, ya encendido

> Lo que upstream construyó desde la divergencia y el re-port trajo apagado tras
> feature flags. Encenderlo era una decisión, no trabajo: aquí está tomada, medida y
> expuesta en el panel. La numeración es la que tenían estas secciones en el TODO.

### 0. 🔑 Sesiones de navegador (`sessions_enabled`)

Medido antes de encenderlo. Lo que enciende el flag:

- Cookie de sesión (`dex_session`, 24 h absolutas y 1 h de inactividad por defecto).
- Se salta la **pantalla de selección de conector** cuando hay sesión válida y el cliente
  no pide `prompt=select_account`. Sigue autenticando contra el conector: no es un
  inicio de sesión silencioso.
- Páginas nuevas, ya traducidas a los cinco idiomas durante el re-port y hasta entonces
  inertes: la de sesión (`/`), la de logout y la casilla de *remember me*.
- Claim `sid`, back-channel logout y revocación con alcance de sesión.
- **Es requisito duro del MFA nativo**: dex se niega a arrancar con autenticadores
  configurados y el flag apagado. No son dos decisiones, es una.

Riesgo acotado: el **SSO entre clientes es opt-in**, `ssoSharedWithDefault` viene en
`none`, así que encenderlo no empieza a compartir sesiones entre aplicaciones por su
cuenta. El back-channel logout solo dispara para clientes con `backchannelLogoutURI`.

- [x] **Probado en `Ejemplos/dashboard`**, que queda con el flag encendido. Verificado
      sobre el despliegue: cookie `dex_session` con `HttpOnly`, casilla de *recordarme*
      marcada por defecto, página de sesión en `/dex` mostrando conector, hora de inicio,
      caducidad por inactividad, IP, grupos y navegador —toda en español, con las claves
      que se tradujeron durante el re-port y que hasta ahora no se veían— y página de
      logout que termina la sesión de verdad: después queda «Sin sesión iniciada» y la
      siguiente petición de auth vuelve a la lista de conectores.
- [x] **Medido el radio de impacto, y es pequeño.** Con una sesión viva, una petición de
      otro cliente **se salta la pantalla de selección de conector** y va directa al
      conector — pero **sigue pidiendo la contraseña**. No hay inicio de sesión silencioso
      entre clientes mientras `ssoSharedWith` esté en `none`, que es el valor por defecto.
      Es decir: encender el flag ahorra un clic y añade páginas nuevas, no cambia quién
      puede entrar dónde.
- [x] **Encendidas por defecto en la imagen.** `DEX_SESSIONS_ENABLED=true` va en el
      `Dockerfile`, no en el binario: upstream sigue con su valor por defecto y quien
      quiera el comportamiento de antes pone la variable a `false`. `config.docker.yaml`
      renderiza el bloque `sessions:` con la misma variable y parseada igual —dex se
      niega a arrancar con el bloque puesto y el flag apagado, así que no pueden ir por
      separado—. Comprobado sobre la imagen en cinco configuraciones.
      Un aviso: poner la variable a **cadena vacía** no es lo mismo que a `false`.
      gomplate la trata como no definida y renderiza el bloque; el flag la trata como
      apagada. Dex falla al arrancar diciendo exactamente qué poner, así que se queda así.
- [x] **La clave de cifrado no se puede repartir, así que se avisa.** No hay clave que
      pueda venir en una imagen pública, y generar una al arrancar cerraría la sesión de
      todo el mundo en cada reinicio y no valdría con réplicas. Se cablea
      `DEX_SESSIONS_COOKIE_ENCRYPTION_KEY` y dex **avisa al arrancar** cuando no hay
      clave, diciendo qué se gana con ella y qué no.
      De paso, corregido lo que dábamos por hecho: sin clave la cookie **no va firmada**,
      va en base64 en claro. Y sellarla no impide reutilizar una cookie robada —cifrada o
      no, la cookie *es* la credencial—: lo que evita es que quien la lea o la registre en
      un log vea el id de sesión que lleva dentro.

### 0.1 🗂️ API de sesiones e identidades (`api_sessions_identities_crud`)

- [x] **Expuesta en el panel, lo principal.** La vista de Sesiones muestra ahora, en
      secciones separadas: la identidad del usuario (correo, grupos, último acceso,
      segundos factores y **si la cuenta está bloqueada**), sus consentimientos con la
      acción de retirarlos por cliente, sus navegadores con sesión, y los refresh tokens
      de siempre. Navegadores y tokens van aparte a propósito: cerrar una sesión revoca
      los tokens que salieron de ella, revocar un token no cierra la sesión. Acciones:
      cerrar un navegador, cerrarlos todos, y **cerrar todos los de un conector** desde la
      página de Conectores, para retirar un proveedor de identidad.
      Hizo falta exportar `tokens.ParseSubject`: las sesiones se buscan por el par
      `(userID, connectorID)` y `server/internal` no es importable desde `cmd/`.
- [x] **Purga RGPD de una identidad**, con inventario en la confirmación. Cuenta lo que
      va a desaparecer y nombra aparte la consecuencia que el título de la acción no
      sugiere: el almacén de contraseñas está indexado **por correo, sin conector**, así
      que purgar una identidad borra también la cuenta local con ese mismo correo.
- [x] **La purga ya no deja el trabajo a medias.** La cascada recorre varios almacenes sin
      transacción entre ellos, así que `server/apiserver` comprueba primero el único paso
      que falla por un motivo predecible —una contraseña del fichero de configuración, que
      la API no puede borrar— y se niega sin destruir nada. Antes se enteraba al llegar a
      ella, con las sesiones ya cerradas y los tokens revocados.
      Hizo falta exponer `IsStaticPassword` en el envoltorio de almacenamiento estático:
      la pregunta «¿esto se puede borrar?» no se podía hacer sin intentarlo. Es una
      aserción de interfaz en el apiserver, no parte de `storage.Storage`: solo la purga
      necesita preguntarlo, y solo para negarse.
      **La trampa**: los tres envoltorios estáticos incrustan `Storage` como *interfaz*,
      así que no se promocionan métodos entre ellos. La primera versión solo funcionaba si
      el de contraseñas quedaba el más externo —en `serve.go` no lo es— y pasó el test
      mientras no hacía nada en el despliegue. Lo destapó probarlo de verdad. Ahora la
      pregunta se reenvía hacia dentro y el test apila los envoltorios como `serve.go`.
      El test falla por lo que importa —la sesión sigue viva— antes que por el texto.
      **Llevado a upstream**: [dexidp/dex#5000](https://github.com/dexidp/dex/pull/5000),
      portado a la forma que tiene allí `storage/static.go` —receptores por valor, sin
      recarga dinámica— y con `NewAPI` de seis argumentos. Sus tests pasan sobre su árbol.
- [x] **«He perdido el móvil»: quitar un segundo factor desde el panel.** Los factores
      registrados tienen ahora su propia sección con una fila por autenticador y un botón
      que llama a `DeleteMFASecret`; el siguiente login ofrece darse de alta otra vez con
      un secreto nuevo. Exige login reciente, como el resto de lo destructivo, porque
      quitar el último deja la cuenta con la contraseña sola.
      Verificado de punta a punta contra el despliegue de ejemplo: alta de TOTP, retirada
      desde el panel, secreto fuera del almacén y alta nueva con otro secreto en el
      siguiente login.

### 4. 🔐 Autenticación avanzada — el MFA nativo junto al de Keystone

> WebAuthn y TOTP nativos llegaron hechos con el re-port. Lo que había que resolver
> era cómo conviven con un conector que impone su propio segundo factor.

- [x] **Convivencia del MFA nativo con el de Keystone: resuelta por configuración.**
      No hacía falta mecanismo nuevo — `chainForClient` ya resuelve la cadena mirando el
      conector y cada autenticador acepta `connectorTypes`. La trampa es que
      **`connectorTypes` vacío significa *todos* los conectores**, así que el valor por
      defecto es el peligroso. Dex avisa ahora al arrancar cuando un autenticador alcanza
      un conector que ya impone su propio segundo factor, y solo si ese conector existe
      en el despliegue.

---

## 📋 Resumen de Estado

| Área                                        | Estado | Notas                                     |
| ------------------------------------------- | :----: | ----------------------------------------- |
| `.gitignore`                                |   ✅   | -                                         |
| `.dockerignore`                             |   ✅   | Limpiado (dex_mod, Oasix eliminados)      |
| Imagen Docker GHCR                          |   ✅   | `ghcr.io/rasty94/dex:latest` publicada    |
| Templates HTML (UI)                         |   ✅   | Actualizados con TOTP y i18n              |
| CSS y themes                                |   ✅   | Estilos dark/light limpios                |
| i18n (EN + ES)                              |   ✅   | `server/i18n.go`, wired en templates      |
| Keystone TOTP/MFA                           |   ✅   | `ErrTOTPRequired`, flujo 2 pasos          |
| Keystone `TokenIdentity`                    |   ✅   | Self-validation de tokens                 |
| Keystone `UserIDKey` (email/username)       |   ✅   | UUID SHA1 derivado                        |
| Refactor `CallbackConnector`                |   ✅   | Todos los connectors actualizados         |
| Tests Keystone (`key_test`, `validate`)     |   ✅   | Añadidos                                  |
| Documentación Keystone/permisos             |   ✅   | En `documentacion/`                       |
| Dependabot                                  |   ✅   | Go + Docker + Actions configurado         |
| CI/CD automático GHCR (`ghcr-publish.yaml`) |   ✅   | multi-arch amd64+arm64, semver + SHA tags |
| Strings TOTP hardcoded en templates         |   ✅   | Traducidos vía i18n (5 idiomas)           |
| i18n ampliado (FR, DE, PT)                  |   ✅   | 5 idiomas: EN, ES, FR, DE, PT             |
| Iconos SVG en `login.html`                  |   ✅   | 12 connectors con icono SVG               |
| Tests TOTP unitarios con mocks              |   ✅   | En `keystone_test.go`                     |
| CHANGELOG.md                                |   ✅   | Historial completo desde upstream         |
| README.md actualizado                       |   ✅   | Fork badges, mejoras, Keystone beta       |
| `keystone_connector.md` ampliado            |   ✅   | TOTP, TokenIdentity, permisos, comandos   |
| Guía despliegue TLS                         |   ✅   | `despliegue-docker-tls.md`                |
| Tematización por `client_id`                |   ✅   | `frontend.clientThemes`, logo + color     |
| MFA Trust (dispositivo de confianza)        |   ✅   | `mfaTrust`, limitado al TTL de Keystone   |
| Tests en CI                                 |   ✅   | Job `test` (`go test -race ./...`)        |
| Rate limiting de login                      |   ✅   | `loginRateLimit`, compartible con Valkey  |
| Fixes de seguridad del bloque A             |   ✅   | device callback, timing, open redirect    |
| Dependencias criptográficas al día          |   ✅   | x/crypto, x/net, go-jose, SAML            |
| Gate de lint real en CI                     |   ✅   | fuera el `continue-on-error`              |
| `sub` en formato de upstream                |   ✅   | ⚠️ incompatible, ver `CHANGELOG`          |
| Contraseña fuera del paso TOTP              |   ✅   | el receipt basta, campo oculto eliminado  |
| Re-port sobre upstream                      |   ✅   | cerrado, es ya la línea principal          |
| i18n sobre el marcado de upstream           |   ✅   | 66 claves × 5 idiomas, respaldo al inglés  |
| Tokens con nombre en la API gRPC            |   ✅   | `grpc.tokens`, `caller` en la auditoría    |
| Cookie de dispositivo de confianza cifrada  |   ✅   | ⚠️ AES-GCM, clave obligatoria; `CHANGELOG` |
| Panel y cadena Docker sobre upstream        |   ✅   | verificado construyendo la imagen          |
| Panel de administración                     |   ✅   | `cmd/dex-dashboard`, 4 fases entregadas   |
| Auditoría con nombre en la API gRPC         |   ✅   | cabecera `x-dex-actor` registrada por dex |
| Sesiones de navegador                       |   ✅   | encendidas en la imagen, aviso sin clave  |
| API de sesiones e identidades               |   ✅   | expuesta en el panel: identidad, factores |
| Purga RGPD atómica                          |   ✅   | se niega antes de romper nada             |
| MFA nativo junto al de Keystone             |   ✅   | por `connectorTypes`, con aviso al arrancar |
| Estado compartido entre réplicas (Valkey)   |   ✅   | opcional, `valkey.address`, verificado en vivo |
