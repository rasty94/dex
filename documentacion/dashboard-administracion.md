# Panel de Administración — Funcionamiento

> Binario: `cmd/dex-dashboard` · Configuración de ejemplo: `cmd/dex-dashboard/config.example.yaml`

Este documento explica **cómo funciona por dentro** el panel de administración: qué
piezas tiene, por dónde pasa una petición, dónde están las fronteras de confianza y
qué hacer cuando algo falla. Para la guía rápida de arranque, ver
`cmd/dex-dashboard/README.md`.

---

## 1. Qué es, y por qué es un binario aparte

El panel es un **cliente de Dex**, no una parte de Dex.

Dex es el proveedor de identidad: si se cae o se compromete, se cae o se compromete
el login de todo lo que hay detrás. Una interfaz de gestión es, por naturaleza, la
parte del sistema con más superficie (formularios, plantillas, sesiones de
navegador, dependencias de frontend). Meterla dentro del mismo proceso significaría
que cualquier fallo del panel es un fallo del IdP.

Por eso son dos binarios: se compilan, se despliegan, se actualizan y se exponen por
separado. El panel puede estar apagado sin que nadie lo note; Dex no.

**En la fase 1 el panel es de solo lectura.** Ninguna vista puede cambiar el estado de
Dex. La escritura llega en la fase 2, y hay un motivo para el orden — ver §9.

---

## 2. Arquitectura y frontera de confianza

```
   navegador                    dex-dashboard                      dex
  ┌──────────┐                 ┌──────────────┐               ┌──────────┐
  │          │  HTTPS          │              │  gRPC         │          │
  │  admin   │ ──────────────► │  BFF en Go   │ ────────────► │ API      │  :5557
  │          │ ◄────────────── │  html/       │ ◄──────────── │ gRPC     │
  └──────────┘   HTML ya       │  template    │  token de     └──────────┘
       │         renderizado   │              │  administración     │
       │                       └──────────────┘                     │
       │                                                            │
       └──────────── login OIDC (authorization code) ───────────────┘
                                                                 :5556
```

La línea que importa es la de la izquierda. **Al navegador solo le llega HTML y un
identificador de sesión opaco.** Nunca le llega el token de administración de la API
gRPC, y esa es exactamente la razón de que exista un backend en vez de una aplicación
de página única que hablara con Dex directamente: en una SPA, la credencial de
administración tendría que estar en el cliente.

El token vive en el proceso del panel (`dexClient.token`, en `cmd/dex-dashboard/dex.go`)
y se adjunta a cada llamada gRPC en `authed()`. Ningún handler de HTTP lo toca.

Segunda consecuencia del diseño: el navegador **no habla gRPC**, no puede. El panel
traduce. Es lo que se llama un BFF, *backend for frontend*.

---

## 3. El flujo de autenticación, paso a paso

Los administradores se autentican **contra el propio Dex** por OIDC. El panel no tiene
usuarios ni contraseñas propias.

1. El navegador pide una página protegida, por ejemplo `/clients`.
2. `requireAdmin` (`auth.go`) busca la cookie `dex_dashboard_session`. No la hay.
3. Al ser un `GET`, arranca el login: genera un `state` aleatorio, lo guarda en la
   cookie `dex_dashboard_state` (10 minutos de vida) y redirige a `/auth` de Dex.
4. El administrador se autentica en Dex con el conector que sea.
5. Dex redirige de vuelta a `<baseURL>/callback` con un `code` y el `state`.
6. El panel compara el `state` recibido con el de la cookie **en tiempo constante**.
   Esto es lo que impide que una respuesta de login que el navegador no pidió sea
   aceptada (CSRF sobre el callback).
7. Canjea el `code` por tokens, **verifica la firma del `id_token`** contra el JWKS de
   Dex y extrae los claims `email`, `name` y `groups`.
8. Decide si esa identidad es administradora (§4). Si no lo es, responde `403` y lo
   registra con la identidad rechazada.
9. Si lo es, crea la sesión y planta la cookie.

Un detalle de la fase 3: **el scope `groups` se añade siempre**, aunque no esté en la
configuración (`newAuthenticator` en `auth.go`). La autorización depende de ese claim;
sin él, el panel autenticaría correctamente y luego dejaría fuera a todo el mundo, que
es el fallo más desconcertante posible.

### Peticiones que no son GET

`requireAdmin` trata distinto a un `POST` sin sesión: en vez de mandarlo al login,
responde `401`. Redirigir un formulario caducado a un login y ejecutarlo al volver
sería reproducir una acción que el usuario envió en otro contexto.

---

## 4. Quién entra: la puerta de acceso

Se configura en el bloque `admin`:

```yaml
admin:
    groups:
        - dex-admins          # basta con pertenecer a uno
    emails:
        - break.glass@example.com
```

