# Análisis del Conector Keystone en Dex

> Versión de este fork: `ghcr.io/rasty94/dex:latest`
> Actualizado: 2026-02-25

---

## Integración

El conector de Keystone está implementado en `connector/keystone/keystone.go`.
Funciona como `PasswordConnector`, `RefreshConnector` y `TokenIdentityConnector`, lo que significa que puede:

- Autenticar con usuario/contraseña (con soporte opcional de **TOTP/MFA**)
- Refrescar tokens
- **Validar tokens Keystone existentes** (Token Exchange / TokenIdentity)

La integración se realiza a través de la API v3 de Keystone.

---

## Flujos de Autenticación

### 1. Login con usuario/contraseña (sin MFA)

```
Cliente → Dex → POST /v3/auth/tokens (user+pass) → Keystone
Keystone → 201 Created + X-Subject-Token
Dex → GET /v3/users/{id} (con admin token) → obtiene email
Dex → GET /v3/users/{id}/groups → obtiene grupos
Dex → ID Token JWT firmado → Cliente
```

### 2. Login con TOTP/MFA (flujo en dos pasos)

Cuando Keystone tiene MFA habilitado para el usuario:

```
Paso 1 — Credenciales:
  Cliente → Dex → POST /v3/auth/tokens (user+pass)
  Keystone → 401 + header "Openstack-Auth-Receipt: <receipt>"
  Dex → renderiza formulario TOTP al usuario

Paso 2 — Código TOTP:
  Usuario introduce código de su app autenticadora
  Cliente → Dex → POST (totp_code + receipt)
  Dex → POST /v3/auth/tokens (methods:[totp], receipt: <receipt>)
  Keystone → 201 Created + X-Subject-Token
  Dex → obtiene email y grupos → ID Token JWT → Cliente
```

**El `receipt` es el identificador de sesión MFA** emitido por Keystone en el primer paso. Dex lo guarda en un campo oculto del formulario y lo reenvía en el segundo paso.

### 3. Validación de Token Existente (TokenIdentity)

Permite que un cliente presente un token Keystone válido directamente a Dex (útil para Token Exchange):

```
Cliente → Dex (subjectToken=<keystoneToken>)
Dex → GET /v3/auth/tokens (X-Auth-Token: adminToken, X-Subject-Token: userToken)
Keystone → 200 OK + datos del usuario
Dex → ID Token JWT → Cliente
```

### 3b. SSO desde un panel que ya tiene el token (`keystoneSSO`)

Sirve para que un panel que ya tiene el token de Keystone del usuario abra
aplicaciones que usan Dex sin pedirle las credenciales otra vez; por ejemplo, abrir el
portal de Commvault desde el panel sin un segundo login. Vive en `server/authflow`.

```text
Panel ──POST {token, return_to}──▶ Dex /sso/keystone ──Set-Cookie + 303──▶ return_to
App   ──OIDC normal──▶ Dex /auth ──cookie──▶ TokenIdentity ──▶ code ──▶ App
```

```yaml
keystoneSSO:
  connectorID: keystone                                # conector al que aplica
  allowedOrigins: ["https://panel.example.com"]        # Origin exacto del panel
  allowedRedirects: ["https://app.example.com/portal/"] # prefijos https; terminan en "/"
```

El panel tiene que hacer una navegación de primer nivel, no un `fetch`, para que la
cookie quede en el navegador:

```html
<form method="post" action="https://dex.example.com/dex/sso/keystone" target="_blank">
  <input type="hidden" name="token"     value="{X-Auth-Token del usuario}">
  <input type="hidden" name="return_to" value="https://app.example.com/portal/">
</form>
```

| Comprobación de `POST /sso/keystone` | Si falla |
| --- | --- |
| Bloque `keystoneSSO` configurado | `404` |
| Método `POST` | `405` |
| `Origin` en `allowedOrigins` (evita login CSRF) | `403` |
| `return_to` https, mismo host y con la ruta de un valor de `allowedRedirects` como prefijo (evita redirección abierta) | `400` |
| Keystone acepta el token | `401`, sin cookie |

