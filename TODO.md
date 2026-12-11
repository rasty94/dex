# TODO — Dex Fork (rasty94/dex)

> Solo trabajo pendiente. Lo ya entregado vive en [DONE.md](DONE.md), incluida la
> tabla de estado y la sincronización con upstream, cerrada por completo: el re-port
> sobre el layout nuevo es ya la línea principal del fork, publicada como `fork-v2.0.0`.
>
> Lo que el re-port trajo apagado tras feature flags —sesiones de navegador, API de
> sesiones e identidades, MFA nativo— está decidido y encendido; también en
> [DONE.md](DONE.md).
>
> Última actualización: 2026-12-11
> Imagen Docker: `ghcr.io/rasty94/dex:latest`
> Repositorio: <https://github.com/rasty94/dex>

---

## ⏳ En manos de otros

> Lo enviado a upstream. Nada de esto bloquea al fork: el arreglo ya está aquí. La
> política sigue siendo no contribuir al repo público; esta es una excepción decidida
> caso por caso. #4986, la otra, se cerró sin entrar (ver el bloque G en [DONE.md](DONE.md)).

- [ ] **[dexidp/dex#5000](https://github.com/dexidp/dex/pull/5000) — la purga RGPD que se
      quedaba a medias.** El fallo destruye datos y luego no se puede terminar desde su
      API, que es lo que justificó la excepción. Portado a la forma que `storage/static.go`
      tiene allí —receptores por valor, sin recarga dinámica— y con `NewAPI` de seis
      argumentos; sus tests pasan sobre su árbol. DCO ✅, Snyk ✅, sin conflictos.
      Abierta el 2026-09-03, esperando revisión. Recordada el 2026-11-28: sigue sin
      conflictos sobre `2c8caf40` y sus tests pasan en el árbol fusionado.

---

## 🚀 Futuras Mejoras (Propuestas)

### 1. 📊 Telemetría

- [ ] Trazabilidad distribuida (OpenTelemetry) para peticiones hacia OpenStack.
### 2. 🚀 Rendimiento y Alta Disponibilidad (HA)

> **El estado compartido entre réplicas está entregado** — Valkey opcional
> (`valkey.address`), contadores del rate limiter y caché de tokens de Keystone
> incluidos. Lo hecho está en [DONE.md](DONE.md). Aquí queda solo lo que no entró.

- [ ] Caché en cliente de `valkey-go`: hoy está desactivada a propósito
      (`DisableCache: true` en `pkg/valkey/valkey.go`) porque miniredis, usado en
      los tests, no implementa la invalidación asistida por servidor que necesita.
      Activarla evitaría un viaje de red por cada lectura de caché compartida, a
      costa de esa dependencia con los tests.
- [ ] **Un primario de MariaDB que reinicia vuelve en solo lectura, y nada lo
      repone solo.** `read_only=ON` en el arranque es de fichero, no un estado que
      orchestrator recuerde: tras un `docker start` o un reinicio del primario,
      ningún nodo queda escribible. Orchestrator no tiene ninguna política para un
      master read-only —`set-writeable` es una orden manual de su CLI/API,
      comprobado contra el binario, `orchestrator -c help` y 30 s de sondeo en
      vivo—, y el rol tampoco lo repone porque no promueve sobre datos existentes,
      por diseño. No se arregla en esta fase porque automatizarlo mal —reponer
      `read_only=OFF` sin saber si hubo bifurcación— es justo el riesgo que la
      spec de la fase 4 (§4.3) decide no correr: seguridad antes que
      disponibilidad. Paso del operador, con la orden exacta, en
      [despliegue-ansible.md](documentacion/despliegue-ansible.md#lo-que-el-operador-tiene-que-hacer-a-mano).
- [ ] **El primario viejo de MariaDB que vuelve tras un failover queda
      huérfano.** Sin `read_only=OFF` (punto de arriba) y sin replicar:
      orchestrator no lo reengancha, y el rol tampoco porque no clona sobre datos
      existentes. Observado cinco veces durante las pruebas de la fase 4. Paso del
      operador: `gtid_slave_pos` + `CHANGE MASTER` si no divergió del nuevo
      primario; `mariadb-dump`/`mariabackup` si sí.
- [ ] **`ignore_unreachable` de la detección de estado (`replicacion.yml`) no
      tiene una prueba real con un nodo UNREACHABLE de verdad.** Lo que se probó
      en la tanda de arreglos es un contenedor parado en la misma máquina
      (`docker stop`), que el módulo `docker_container_exec` trata como un fallo
      sin `rc` — mismo resultado práctico para `mariadb_escribibles`, pero no es
      lo mismo que una máquina inalcanzable por red (SSH/conexión caída de
      verdad), que es el caso que `ignore_unreachable: true` existe para cubrir.
      Ligado: desplegar un cambio de plantilla con la réplica caída o muda deja
      el primario en solo lectura sin que orchestrator ni una segunda pasada del
      playbook lo reparen solos — paso A de
      [despliegue-ansible.md](documentacion/despliegue-ansible.md#lo-que-el-operador-tiene-que-hacer-a-mano).
- [ ] **Con MySQL/MariaDB, dex ignora `maxOpenConns` y `connMaxLifetime`.** Solo el
      camino de Postgres de `storage/sql/config.go` los aplica; el de MySQL fija
      `maxIdleConns` y nada más, sin avisar. Medido: `connMaxLifetime: 2` deja la
      conexión viva a los 15 s. Hoy no hace daño —por defecto `maxIdleConns` vale 0 y no
      queda ninguna conexión ociosa, medido—, pero quien ajuste el pool para MariaDB no
      consigue lo que pide. Es código de upstream: candidato a llevárselo antes que a
      parchearlo aquí.

### 3. ☁️ Ecosistema Cloud Native e Integraciones

- [ ] Provider para HashiCorp Vault: Leer el `adminPassword` y los app-credentials nativamente de Vault sin exponerlos en el `config.yaml`.
- [ ] Helm Chart u Operator Kubernetes Mejorado: Adaptar configuraciones del Fork directamente en los values nativos del chart oficial de la comunidad.
- [ ] **El panel no sabe servirse bajo un prefijo.** Registra todas sus rutas en la
      raíz ([main.go:74](cmd/dex-dashboard/main.go#L74) y siguientes) y `baseURL` solo
      construye el `redirect_uri` de OIDC
      ([auth.go:190](cmd/dex-dashboard/auth.go#L190)). Publicado bajo
      `https://sso.interno/dex-dashboard` recibe `/dex-dashboard/callback`, cae en su
      catch-all `"/"`, arranca un login, dex devuelve al callback y vuelta: **bucle
      infinito de redirecciones**, del que solo lo saca el limitador de intentos —11
      por login, medido—. La fase 3 lo esquivó dándole un nombre propio y repartiendo
      por `Host`, que funciona y cuesta un nombre DNS más y un certificado que cubra
      los dos. Cerrarlo de verdad es registrar las rutas bajo la ruta del `baseURL` y
      que cada redirección y cada enlace de plantilla la lleven. Lo que destapó
      probarlo: quitar el prefijo en el balanceador arregla la **entrada** y no la
      salida — el callback completa y el panel redirige a `/`, sin prefijo.
- [ ] **Que el panel reintente cuando Valkey no está al arrancar.** La sonda de
      disponibilidad ya existe (`/readyz`, ver [DONE.md](DONE.md), sección 31), pero si
      Valkey no responde al **arrancar**, el panel sale con error en vez de esperar, como sí
      espera a dex (`newAuthenticatorWithRetry`). Hoy lo levanta el `restart` del contenedor.
- [ ] **El camino `ent` con MariaDB queda fuera y no soportado**: el feature flag
      `DEX_ENT_ENABLED` (apagado por defecto) usa `atlas`, que hace sondeo de
      versión, y MariaDB devuelve una cadena compuesta
      (`5.5.5-10.11.2-MariaDB`) que atlas no interpreta como MySQL.
- [ ] **`meta/argument_specs.yml` por rol de la colección `rasty94.dex`.** Es la
      documentación formal de cada variable y da validación en tiempo de
      ejecución; hoy esa documentación vive en los comentarios de
      `defaults/main.yml` de cada rol, que es donde quien edita la variable la
      lee. Quedó fuera de la fase 5 a propósito: son ocho roles y decenas de
      variables, y ninguna de ellas cambia por empaquetar.
- [ ] **CI no renderiza el inventario de ejemplo de la colección, solo hace
      `--syntax-check`.** `--syntax-check` comprueba estructura, YAML y que
      cada rol y el playbook resuelvan por FQCN en la colección instalada; no
      renderiza ninguna plantilla, así que un `bind_address` o un `server`
      mal escritos no los cazaría. Se quedó fuera de CI (tarea 4, paso 6) por
      lo que la propia tarea demostró al intentarlo: `--check --diff` con
      `community.docker.docker_compose_v2` no es un modo de comprobación de
      verdad para ese módulo — el intento real levantó dos contenedores
      `mariadb`/`mariadb-probe` de verdad, con los nombres por defecto del
      rol, en vez de simularlos. Hace falta un entorno donde
      `docker_compose_v2` no arranque nada bajo `--check` antes de meter este
      render en un runner de GitHub Actions.
- [ ] **El hook `fqcn-en-playbooks` de `pre-commit` no cubre `import_role` ni
      `include_role` dentro de `tasks:`.** Solo entiende `roles: [a, b]` en
      una línea; un `- role: x` bajo un `roles:` en bloque ya falla (la
      forma en bloque entera está prohibida, no se llega a mirar la lista),
      así que el hueco real son esos dos módulos. Otro hueco real: `roles: [`
      con el `]` en la línea siguiente pasa en silencio (el awk solo mira el
      contenido entre corchetes de la misma línea). Hoy no hace falta más:
      `ansible/playbooks/site.yml` es el único playbook de la colección y no
      usa ninguno de los dos.

### 4. 🔐 Autenticación Avanzada (Beyond TOTP)

> **Reescrita tras el re-port.** WebAuthn ya no hay que construirlo: upstream trae
> `server/mfa` con TOTP nativo (con protección contra reutilización del código) y
> WebAuthn completo, más sus RPC de gestión. Su convivencia con el segundo factor de
> Keystone está resuelta y en [DONE.md](DONE.md). Queda lo que sí es trabajo nuevo.

- [ ] **🔴 El refresh de Keystone falla contra un Keystone actual.** `getAdminToken` pide
      el token del usuario de servicio **sin scope**, y con las políticas de serie de
      2026.2 (RBAC con scope) un token sin scope recibe 403 en `GET /v3/users/{id}`,
      `…/groups` y `/role_assignments`, aunque el usuario tenga `reader` de sistema, que
      es justo lo que recomienda nuestra documentación. Pedido con scope de sistema, las
      tres dan 200. El login y `TokenIdentity` no se ven afectados: usan el token del
      propio usuario. En la práctica, con un Keystone moderno cada `refresh_token` de un
      usuario de Keystone falla y la aplicación lo echa al caducar el access token. Lo
      destapó `Ejemplos/keystone`; el test `TestRealKeystoneRefresh` falla hoy por eso.
      Arreglo probable: pedir scope de sistema y, si Keystone lo rechaza (despliegues
      antiguos donde el admin solo tiene rol de proyecto), volver al token sin scope.
- [ ] **La documentación de TOTP en Keystone está mal.** `keystone_connector.md` dice
      que basta con `openstack credential create <user> totp --blob '{"seed": …}'`. En
      Keystone real la credencial lleva el secreto tal cual (`--type totp <usuario>
      <secreto>`), y además hacen falta `--enable-multi-factor-auth` y una regla
      `--multi-factor-auth-rule password,totp` en el usuario; sin la regla no hay
      receipt y el segundo factor no se pide. Comprobado en `Ejemplos/keystone`.
- [ ] **Llevar `Ejemplos/keystone` al CI.** El servicio que había,
      `openio/openstack-keystone:rocky` (2018), no lo usaba ningún test desde el re-port
      del 2026-08-26 y se quitó al crear el ejemplo: seguía exportando `DEX_KEYSTONE_URL`,
      y con él los tests nuevos habrían corrido contra un Keystone sin sus usuarios. Un
      servicio de Actions no se puede construir desde un Dockerfile, así que hay que
      construir la imagen y arrancarla en un paso del job (o publicarla en GHCR). Y
      `TestRealKeystoneRefresh` falla hasta que se arregle el refresh de arriba.
- [ ] **Passkeys sin contraseña para Keystone.** Esto sí es trabajo nuevo: WebAuthn de
      upstream es un segundo factor, no un primer factor, así que el login sin contraseña
      contra Keystone sigue sin base.
- [ ] **Políticas Condicionales: bloquear el login por rol o dominio de OpenStack antes
      de emitir los claims.** Lo que trae upstream es menos de lo que parece y también más:
      `pkg/cel` compila y evalúa expresiones, con `IdentityFromConnector`,
      `RequestFromContext` y `EvalBool` ya escritos —justo las piezas de esto— pero **no lo
      importa nadie**: `go mod why cel-go` responde que el módulo principal no lo necesita,
      y en el árbol de upstream tampoco hay un solo consumidor. Publicaron el evaluador
      antes que su punto de enganche. Así que el trabajo no es escribir políticas: es el
      campo de configuración y la llamada después de que el conector devuelva la identidad.
      El evaluador sale gratis; conviene mirar antes si upstream va a poner ahí su propio
      enganche, para no divergir en el mismo sitio.

### 6. 🎛️ Dashboard de administración

> **Las cuatro fases están entregadas**, más un bloque de endurecimiento de seguridad
> (re-autenticación, caducidad por inactividad, `__Host-`, límite de login), esqueletos de
> conector, revocación masiva de sesiones, exportación de configuración y vista de discovery.
> Lo hecho, con sus decisiones de diseño, está en
> [DONE.md](DONE.md); cómo funciona, en
> [documentacion/dashboard-administracion.md](documentacion/dashboard-administracion.md).
> Aquí queda solo lo pendiente.

- [ ] **El listado de clientes no enseña los campos nuevos.** Para saber qué clientes
      tienen back-channel logout o SSO compartido hay que abrirlos uno a uno. Una columna
      o un distintivo en la tabla, cuando estorbe de verdad.
- [ ] **`ResetMFA` y `DeleteWebAuthnCredential` no se han expuesto.** El panel ya quita un
      segundo factor; el primero de estos es recorrer la lista de autenticadores, que en la
      práctica son uno o dos, y el segundo solo importa cuando alguien tiene varias llaves
      bajo el mismo autenticador y pierde una — hoy se van todas con él.
- [ ] **Enseñar al panel los tokens con nombre.** Dex ya los acepta (`grpc.tokens`, con
      `caller` en la auditoría), pero el panel manda un único token y no sabe de nombres.
      Lo entregado está en [DONE.md](DONE.md).
- [ ] **Visor de intentos de login fallidos.** No se puede hacer con la API actual: dex los
      escribe en su log y no hay forma de consultarlos. Necesita un recolector de logs, no una
      vista más. La de Status ya dice *cuántos*; falta el *quién* y el *cuándo*.
- [ ] **Paginación en los listados.** Ya hay filtro por texto en clientes, conectores y
      usuarios, que resuelve el caso de «encontrar uno». Con miles de filas haría falta además
      paginar, y eso sí necesita que la API de dex lo soporte: hoy `ListClients` devuelve todo.
- [ ] **htmx.** El panel no sirve JavaScript y la CSP está en `default-src 'none'`. Entra
      cuando alguna pantalla gane algo real con actualización parcial, no antes.
- [ ] **Cerrar una sesión de administrador concreta desde el panel.** Quitarle los
      permisos a alguien ya funciona sin esperar a que caduque —el permiso se recalcula
      en cada petición, ver [DONE.md](DONE.md)—, pero eso resuelve la baja, no la cookie
      robada: para terminar *una* sesión sin tocar la configuración sigue habiendo que
      borrar la clave a mano en Valkey. Falta la lista de sesiones abiertas del propio
      panel y un botón por fila.

### 7. 🧭 API gRPC — lo que dejó abierto la revisión

> La revisión está hecha: las convenciones, en
> [documentacion/api-grpc-convenciones.md](documentacion/api-grpc-convenciones.md), y
> los códigos de error, entregados (ver [DONE.md](DONE.md), sección 29). Aquí queda lo
> que no se aplicó, porque tocaría ficheros de upstream o porque no corría prisa.

- [ ] **La API no valida las listas de clientes.** `CreateClient`/`UpdateClient` guardan
      URIs de redirección vacías, mal formadas o repetidas; solo el formulario del panel
      lo impide, y quien tenga el token se lo salta. Arreglarlo es tocar `clients.go`, que
      es de upstream: candidato a llevárselo antes que a parchearlo aquí.
- [ ] **Normalización desigual.** Upstream normaliza los grupos de contraseña (ordena,
      quita duplicados, rechaza vacíos) y nada más: ni las listas de cliente ni los
      scopes de conector. El mismo razonamiento que el punto anterior.

## Mejoras propuestas (análisis 2026-11-28)
> Solo puntos nuevos, no repetidos de las secciones anteriores ni de DONE.md.

### Alta
- [ ] **El rol `dex`/`mariadb`/`valkey` acepta los valores de ejemplo.** `ansible/inventories/ejemplo/group_vars/all.yml:10-41` trae `cambiame-sin-simbolo-dolar`, `cambiame-igual`, `cambiame-tambien` y ningún rol comprueba que se hayan cambiado (`grep cambiame ansible/roles` = 0). Añadir un `ansible.builtin.assert` en `tasks/main.yml` de cada rol que falle si la contraseña contiene `cambiame` o es vacía, y enseñar `ansible-vault` en el README del inventario.
- [ ] **La imagen Docker no tiene `HEALTHCHECK`** (`Dockerfile`, etapa final con `USER dex:dex`, línea ~91). Dex expone `/healthz`; el dashboard, `/readyz` (hay `readyz_test.go`). Al ser distroless no hay curl: añadir un subcomando `docker-entrypoint healthcheck` o documentar el probe en los compose.

### Media
- [ ] **Tests de `cmd/dex-dashboard/writes.go` (951 líneas, el fichero que más escribe estado) solo existen de rebote** en `auth_test.go`/`handlers_test.go`; no hay `writes_test.go`, `export_test.go` ni `dex_test.go` (357 y 133 líneas). Cubrir: validación de formularios, rechazo sin CSRF/rol de escritura y el export.
- [ ] **El dashboard solo marca la cookie `Secure` si `BaseURL` empieza por `https://`** (`auth.go:195`). Tras un proxy TLS que reescriba el host el flag se pierde en silencio; avisar en el arranque si `Listen` no es loopback y `BaseURL` es http, o añadir opción `cookie_secure`.
- [ ] **El job `ansible` de `ci.yaml:204` solo hace lint.** Añadir Molecule/`--check` con contenedor para al menos `valkey` e `internal_ca`, que son los que cambian más y hoy dependen de pruebas manuales (`.converge/`).
- [ ] **`references/dex 2` (182 MB) y `graphify-out` (196 MB) están en el árbol de trabajo** (ignorados por git, pero se cuelan en búsquedas, indexadores y backups): moverlos fuera del repo o excluirlos en `.dockerignore`/editor.

### Baja
- [ ] **`ansible/CHANGELOG.md` y `CHANGELOG.md` de la raíz** se mantienen a mano por separado; generar el de la colección desde el de la etiqueta `fork-vX.Y.Z` (`release.yaml:42` ya valida solo `galaxy.yml`).
- [ ] **`Ejemplos/` frente a `examples/`** (carpetas casi homónimas, una upstream y otra propia, con `test-commvault.sh`/`test-token.sh`): unificar nombres o enlazar desde README para no duplicar docs.

## Lint (2026-11-29)

Hallazgos de linters revisados (detalle y metodología en [lint-status.md](../lint-status.md)). Revisión rápida: confirmar antes de corregir.

- [ ] (actionlint) **BUG** `ci.yaml:130, 136, 142, 148, 154, 160, 162, 168, 170` — `job.services.<svc>.ports[NNNN]` con índice numérico; actionlint marca el tipo inválido (las claves de `ports` son strings). Probablemente la expresión se evalúa vacía y las variables `DEX_*_PORT` / `DEX_*_ADDR` quedan sin puerto. Usar `ports['3306']` etc. Verificar en un run.

## Seguridad (2026-11-29)

Hallazgos de escáneres de seguridad revisados (detalle en [security-status.md](../security-status.md)). Solo CRÍTICO/ALTO/MEDIO; confirmar antes de corregir.

- [ ] (secretos) **ALTO** `dex/references/dex 2/sonar.ps1:1` — token de SonarQube con formato `sqa_` (44 caracteres) embebido en una línea `docker run`. Está ignorado por git y sin historia, pero es un token de análisis activo con formato real. Arreglo: revocarlo en SonarQube y usar variable de entorno o secret store.
- [x] (atribución corregida 2026-12-05) Las claves SSH demo son de `VyOS/vyos-automation` y ya están en su `TODO.md`; el token SonarQube de `sonar.ps1` es el hallazgo de la línea anterior.
- [ ] (dependencias) **ALTO** `dex/api/v2/go.mod` — golang.org/x/net v0.60.0 → v0.62.0 (CVE-2026-78661, DoS en x/net/html); transitivo (`// indirect`), runtime del módulo API; llamado: sin datos. Bump: `go get golang.org/x/net@v0.62.0` + `go mod tidy`.
- [ ] (secretos) **MEDIO** `dex/Ejemplos/test-commvault.sh:4` — JWT RS256 con claims de usuario real (nombre y email). Está caducado (exp en 2026), pero es un token con formato real y datos personales. Versionado, con 2 commits de historia. Está duplicado en `dex/references/dex 2/Ejemplos-Oasix/test-commvault.sh:4`. Arreglo: revocar sesiones del usuario en el IdP, sustituir por placeholder y purgar historia.
- [ ] (secretos) **MEDIO** `dex/Ejemplos/test-token.sh:10` — token opaco de 183 caracteres en un script de intercambio OIDC. No lo he verificado porque no ejecuté nada. Versionado, con 2 commits de historia. Está duplicado en `dex/references/dex 2/Ejemplos-Oasix/test-token.sh:10`. Arreglo: si sigue vivo, revocarlo. Usar variable de entorno y purgar historia.
- [ ] (secretos) **MEDIO** `dex/ansible/inventories/local/group_vars/all.yml:5` y `:20` a `:23` — hallazgo fuera de gitleaks: contraseñas en texto plano (`dex_storage_password` en la línea 5 y MariaDB root, repl, probe y orchestrator en las líneas 20 a 23) y versionadas en el repo público. El propio fichero dice que son de entorno local, pero el patrón es reutilizable. Arreglo: moverlas a ansible-vault o variables de entorno y rotarlas.
- [ ] (secretos) **MEDIO** `dex/internal-ca/ca-key.pem:1` y `dex/ansible/inventories/local/.internal-ca/ca-key.pem:1` — clave privada de CA RSA 4096 de la PKI local. No versionada y sin historia (gitignored). Quien la tenga puede firmar certificados aceptados por los servicios locales. Arreglo: mantenerla fuera de cualquier copia compartida y regenerar la CA si ha salido del equipo.
- [ ] (secretos) **MEDIO** JWT caducado y token opaco en `dex/Ejemplos` (repo público, con historia). Contraseñas de MariaDB en texto plano en `dex/ansible/.../group_vars/all.yml`. CA local de dex. `MH_CRYPTO_MASTER_KEY` y contraseñas débiles en el `.env` de migration-hub, ignorado. Passkey de FAH en DietPi.

## Estado git (2026-11-29)
- [ ] Diverge: 4 commits locales sin subir a `origin/master` y upstream/master trae 1 commit nuevo. Hacer `git push origin master` y luego merge/rebase manual de `upstream/master` (no se tocó).

## Plan de tareas (2026-12-05)

Origen: dex/TODO.md, dex/CLAUDE.md, dex/CONTRIBUTING.md, PRs.md, REVISAR.md, lint-status.md, security-status.md, git status/branch/log (solo lectura, sin fetch)

### Prioridad alta
- [ ] Revisar el diff sin commitear de `TODO.md` (39 líneas: secciones 2026-11-28 y 2026-11-29) y decidir si se commitea en `master`; el TODO de dex está versionado y el push requiere permiso expreso (`CLAUDE.md`, Reglas del repo)
- [ ] Marcar como hechas en `TODO.md` las tareas ya resueltas: x/net en `api/v2/go.mod:11` ya está en v0.62.0 (6239037e); tokens de `Ejemplos/test-commvault.sh` y `Ejemplos/test-token.sh:8` sustituidos por variables de entorno (e267ec78); credenciales rotadas (REVISAR.md:9); el BUG de actionlint `ci.yaml:130-170` es falso positivo (REVISAR.md:62); y "Estado git": `master` ya coincide con `origin/master` (0/0)
- [ ] Anotar en `TODO.md` la divergencia actual con upstream sin fusionar: `master` va 208 por delante y 4 por detrás de `upstream/master` (refs locales del último fetch); el merge manual queda pendiente de decisión del usuario (AGENTS.md raíz)

### Prioridad media
- [ ] Decidir si se purga la historia pública de `Ejemplos/test-commvault.sh` (el JWT caducado con nombre y email de un usuario real sigue en 2 commits aunque ya no esté en el árbol) o se acepta el riesgo; por verificar si ese token afecta a datos personales de terceros (security-status.md:99)
- [ ] Verificar si `ansible/inventories/local/group_vars/all.yml:5` y `:20-23` (contraseñas `converge*sinsimbolo`, versionadas en repo público) solo sirven al laboratorio local; si es así, documentarlo en el propio fichero, si no, pasarlas a vault
- [ ] Verificar si `getPagination` en `connector/github/github.go:594-602` sigue la cabecera `Link` sin comprobar el host (security-status.md:337); por verificar, y si se confirma, anotarlo como candidato para upstream (código suyo)
- [ ] Comprobar si la rama local `master-pre-upstream-sync` (c76e8357; 87 commits que no están en `master` ni son ancestro de `fork-v2.0.0`) tiene algo que el re-port no cubra antes de borrarla; por verificar
- [ ] Leer `CLAUDE.md` (Reglas del repo: nada a `dexidp/dex` sin decisión del usuario, parche portado a su árbol y tests en worktree sobre `upstream/master`) y `CONTRIBUTING.md:115-124` (DCO, `git commit -s`) antes de enviar cualquier cosa a upstream

### Prioridad baja
- [ ] Anotar como candidatos para upstream (son ficheros suyos, no parchear aquí) el `ClusterRole` con `resources: ["*"]`/`verbs: ["*"]` de `examples/k8s/dex.yaml:146` y el `apk add` sin `--no-cache` de `Dockerfile:11` (security-status.md:419-421)
- [ ] Candidato para upstream: `TestHomeAssetURLsUnderNestedIssuerPath` (#5265) falla en `upstream/master` (68029d97) porque su regex exige `main.css"` y #5226 añadió `?v=` detrás; aquí se arregló con `[?"]` en el merge 4bd240ea. Es probable que lo vean en su CI: mirar en el próximo merge si ya lo corrigieron y quedarse con su versión

### Bloqueado / espera externa
- [ ] Esperar revisión de [dexidp/dex#5000](https://github.com/dexidp/dex/pull/5000) (abierto desde 2026-09-03, ping el 2026-11-28); mantener la rama `upstream-purge-atomic` (a64d79c3) hasta que se fusione o cierre (mantenedores de dexidp/dex)


## Hallazgo movido desde vyos-build (2026-12-05)

- [ ] (IaC) **MEDIO** `examples/k8s/dex.yaml:146` (KSV-0046 CRITICAL) — `ClusterRole` con `resources: ["*"]` y `verbs: ["*"]` sobre `dex.coreos.com`. Limitado a su API group, pero es un ejemplo que se copia. Arreglo: listar recursos y verbos concretos. _(movido desde vyos-build, 2026-12-05: el hallazgo es de este repo)_

## Hecho (2026-12-05)
- [x] Diff de `TODO.md`, plan de tareas y hallazgo movido commiteados; corregida la atribución de las claves SSH demo (eran de `vyos-automation`).