`authorized()` (`auth.go`) admite si el email está en `admin.emails` (comparación
insensible a mayúsculas) **o** si alguno de los grupos del usuario está en
`admin.groups` (comparación exacta, no por subcadena: `dex-admins-readonly` no entra
por `dex-admins`).

**Los emails son la vía de rescate.** El problema del huevo y la gallina es real: si el
grupo de administración lo aporta un conector y ese conector es justo el que está
roto, nadie puede entrar a arreglarlo. Una lista corta de emails conocidos da una
segunda puerta.

**La configuración se niega a arrancar si no hay ni grupos ni emails** (`validate()` en
`config.go`). No es una comodidad: un panel de administración que admite a cualquier
usuario que Dex sepa autenticar no tiene puerta en absoluto, y arrancar así sería
peor que no arrancar.

---

## 5. Sesiones y cookies

Por defecto las sesiones viven **en memoria del proceso** (`sessionStore`, en
`auth.go`). La cookie del navegador solo lleva un identificador aleatorio de 32
bytes; todo lo demás — email, grupos, token CSRF, caducidad — se queda en el
servidor.

La consecuencia buena: no hay nada que cifrar en la cookie, nada que firmar, ninguna
clave que rotar.

La consecuencia a asumir con el almacén en memoria, anotada como `ponytail:` en el
código: **un reinicio del panel pide login de nuevo, y el panel no sobrevive a estar
replicado sin más**. Para una consola de administración de una sola instancia es el
intercambio correcto.

### Sesiones compartidas entre réplicas (`valkey`)

Con `valkey.address` configurado en el fichero del panel, las sesiones de
administrador pasan a vivir en Valkey y las réplicas del panel las comparten: un
reinicio no obliga a volver a entrar, y da igual a qué réplica llegue la siguiente
petición. La caducidad por inactividad la lleva el propio almacén — cada lectura
renueva el TTL de la clave, capado por la vida máxima de la sesión — así que no hace
falta un `LastSeen` que escribir en cada petición.

**La frase que importa**: lo que se guarda en esa clave decide quién puede cambiar
cosas — el correo y los grupos, de los que se calculan los permisos, viajan ahí
dentro —, así que **quien pueda escribir en ese Valkey se hace administrador sobre el
panel**. Autentica la conexión (`valkey.username` / `valkey.password`) y ponle TLS
(`valkey.tls`); no es una recomendación opcional, es la misma superficie que un token
de administrador robado.

### Quitar el permiso a alguien que ya ha entrado

Con las sesiones en memoria había una forma tosca pero efectiva de revocar: reiniciar
el panel las tiraba todas. En Valkey sobreviven, así que esa vía desaparece y hacía
falta otra.

**El permiso se recalcula en cada petición**, en `requireAdmin`, a partir del correo y
los grupos guardados y de la configuración que el proceso tiene cargada. La sesión
guarda un `CanWrite`, pero no decide nada: se sobrescribe antes de que el manejador lo
vea. De ahí salen dos comportamientos:

- Quitar a alguien de `admin.writeGroups` o `admin.writeEmails` le deja **sin escritura
  en el siguiente clic**, no cuando caduque su sesión.
- Quitarle también el acceso de lectura (`admin.groups` / `admin.emails`) **destruye su
  sesión**: la clave se borra, la cookie se retira y la siguiente petición es una
  pantalla de login. Queda un aviso en el log con el correo y los grupos.

El límite, que conviene tener presente: los grupos son los que traía el ID token
**cuando esa persona entró**. Si la baja se hace en el proveedor de identidad en vez de
en la configuración del panel, aquí no se ve hasta que vuelva a autenticarse. Para una
baja urgente, sacarla de `admin.groups` en el panel es lo que corta de inmediato.

### Qué pasa si Valkey deja de responder

Aquí la elección es la contraria a la de la caché de Keystone: si Valkey se cae o
deja de contestar, la lectura de una sesión **falla cerrado**. El panel no puede
dar por buena una sesión que no puede leer, así que trata ese fallo igual que un
identificador desconocido y pide login de nuevo — no deja pasar la petición como
si estuviera autenticada. Es la elección opuesta a propósito: en la caché de
Keystone, fallar abierto solo cuesta una consulta de más a Keystone; aquí, fallar
abierto costaría dejar entrar a alguien sin comprobar quién es. Cada lectura
lleva también un plazo de 2 segundos, así que un Valkey caído no cuelga la
petición, la convierte en una pantalla de login.

Sin `valkey.address` nada cambia: es el valor por defecto y las sesiones se quedan en
memoria como hasta ahora.

Lo que ese servidor tiene que cumplir para que las sesiones no se cierren solas
—`maxmemory-policy: noeviction`, entre otras cosas— está en [valkey.md](valkey.md).

La caducidad se comprueba **al leer**, no solo por el `max-age` de la cookie: un
cliente que siga presentando el identificador pasado el TTL pierde el acceso igual.
Por defecto son 8 horas, ajustable con `admin.sessionTTL`.