Si todo va bien, el token se guarda en la cookie `dex_keystone_sso` (`HttpOnly`,
`SameSite=Lax`, `Secure` si el issuer es https y solo para `{issuer}/auth`), que es
una cookie de sesión del navegador. A partir de ahí:

- En `/auth`, si la petición trae la cookie, Dex va directo al conector configurado y
  no enseña el selector. Si el cliente pide otro conector con `connector_id`, se
  respeta lo que pide.
- En `/auth/{connectorID}`, Dex vuelve a validar el token y completa el login sin el
  formulario. La salida es la misma que la del login con contraseña, así que si hay
  autenticadores MFA o pantalla de consentimiento, se aplican igual. Para que no se
  vea «Grant Access», hay que poner `oauth2.skipApprovalScreen: true`.
- Si Keystone rechaza el token, Dex borra la cookie y enseña el formulario de siempre.
- Con `prompt=login` no se usa el atajo: el cliente ha pedido una reautenticación de
  verdad.
- No se crea sesión de Dex. Quien manda es Keystone.

**Límites:**

- El token va en claro dentro de la cookie. Lo protegen `HttpOnly`, `Secure` y el
  `Path`.
- Con `cacheTTL`, `TokenIdentity` sirve la identidad desde la caché. Un token revocado
  en Keystone sigue abriendo sesión hasta que caduca su entrada de caché, como ya pasa
  con el token exchange.
- Los claims son los del login normal: no añade claims propios de Keystone.

### 3c. Claims de Keystone por cliente (`keystoneClaims`)

Las aplicaciones pueden recibir el dominio, los roles y el id real de Keystone del
usuario y, si se configura por cliente, un UPN y el propio token de Keystone.

```yaml
keystoneClaims:
  connectorID: keystone
  clients:
    commvault-client:
      upn: "{keystone_user_id}@{domain_id}.commvault"
      emailFromUPN: true
    otra-app:
      openstackToken: true
```

| Claim | Quién lo recibe | De dónde sale |
| --- | --- | --- |
| `keystone_user_id` | Todos los clientes del conector | El id real del usuario, aunque `userIDKey` sea `email` |
| `domain_id`, `domain_name` | Todos | El dominio del usuario en el token de Keystone |
| `roles` | Todos, solo con `fetchRoles: true` en el conector | `role_assignments`, con el formato `rol@proyecto` |
| `upn` | Clientes con `upn` | La plantilla, con `{clave}` sobre los claims anteriores |
| `email` con el UPN | Clientes con `emailFromUPN` y el scope `email` | El `upn` |
| `openstack_token` | Clientes con `openstackToken: true` | El token de Keystone del login o el del panel (SSO) |

- Sin el bloque, los tokens no cambian. Los clientes que no aparecen en `clients`
  reciben solo los cuatro primeros claims.
- Los claims van en el ID token y en el access token. Ninguno sustituye a un claim
  estándar (`sub`, `iss`, `email`…).
- Si a la plantilla del UPN le falta algún valor, no se emite el UPN y `email` conserva
  el correo real.
- **`openstack_token` solo viaja en el login.** No se guarda con el refresh token ni
  con la identidad del usuario, así que un token obtenido por refresh o por sesión ya
  abierta no lo lleva. Quien lo active está dando a esa aplicación la llave de la API de
  OpenStack con los permisos del usuario hasta que el token caduque.
- Los roles se piden con el token del usuario de servicio del conector: el del usuario
  no puede listar asignaciones con las políticas de serie. Si la petición falla, el
  login sigue sin `roles`.
- Dex no arranca si falta `connectorID`, si `emailFromUPN` no tiene `upn` o si la
  plantilla tiene llaves sin cerrar.

### 4. Refresco de Token (Refresh)

```
Cliente → Dex (refresh_token)
Dex → admin_token → GET /v3/users/{id} (verifica que el usuario sigue existiendo)
Dex → nuevo ID Token → Cliente
```

---