Banderas de la cookie: `HttpOnly` siempre, `SameSite=Lax` siempre, y `Secure` cuando
`baseURL` empieza por `https://`.

### CSRF

Cada sesión lleva un token CSRF que se renderiza en los formularios. `requireCSRF` lo
compara en tiempo constante. Hoy solo protege el logout, porque no hay más
mutaciones, pero **la comprobación ya está puesta antes de que lleguen las escrituras**
de la fase 2, en vez de después.

---

## 6. Cómo llega a los datos

Todas las vistas salen de la API gRPC de Dex. No hay acceso directo a la base de
datos: si el panel pudiera leer el storage por su cuenta, sería una segunda ruta hacia
los datos de Dex que habría que asegurar y mantener aparte.

| Vista | Llamada gRPC | Notas |
| ----- | ------------ | ----- |
| Overview | `GetVersion`, `ListClients`, `ListPasswords`, `ListConnectors` | Los conectores se cuentan «si se puede» |
| Clients | `ListClients` | Tipo público/confidencial, redirect URIs, trusted peers |
| Connectors | `ListConnectors` | Detrás del flag `api_connectors_crud` |
| Local users | `ListPasswords` | Solo el password DB, ver §7 |
| Sessions | `ListRefresh` | Requiere un `sub`, ver §8 |

### Degradación en vez de caída

El listado de conectores está detrás del feature flag `api_connectors_crud` de Dex,
que viene apagado. En el Overview eso **no tumba la página**: el contador muestra «—» y
un aviso explica que el flag está desactivado. Un panel que devuelve un 500 entero
porque una de cuatro llamadas está capada es un panel inútil.

`friendlyGRPCError` (`handlers.go`) traduce los fallos habituales a algo accionable:
token rechazado, API inalcanzable, flag apagado, `sub` mal formado. Lo que no reconoce
lo muestra tal cual, sin tragárselo.

---

## 7. Qué significa «usuarios» aquí

Este es el punto que más confusión genera, y por eso el aviso está **en la propia
página**, no solo en la documentación:

> La vista *Local users* lista el password DB de Dex y nada más.

Los usuarios que entran por Keystone, LDAP, GitHub o cualquier otro conector **viven en
ese proveedor**. Dex no los crea, no los borra y no guarda sus contraseñas: solo delega
la autenticación y traduce el resultado a claims. Ni este panel ni ningún otro sobre
la API de Dex puede gestionarlos.

Los usuarios locales sí llevan **grupos**, que llegan al claim `groups` del token y
pueden dar acceso al propio panel. Se editan en el mismo formulario que la contraseña,
que puede dejarse vacía para conservarla. La API de Dex los reemplaza pero no los vacía
—una lista vacía no viaja en protobuf—, así que quitar el último grupo se rechaza con
un error en vez de aparentar que funcionó: dejarlo en silencio mantendría un permiso que
el administrador cree haber quitado. Para dejar a un usuario sin grupos, borrarlo y
crearlo de nuevo.

Lo que sí se puede hacer con ellos, y llegará en la fase 2, es **revocar sus sesiones**.

---

## 8. La vista de sesiones y el `sub`

`ListRefresh` se indexa por el claim `sub`, que **no es un email ni un nombre de
usuario**: es un protobuf en base64 que codifica el par `(userID, connectorID)`.

La vista ofrece las dos formas de llegar a él:

- **Pegar un `sub`**, tal cual sale del token del usuario. Es lo que un operador tiene
  delante cuando investiga un incidente.
- **Dar las dos mitades**, el id del usuario en el conector y el conector, y que el
  panel construya el `sub`. Para un usuario local el id está en la propia página de
  *Local users*, que además enlaza directamente a sus sesiones; para Keystone o LDAP
  es el id en ese proveedor, **no** el email.

El codificador es el mismo que usa Dex al emitir el token: la vista llama a
`tokens.GenSubject`, y para el camino inverso —descomponer un `sub` pegado— a
`tokens.ParseSubject`, exportada en `server/tokens/claims.go` justo para esto
(`server/internal` no es importable desde `cmd/`). Duplicar aquí
el formato de wire habría creado un acoplamiento que se rompe en silencio el día que
cambie, y el fallo sería «este usuario no tiene sesiones» para todo el mundo. Hay un
test que fija que las dos codificaciones no se separen.

Un `sub` mal formado devuelve un aviso claro, no el error de protobuf en crudo.

Con permiso de escritura, cada fila trae un botón para revocar ese refresh token.

### Lo que cuelga de una identidad

Buscar por usuario y conector, y no solo por `sub`, permite además mostrar lo que
Dex guarda de esa persona. La vista lo separa en bloques porque son cosas
distintas que se confunden a diario:

- **Identidad**: los claims que Dex vio la última vez, sus grupos, y si la cuenta
  está bloqueada por intentos fallidos. Esto último explica el caso «mi usuario
  no entra y la contraseña es correcta».
- **Segundos factores**: qué tiene registrado más allá de la contraseña.
- **Consentimientos**: qué ha aprobado y para qué cliente. Retirar uno hace que
  el siguiente login por ese cliente vuelva a enseñar la pantalla de aprobación;
  **no** cierra ninguna sesión.
- **Navegadores con sesión iniciada**: una fila por navegador. Es otra cosa que
  los refresh tokens de abajo: la sesión es el inicio de sesión, el refresh token
  es el permiso de larga duración de *una* aplicación. Cerrar una sesión revoca
  además los tokens emitidos desde ella.

Los dos últimos bloques necesitan que Dex tenga encendidas las sesiones
(`sessions_enabled`, que la imagen ya trae puesto) y expuesta la API
(`api_sessions_identities_crud`, que no). Sin ellas la vista no se cae:
explica qué flag falta.

### «He perdido el móvil»

Quitar un segundo factor es la acción que el soporte necesita cuando un usuario
ya no tiene el dispositivo donde vivía. Sin ella la única salida sería borrar la
identidad entera. Al quitarlo, el siguiente login le ofrece darse de alta otra
vez con un secreto nuevo, y mientras tanto la cuenta se queda con la contraseña
sola — por eso exige login reciente, como el resto de lo destructivo, y no es un
botón de fila cualquiera.

Borra también las llaves de seguridad registradas bajo ese mismo autenticador.

### El borrado RGPD

`Erase this identity` es la única acción del panel **sin vuelta atrás**. La
confirmación cuenta lo que va a desaparecer en vez de describirlo, y avisa aparte
de la consecuencia que el título no sugiere: el almacén de contraseñas de Dex se
indexa por correo, sin conector, así que purgar una identidad de *cualquier*
conector borra también la cuenta local que use ese mismo correo.

Con usuarios del fichero de configuración, Dex **se niega antes de tocar nada**.
La cascada recorre varios almacenes y no hay transacción entre ellos, así que el
único paso que falla por un motivo predecible —la contraseña estática, que la API
no puede borrar— se comprueba primero: si va a fallar, no se empieza. Enterarse a
mitad dejaba al usuario sin sesiones, con los tokens revocados y la cuenta en pie,
y sin forma de terminar desde el panel.

Ese arreglo está en `server/apiserver`, no en el panel: el panel solo traduce la
negativa a algo accionable («no se ha borrado nada, quita al usuario del fichero
de configuración primero»).

## 9. Escritura: permisos y auditoría

### Leer no implica escribir

`admin.groups` da entrada. `admin.writeGroups` habilita los cambios. Son dos listas
distintas a propósito: mucha gente necesita consultar el estado de Dex sin necesitar
editarlo, y un panel donde todo el que mira puede además borrar está a un clic
descuidado de una caída.

**Si `writeGroups` y `writeEmails` se dejan vacíos, el panel es de solo lectura para
todo el mundo.** Es el valor por defecto seguro para una consola que administra el
proveedor de identidad.

Ocultar los botones a quien no puede escribir es presentación. La puerta es
`requireWrite`, que corre en cada ruta de escritura: un `POST` directo a
`/clients/delete` desde una cuenta de solo lectura se lleva un `403` y queda en el log.