## Parámetros de Configuración

```yaml
connectors:
    - type: keystone
      id: keystone
      name: Keystone
      config:
          # URL base de Keystone (sin /v3)
          keystoneHost: https://keystone.example.com:5000

          # Dominio: puede ser el UUID del dominio, "default", o el nombre del dominio
          domain: default

          # Credenciales del usuario de servicio (admin/reader con system scope)
          keystoneUsername: dex-service
          keystonePassword: <contraseña-segura>

          # [Opcional] Cómo derivar el UserID del token Keystone.
          # Valores: "email" (por defecto: UUID SHA1 del email) o "name" (UUID SHA1 del username)
          # Si no se especifica, se usa el ID nativo de Keystone.
          userIDKey: email

          # [Opcional] Dominio multi-tenant: si se activa, el campo "domain"
          # se muestra en el formulario de login y el usuario puede introducir el suyo.
          # showDomain: true

          # [Opcional] Cache de identidades por token, para no revalidar contra
          # Keystone en cada petición mientras el token siga siendo el mismo.
          # cacheTTL: "5m"

          # [Opcional] Sin cacheTTL no hay caché de ninguna clase: cacheShared
          # por sí solo no activa nada, solo decide DÓNDE vive la caché si ya
          # existe. Con cacheShared: true y el bloque valkey.address del propio
          # dex.yaml configurado, la caché va a Valkey y las réplicas de dex se
          # la reparten en vez de revalidar cada una por su cuenta. Sin
          # cacheShared (o sin valkey.address), la caché es local al proceso,
          # como siempre.
          # cacheShared: true
```

### Caché de identidades y datos personales

Lo que la caché guarda por token es **correo y grupos: datos personales**, no el
token en claro. La clave con la que se indexa es un hash SHA-256 del token, nunca
el token mismo — ni en Valkey ni en la caché local aparece el valor que un
usuario podría reutilizar para autenticarse.

Un `cacheTTL` que no se puede interpretar como duración, o que no es positivo, hace
que el conector no se abra, con un error que dice qué valor no entendió, en vez de
funcionar sin caché en silencio. Lo mismo con `cacheShared: true` sin
`valkey.addresses` en `dex.yaml`: pedir una caché compartida y obtener en silencio una
local por proceso es justo el tipo de diferencia que solo se descubre en un incidente.

> **Ojo: que el conector no se abra no siempre para dex.** Con el feature flag
> `continue_on_connector_failure`, que viene **encendido** por defecto, dex registra
> `server: Failed to open connector` a nivel `ERROR` y **arranca sin Keystone**: el
> resto de conectores sigue funcionando y el login por Keystone desaparece de la
> pantalla. Para que un error de configuración del conector impida arrancar, poner
> `DEX_CONTINUE_ON_CONNECTOR_FAILURE=false`. Comprobado con `cacheTTL: "5min"`: con el
> flag por defecto dex arranca y deja el error en el log; con `false` sale con
> `invalid cacheTTL "5min"`.

### Qué pasa si Valkey deja de responder

Con `cacheShared: true`, si Valkey se cae o deja de responder mientras dex está
sirviendo, cada lectura de la caché falla y se trata como si la entrada no
existiera: es un **fallo abierto**, un simple fallo de caché. El login sigue su
curso normal y Keystone recibe exactamente el tráfico que habría recibido sin
caché — nada se rechaza ni se bloquea por esto. Cada llamada a Valkey lleva un
plazo de 2 segundos, así que un almacén que ha dejado de contestar no alarga los
logins más que ese margen.

Fallar abierto no es fallar en silencio: esas lecturas se cuentan aparte, en
`keystone_token_cache_lookups_total{result="error"}`, y no como `result="miss"`.
La diferencia importa porque un Valkey caído produce el 100 % de fallos de caché
y, contado como acierto que no hubo, se ve exactamente igual que una racha de
tokens nuevos mientras cada login está pagando el viaje entero a Keystone.

Lo que el servidor de Valkey tiene que cumplir —empezando por
`maxmemory-policy: noeviction`— está en [valkey.md](valkey.md).

### Parámetros opcionales de TOTP

No hay configuración adicional para activar TOTP. El conector detecta automáticamente si Keystone responde con un `401 + Openstack-Auth-Receipt`. En ese caso:

1. Muestra el formulario de TOTP al usuario
2. El usuario introduce el código de su app autenticadora (Google Authenticator, FreeOTP, etc.)
3. Dex completa la autenticación con el receipt

---

## Permisos Requeridos en OpenStack

Para que el conector funcione correctamente se necesita un **usuario de servicio** con los siguientes permisos sobre la API v3 de Keystone:

| Operación                 | Endpoint                    | Policy key                      |
| ------------------------- | --------------------------- | ------------------------------- |
| Autenticarse (self)       | `POST /v3/auth/tokens`      | `identity:create_token`         |
| Validar token de usuario  | `GET /v3/auth/tokens`       | `identity:validate_token`       |
| Leer detalles del usuario | `GET /v3/users/{id}`        | `identity:get_user`             |
| Listar grupos del usuario | `GET /v3/users/{id}/groups` | `identity:list_groups_for_user` |

### Opción A — Menor privilegio (recomendada)

```bash
# Crear usuario de servicio
openstack user create dex-service --password <pass> --domain default

# Asignar rol "reader" con scope de sistema
openstack role add --user dex-service --system all reader
```

Con `reader` + `system_scope:all` se satisfacen las operaciones 2, 3 y 4. El conector
pide el token del usuario de servicio **con scope de sistema**: con las políticas de
serie de Keystone 2026.2, un token sin scope recibe `403` en `GET /v3/users/{id}` aunque
el usuario tenga `reader` de sistema. Si la cuenta no tiene rol de sistema (despliegues
antiguos, con un rol de proyecto), Keystone niega ese scope y el conector repite la
petición sin scope, como hacía antes. Con una credencial de aplicación
(`appcred:<id>`) no se pide scope: la credencial ya lleva el suyo.

> ⚠️ El endpoint `POST /v3/auth/tokens` no suele requerir privilegios especiales para autenticación propia — está fuera de las políticas regulares en la mayoría de deployments Keystone.

### Opción B — Admin (más permisivo)

```bash
openstack role add --user dex-service --system all admin
```

Satisface todas las operaciones sin restricciones. Usar solo si Opción A no funciona en tu versión de Keystone.

### ⚠️ Advertencia sobre el rol `service`

Si solo se asigna el rol `service` al usuario de Dex, **fallarán** las llamadas `GET /v3/users/{id}` y `GET /v3/users/{id}/groups` porque `rule:service_role` no está incluido en las políticas `identity:get_user` ni `identity:list_groups_for_user` en la mayoría de configuraciones estándar.

---

## Activar TOTP en OpenStack

Para activar TOTP para un usuario en Keystone:

```bash
# 1. Activar el método TOTP en Keystone (keystone.conf)
# [auth]
# methods = password,token,totp

# 2. Crear la credencial TOTP: el secreto base32 va tal cual, no en un JSON
openstack credential create --type totp <usuario> <secreto_base32>

# 3. Exigir los dos factores en el usuario. Sin la regla, Keystone acepta la
#    contraseña sola y no pide el TOTP
openstack user set <usuario> \
  --enable-multi-factor-auth \
  --multi-factor-auth-rule password,totp

# 4. El usuario configura su app con el mismo secreto (o un QR generado con él)
```

Con la regla puesta, Keystone devuelve `401 + Openstack-Auth-Receipt` cuando el usuario
se autentica solo con contraseña, y Dex lo detecta automáticamente. Es lo que siembra
`Ejemplos/keystone/seed.sh` y lo que comprueba `TestRealKeystoneTOTP`.

---

## Policy de Keystone Ajustada para Dex

Ver `documentacion/policy_modificado.yml` para la política completa ajustada.
Ver `documentacion/Permisos base keystone.md` para el análisis detallado de reglas.