Las dos listas se leen **en cada petición**, no al iniciar sesión: quitar a alguien de
`writeGroups` surte efecto en su siguiente clic aunque su sesión siga abierta. El
detalle, y su límite cuando la baja se hace en el proveedor de identidad, está en
[«Quitar el permiso a alguien que ya ha entrado»](#quitar-el-permiso-a-alguien-que-ya-ha-entrado).

### Quién hizo qué

La API gRPC autentica un **token compartido, no a una persona**, así que su log solo
podía decir «lo hizo el token». El panel manda ahora en cada llamada una cabecera
`x-dex-actor` con el administrador autenticado, y Dex la registra junto a toda
operación que cambia estado:

```
msg="gRPC API call" method=DeleteConnector caller=dashboard actor=jane@example.com
```

Conviene ser preciso sobre qué es esto: **Dex no verifica esa identidad**. Es un
cliente que ya tiene poder total atestiguando quién pidió la acción. No cede nada que
el token no cediera ya, y convierte una auditoría inútil en una que nombra a una
persona. El interceptor solo registra métodos que mutan (`Create`, `Update`, `Delete`,
`Revoke`, `ReloadConfig`); registrar cada `ListClients` enterraría lo que importa.

El otro campo, `caller`, sí lo pone Dex: es el nombre del token con que llegó la
llamada (`grpc.tokens`; el `grpc.token` único sale como `default`). Dar al panel su
propio token con nombre separa en el log lo que hizo el panel de lo que hizo cualquier
otro cliente, y permite retirarle el acceso sin tocar a los demás.

### Sesiones endurecidas

Tres límites, no uno:

- **Caducidad absoluta** (`admin.sessionTTL`, 8h por defecto).
- **Caducidad por inactividad** (`admin.idleTTL`, 1h): una consola olvidada abierta en un
  portátil desbloqueado es la amenaza realista, más que una cookie robada. Se comprueba al
  leer la sesión, no solo por el `max-age` de la cookie.
- **Re-autenticación para lo destructivo** (`admin.reauthWindow`, 15m): borrar un cliente, un
  conector o un usuario, revocar todas las sesiones y exportar la configuración exigen un
  login más reciente que esa ventana. Un `GET` rancio va a Dex con `prompt=login` —sin ese
  parámetro Dex respondería desde su propia sesión y la comprobación no probaría nada— y
  vuelve a donde iba. Un `POST` rancio se rechaza en vez de redirigirse, porque tras el viaje
  de login su cuerpo ya no existe.

Poner cualquiera de las dos últimas a `0` las desactiva.

Las cookies llevan el prefijo **`__Host-`** cuando el panel va por HTTPS. El navegador rechaza
una cookie con ese prefijo si no es `Secure`, host-only y `Path=/`, que es justo lo que impide
a un subdominio hermano plantarla. Bajo HTTP el prefijo sería inválido, así que solo se usa
donde funciona.

El propio login del panel está limitado por dirección: sin eso, un cliente roto puede
disparar redirecciones e intercambios de token contra Dex sin tope.

### Lo destructivo se confirma en una página

Borrar un cliente, un conector o un usuario pasa por una página que explica qué se
rompe: al borrar un cliente, toda aplicación que entre por él deja de funcionar. No es
un `confirm()` del navegador, que no explica nada y se pulsa sin leer. Como efecto
secundario, **el panel sigue sin servir una sola línea de JavaScript**.

---

### Los campos que gobiernan sesiones y logout

El formulario de cliente edita, además de lo de siempre, lo que el re-port trajo de
upstream y decide cómo se comporta un cliente cuando hay sesiones de navegador:

| Campo | Qué hace | Vacío significa |
| ----- | -------- | --------------- |
| **Allowed connectors** | Restringe a qué conectores puede ir este cliente | todos |
| **SSO shared with** | Qué clientes pueden **reutilizar la sesión de éste sin volver a preguntar** | nadie |
| **Back-channel logout URI** | Dónde Dex hace POST del token de logout al terminar una sesión | no se le avisa |
| **Post-logout redirect URIs** | A dónde puede volver el navegador tras un logout | ninguna permitida |
| **Refresh token lifetime** | `standalone` (sobrevive a la sesión) o `session` (muere con ella) | `standalone` |

**Las listas se pueden cambiar pero no vaciar.** El `UpdateClient` de Dex aplica solo
los campos presentes, y en protobuf una lista repetida vacía no viaja: es
indistinguible de «no toques este campo». Así que quitar todas las entradas de
*Allowed connectors* deja la restricción como estaba. Los dos campos de valor único sí
se vacían —Dex los declaró `optional` justo para eso, porque si no un cliente podría
recibir un endpoint de back-channel y no poder librarse nunca de él—. El formulario lo
dice en vez de fingir que funciona.

Los grant types del conector **sí** se pueden vaciar: esa petición envuelve la lista en
un mensaje, de modo que «ninguno» se distingue de «no mencionado».

## 9 bis. Conectores

Editar un conector es la operación más delicada del panel, y tiene dos protecciones
que Dex no da por sí solo.

### Los secretos no se muestran

La configuración de un conector lleva credenciales: el `bindPW` de LDAP, el
`clientSecret` de OIDC, el `adminPassword` de Keystone. Al abrir el formulario, cada
campo cuyo nombre parece un secreto se sustituye por `__unchanged__`. Al guardar,
todo lo que siga siendo el marcador se restaura desde lo ya almacenado, y lo que se
haya escrito encima se guarda tal cual, de forma que rotar una credencial funciona.

Esto **no es una frontera de seguridad**: quien puede editar conectores puede
normalmente leer esa configuración por otra vía. Evita que las contraseñas acaben en
una ventana del navegador, en una captura de pantalla o en el botón de retroceso, que
es por donde se escapan sin que nadie ataque nada.

El criterio es una heurística sobre el nombre del campo (`secret`, `password`,
`token`, `credential`, `bindPW`…), no un esquema. Un campo secreto con un nombre que
no reconozca **se mostrará entero**: al añadir un conector con un nombre inusual, hay
que ampliar la lista en `cmd/dex-dashboard/connectors.go`.

### La configuración se valida contra el tipo real

Dex solo comprueba que el JSON **parsea** (`json.Valid` en `server/api.go`). Una
configuración sintácticamente correcta pero equivocada se guarda tan tranquila y
después rompe todos los logins de ese conector.

El panel decodifica el JSON en la estructura de configuración real del tipo elegido,
rechazando campos que no existan, antes de mandarlo a Dex. Así un `clientSecrets` de
más se rechaza en el formulario en vez de romper el login más tarde.

Una diferencia de mayúsculas **no** es un error: el decodificador de Go casa nombres
sin distinguirlas, igual que hace Dex al leer su YAML, así que `clientId` funciona
donde el campo es `clientID`.

### Esqueletos por tipo

Al crear un conector se puede partir de la forma real de ese tipo, sacada por reflexión de su
struct de configuración. Los campos salen en **orden de struct, no alfabético**: los configs
se escriben con lo esencial primero (`issuer`, `clientID`, `clientSecret`), y ordenarlos
alfabéticamente los entierra entre banderas de ajuste.

La validación dice cuándo te equivocas; el esqueleto dice cómo debería ser.

### Recargar la configuración

El botón «Reload dex config» llama a `ReloadConfig`, útil justo después de cambiar
algo que viene del fichero de configuración en lugar del almacén.

---

## 9 ter. La vista de Status

Lee el endpoint de telemetría de Dex (`telemetry.http`, por defecto el puerto 5558) y
resume lo que un operador mira primero:

- **Salud**: el health check propio de Dex.
- **Tráfico por endpoint**: peticiones y respuestas 4xx/5xx de cada handler, sacadas de
  `http_requests_total`. Las 4xx cuentan como error igual que las 5xx: una riada de
  401 en `/token` dice tanto como un 500, y a menudo más.
- **Logins frenados** por el rate limiter.
- **Contadores del conector Keystone**, si está configurado.

Son **totales desde que arrancó Dex, no tasas**. Responden a «¿pasa algo y está
fallando?», no a «¿a qué ritmo». Para tendencias, Prometheus contra ese mismo endpoint.

Dos cosas que conviene saber:

- El endpoint de telemetría **no tiene autenticación propia**. El panel lo lee desde el
  servidor y no lo reexpone al navegador: si `telemetryURL` apunta a algo accesible
  desde fuera, el problema está en la red, no aquí.
- Si `dex.telemetryURL` no se configura, la vista lo dice y no falla. Lo mismo si el
  endpoint no responde.

**Lo que esta vista no puede hacer** es enseñar los intentos de login fallidos uno a
uno. Dex los escribe en su log, y no hay API para consultarlos: eso necesita un
recolector de logs, no un panel. Los contadores dicen *cuántos*; el *quién* y el
*cuándo* están en `docker logs dex`.

---

## 10. Puesta en marcha

### En Dex

```yaml
grpc:
    addr: 127.0.0.1:5557

staticClients:
    - id: dex-dashboard
      name: 'Dex Dashboard'
      secret: <una-cadena-larga-y-aleatoria>
      redirectURIs:
          - 'https://panel.example.com/callback'
```

Si la API gRPC lleva token, el mismo valor va en `dex.token` o `dex.tokenFile` del
panel.

### En el panel

Partir de `cmd/dex-dashboard/config.example.yaml`. Tres cosas tienen que cuadrar o no
arranca:

1. `dex.grpcAddress` apunta a una API gRPC habilitada y alcanzable.
2. `<baseURL>/callback` está entre los `redirectURIs` del cliente en Dex.
3. `admin.groups` o `admin.emails` tiene algo.

```
go build ./cmd/dex-dashboard
./dex-dashboard --config dashboard.yaml
```

Al arrancar, el panel espera hasta un minuto (12 intentos cada 5 segundos) a que el
endpoint de discovery de Dex responda, para que no haya que ordenar el arranque de
los dos servicios en el despliegue.

### Exposición

`listen` apunta por defecto a `127.0.0.1:5556`. **Es deliberado**: esto administra el
proveedor de identidad y no debería estar en internet. Detrás de un proxy con TLS y
restringido por red, o accesible solo por VPN.

El panel manda sus propias cabeceras de seguridad (`securityHeaders`, en `main.go`):
`X-Frame-Options: DENY`, `nosniff`, `Referrer-Policy: same-origin` y una CSP
`default-src 'none'` — no carga ni un byte de JavaScript, así que puede permitirse la
política más estricta.

---

## 11. Despliegue con Docker

El panel **viaja en la misma imagen que Dex** (`ghcr.io/rasty94/dex`), pero se ejecuta
como un contenedor aparte. Un solo build, un solo publicado y una sola superficie de
CVEs que vigilar; el aislamiento que importa —proceso, red, exposición— se consigue
igual al levantarlo por separado. El binario añade unos 13 MB a una imagen de 163 MB.

```yaml
services:
    dex:
        image: ghcr.io/rasty94/dex:latest
        command: ["dex", "serve", "/etc/dex/config.yaml"]
        environment:
            - DEX_GRPC_ADDR=0.0.0.0:5557      # sin esto el panel no tiene con qué hablar

    dashboard:
        image: ghcr.io/rasty94/dex:latest      # misma imagen
        command: ["dex-dashboard", "--config", "/etc/dex/config.dashboard.docker.yaml"]
        depends_on: [dex]
        ports:
            - "127.0.0.1:5560:5560"            # solo loopback
        environment:
            - DEX_DASHBOARD_BASE_URL=https://panel.example.com
            - DEX_DASHBOARD_OIDC_ISSUER=https://dex.example.com/dex
            - DEX_DASHBOARD_OIDC_CLIENT_SECRET=...
            - DEX_DASHBOARD_GRPC_ADDRESS=dex:5557
            - DEX_DASHBOARD_GRPC_TOKEN=...
            - DEX_DASHBOARD_ADMIN_GROUPS=dex-admins
```

Ejemplo completo en `Ejemplos/docker-compose.yml`.

### La API gRPC no está encendida por defecto

`config.docker.yaml` **no habilita gRPC** salvo que se pida con `DEX_GRPC_ADDR`. Es
una interfaz de gestión y no debería estar escuchando porque sí. Sin esa variable, el
panel arranca pero todas las vistas dan «Cannot reach dex's gRPC API».

Si además se pone `DEX_GRPC_TOKEN` en Dex, el mismo valor va en
`DEX_DASHBOARD_GRPC_TOKEN`.

### El cliente hay que registrarlo a mano

La imagen no trae un cliente `dex-dashboard` preconfigurado, y es deliberado: sería
publicar un secreto conocido para el panel de administración. Hay que añadirlo a la
configuración de Dex con su `redirectURIs` apuntando a `<baseURL>/callback`.

### Variables de entorno

Toda la configuración del panel se puede dar por entorno. El fichero
`config.dashboard.docker.yaml` es una plantilla gomplate que el `docker-entrypoint`
renderiza al arrancar, igual que hace con la de Dex:

| Variable | Por defecto | Notas |
| -------- | ----------- | ----- |
| `DEX_DASHBOARD_BASE_URL` | — | **Obligatoria.** URL pública del panel |
| `DEX_DASHBOARD_OIDC_ISSUER` | — | **Obligatoria.** Issuer de Dex |
| `DEX_DASHBOARD_LISTEN` | `0.0.0.0:5560` | |
| `DEX_DASHBOARD_OIDC_CLIENT_ID` | `dex-dashboard` | |
| `DEX_DASHBOARD_OIDC_CLIENT_SECRET` | vacío | |
| `DEX_DASHBOARD_GRPC_ADDRESS` | `dex:5557` | |
| `DEX_DASHBOARD_GRPC_TOKEN` | vacío | |
| `DEX_DASHBOARD_GRPC_TOKEN_FILE` | — | Tiene prioridad sobre el anterior |
| `DEX_DASHBOARD_GRPC_CA_CERT` | — | Activa TLS contra la API gRPC |
| `DEX_DASHBOARD_ADMIN_GROUPS` | — | Lista separada por comas |
| `DEX_DASHBOARD_ADMIN_EMAILS` | — | Lista separada por comas |
| `DEX_DASHBOARD_SESSION_TTL` | `8h` | |

### El error que se comete siempre

`baseURL` y el `issuer` tienen que ser URLs **que el navegador pueda resolver**, no
nombres internos de la red de Docker. Con `issuer: http://dex:5556/dex` el panel
arranca perfectamente y el login redirige a un host que el navegador del operador no
conoce. En despliegue real, ambas van detrás del proxy con sus nombres públicos.

---

## 10. Exportar y Discovery

**Exportar** vuelca clientes y conectores a YAML, con la forma de las secciones equivalentes
del fichero de configuración de Dex, para copia de seguridad o control de versiones.

El fichero **contiene credenciales vivas**: los secretos de cada cliente y lo que guarden las
configuraciones de conector. Es el objetivo —una copia sin secretos no restaura nada— pero
convierte esta descarga en el único punto por el que los secretos salen del sistema. Por eso
exige permiso de escritura, login reciente, una página de confirmación que lo dice, y deja
línea de auditoría con quién la descargó.

**Discovery** muestra lo que este Dex anuncia: endpoints, scopes, claims, grant types y
métodos de autenticación de cliente soportados. Es literalmente lo que hay que pasarle a quien
va a integrar una aplicación.

---

## 12. Rutas

Leyenda de la columna «Protegida»: **sí** es sesión de administrador; **escritura**,
estar en `writeGroups`/`writeEmails`; **login reciente**, haber entrado hace menos de
`reauthWindow`. Las rutas marcadas *confirmar* responden al `GET` con una página de
confirmación y hacen el cambio con el `POST`, que es el único que lleva CSRF.

| Ruta | Protegida | Qué hace |
| ---- | :-------: | -------- |
| `/` | sí | Overview |
| `/clients` | sí | Clientes OAuth2 |
| `/clients/new`, `/clients/edit` | sí + escritura | Formulario de alta o edición |
| `/clients/save` | sí + escritura + CSRF | Crea o actualiza un cliente (`POST`) |
| `/clients/delete` | sí + escritura + login reciente, *confirmar* | Borra un cliente |
| `/connectors` | sí | Conectores configurados |
| `/connectors/new`, `/connectors/edit` | sí + escritura | Formulario de alta o edición |
| `/connectors/save` | sí + escritura + CSRF | Crea o actualiza un conector (`POST`) |
| `/connectors/reload` | sí + escritura + CSRF | Pide a Dex que recargue su configuración (`POST`) |
| `/connectors/delete` | sí + escritura + login reciente, *confirmar* | Borra un conector |
| `/connectors/sign-out` | sí + escritura + login reciente, *confirmar* | Cierra las sesiones de un conector |
| `/users` | sí | Usuarios del password DB |
| `/users/new`, `/users/edit` | sí + escritura | Formulario de alta o edición |
| `/users/save` | sí + escritura + CSRF | Crea o actualiza un usuario local (`POST`) |
| `/users/delete` | sí + escritura + login reciente, *confirmar* | Borra un usuario local |
| `/sessions` | sí | Identidad, factores, consentimientos, navegadores y refresh tokens |
| `/sessions/revoke` | sí + escritura + CSRF | Revoca un refresh token (`POST`) |
| `/sessions/end` | sí + escritura + CSRF | Cierra un navegador (`POST`) |
| `/sessions/revoke-consent` | sí + escritura + CSRF | Retira un consentimiento (`POST`) |
| `/sessions/mfa-delete` | sí + escritura + login reciente + CSRF | Quita un segundo factor (`POST`) |
| `/sessions/revoke-all` | sí + escritura + login reciente, *confirmar* | Revoca todos los refresh tokens |
| `/sessions/end-all` | sí + escritura + login reciente, *confirmar* | Cierra todos los navegadores |
| `/sessions/purge` | sí + escritura + login reciente, *confirmar* | Borrado RGPD de la identidad |
| `/export` | sí + escritura + login reciente, *confirmar* | Descarga la configuración en YAML |
| `/status` | sí | Salud y métricas de Dex |
| `/discovery` | sí | Documento de discovery de Dex |
| `/logout` | sí + CSRF | Cierra la sesión (`POST`) |
| `/callback` | no | Retorno del login OIDC |
| `/healthz` | no | Sonda de vida: el proceso está arriba |
| `/readyz` | no | Sonda de disponibilidad: 503 si no llega a la API de dex (o dex rechaza su token) o a Valkey. Es la que usa HAProxy |

---

## 13. Diagnóstico

| Síntoma | Causa probable |
| ------- | -------------- |
| `admin.groups or admin.emails is required` al arrancar | Falta la puerta de acceso; ver §4 |
| Bucle de redirecciones al entrar | `baseURL` no coincide con el `redirectURI` registrado en Dex |
| «dex refused the API token» | `dex.token` no coincide con el de la API gRPC |
| «Cannot reach dex's gRPC API» | `grpc.addr` no habilitado en Dex, o `dex.grpcAddress` mal. En Docker, falta `DEX_GRPC_ADDR` (§11) |
| El login redirige a un host que el navegador no conoce | `issuer` o `baseURL` con nombres internos de Docker en vez de públicos (§11) |
| `$DEX_DASHBOARD_BASE_URL is required` al arrancar el contenedor | gomplate no pudo renderizar la plantilla: falta esa variable |
| Entra pero da 403 | La identidad no está en `admin.groups` ni en `admin.emails` |
| 403 y en los grupos no aparece nada | El conector no está devolviendo el claim `groups` |
| Conectores en «—» | El flag `api_connectors_crud` de Dex está apagado |
| Sesión perdida sin motivo | El panel se reinició; las sesiones son en memoria (§5) |

Eventos que deja en el log, y merece la pena vigilar:

- `dashboard login` — entrada correcta, con el email.
- `refused dashboard access` — autenticado pero **no** autorizado, con email y grupos.
  Es el evento que alguien irá a buscar después de un incidente.
- `rejected request with bad CSRF token` — token CSRF inválido.
- `dex API call failed` — la llamada gRPC que falló y por qué.

---

## 14. Estado y siguiente paso

Fase 1 entregada y probada de extremo a extremo contra un Dex real: el login OIDC
completo, un usuario autenticado sin el grupo de administración recibiendo `403`, y
las cinco vistas renderizando datos de la API.

Lo que sigue, en orden, está en `TODO.md`:

- **Fase 2** — escritura de bajo riesgo: clientes OAuth2, usuarios locales y revocación
  de refresh tokens. Bloqueada por la identidad de los tokens de la API (§9). Es donde
  entra htmx y donde la CSP necesitará `script-src`.
- **Fase 3** — conectores. La configuración es un blob JSON con esquema distinto por
  tipo: editor con validación, **no** un generador de formularios genérico.
- **Fase 4** — operación: métricas, salud, visor de intentos de login fallidos.
