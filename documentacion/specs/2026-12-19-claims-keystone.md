# Claims de Keystone configurables por cliente

- **Fecha:** 2026-12-19
- **Estado:** diseño, pendiente de aprobación

## Para qué

Las aplicaciones que entran por el conector Keystone necesitan saber más del usuario
que lo que dex emite hoy (`sub`, `email`, `groups`, `name`). En concreto, Commvault
identifica al usuario por un email con forma de UPN (`<id de usuario>@<id de
dominio>.commvault`) y no por su correo real. Otras aplicaciones necesitan el dominio y
los roles de OpenStack, y alguna puede necesitar el propio token de Keystone para
llamar a la API de OpenStack en nombre del usuario.

Todo eso tiene que poder **configurarse por cliente**: lo que necesita Commvault no
debe cambiar los tokens de las demás aplicaciones.

## Objetivos

- Claims nuevos: `keystone_user_id`, `domain_id`, `domain_name`, `roles`, `upn` y
  `openstack_token`.
- Por cliente: la plantilla del UPN, si el claim `email` lleva el UPN, y si recibe
  `openstack_token`.
- Funciona igual con el login por formulario, el SSO (`keystoneSSO`), el password grant,
  el token exchange y el refresh.

## Fuera de alcance

- Editar esta configuración desde el panel o la API gRPC: exige campos nuevos en el
  almacenamiento de clientes y en el proto. Ahora va en el fichero de configuración.
- Renovar `openstack_token` en el refresh. Pedir un token nuevo a Keystone exige la
  contraseña del usuario, que dex no guarda.
- Claims extra para otros conectores. El mecanismo es genérico, pero solo Keystone los
  rellena.

## Lo que no puede pasar

- Que un cliente sin configuración reciba claims nuevos: sus tokens no cambian.
- Que el token de Keystone quede guardado en tablas de larga vida (`refresh_token`,
  `offline_session`, `user_identity`).
- Que un claim extra pise un claim estándar (`sub`, `iss`, `aud`, `exp`, `email`…).

## Enfoques

| Enfoque | Qué supone | Decisión |
| --- | --- | --- |
| **A. Campo genérico `Extra` en los claims guardados** | Una columna JSON nueva en `auth_request`, `auth_code`, `refresh_token` y `user_identity`, en todos los backends. El emisor de tokens no sabe nada de Keystone | **Elegido** |
| B. Reutilizar `ConnectorData` | Sin migraciones, pero la emisión de tokens depende del conector al firmar y hay que leer dos formatos de datos guardados | Descartado |
| C. Seis campos fijos en `storage.Claims` | Seis columnas por tabla y regla fija en el código para un cliente concreto | Descartado |

## Diseño

### 1. Datos

- `connector.Identity` y `storage.Claims` ganan `Extra map[string]any`: claims
  adicionales que aporta el conector, ya con su nombre final (`domain_id`, `roles`…).
- `tokens.ClaimsFromIdentity` e `IdentityFromClaims` lo copian. Son el único sitio
  donde se convierte una identidad en claims y al revés, así que cubren todos los
  grants. `sessionlogin.go` construye los claims a mano y hay que añadirlo allí.
- Persistencia de `Extra`:
  - SQL: columna `claims_extra` (`bytea`/`blob`, JSON) en las cuatro tablas, con su
    migración y valor por defecto vacío.
  - ent: `field.JSON("claims_extra", map[string]any{})` opcional en los cuatro
    esquemas, y regenerar con `make generate-ent`.
  - etcd y kubernetes: campo `extra` en sus tipos, con `omitempty`.
  - memoria: no necesita cambios.
  - Las filas antiguas, sin la columna, se leen como `Extra` vacío.

### 2. El conector Keystone

Rellena `Extra` en `Login`, `TokenIdentity` y `Refresh`:

| Claim | De dónde sale |
| --- | --- |
| `keystone_user_id` | `token.user.id` (el id real, aunque `userIDKey` sea `email` o `username`) |
| `domain_id`, `domain_name` | `token.user.domain` |
| `roles` | `getUserRoles` (`role_assignments`), con el formato que ya usa `fetchRoles`: `rol@proyecto` |
| `openstack_token` | El token del usuario: en `Login` el que acaba de emitir Keystone, en `TokenIdentity` el que se presenta. `Refresh` no lo pone |

Los roles solo se piden a Keystone si el bloque `keystoneClaims` está configurado para
ese conector, para no añadir una llamada a cada login de quien no lo usa. El conector
lo sabe por una opción que le pasa `cmd/dex` al abrirlo. Un fallo al leer los roles no
tumba el login: se registra y el claim queda vacío, igual que hace hoy `fetchRoles`.

### 3. Configuración

```yaml
keystoneClaims:
  connectorID: keystone            # el conector cuyos claims extra se emiten
  clients:
    commvault-client:
      upn: "{keystone_user_id}@{domain_id}.commvault"
      emailFromUPN: true
      openstackToken: false
```

- Sin el bloque, nada cambia: `Extra` se guarda, pero no se emite.
- Con el bloque, **todos** los clientes que entran por `connectorID` reciben
  `keystone_user_id`, `domain_id`, `domain_name` y `roles`.
- Solo los clientes listados en `clients` reciben lo demás:
  - `upn`: plantilla con `{campo}` sobre las claves de `Extra`. Si falta algún campo de
    la plantilla, no se emite el UPN.
  - `emailFromUPN`: el claim `email` lleva el UPN cuando lo hay. Requiere el scope
    `email`, igual que el email normal.
  - `openstackToken`: desactivado por defecto.
- Validación al arrancar, como en `keystoneSSO`: `connectorID` obligatorio,
  `emailFromUPN` exige `upn` y una plantilla sin llaves cerradas no arranca.

### 4. Emisión (`tokens.Issuer.signToken`)

Es el único sitio que conoce a la vez el cliente (`auth.Client.ID`) y el conector
(`auth.ConnectorID`). Si el conector es el de `keystoneClaims`:

1. Copia al token las claves comunes de `Extra`, y `openstack_token` solo si el cliente
   lo tiene activado.
2. Calcula el `upn` si el cliente tiene plantilla y, con `emailFromUPN`, lo pone en
   `email`.
3. Ninguna clave de `Extra` sobrescribe un claim estándar. Se construye el token
   estándar, se pasa a mapa y solo se añaden las claves que no estén ya.

Se aplica igual al ID token y al access token, porque los firma la misma función.

### 5. Dónde no se guarda el token de Keystone

`openstack_token` se quita de `Extra`:

- al crear o rotar el refresh token y la sesión offline (`tokens/refresh_store.go`);
- al guardar la identidad del usuario (`useridentity.RecordLogin`).

Sí pasa por `auth_request` y `auth_code`, que viven minutos y se borran al canjear el
código. En consecuencia, un token emitido por refresh, por login desde sesión o por SSO
de sesión no lleva `openstack_token`, y la documentación lo dice.

## Tests

- `tokens`: tabla de emisión. Cliente sin configuración (sin claims nuevos), cliente
  listado (UPN, email con UPN, `openstack_token` solo con la opción), claim estándar no
  pisado y plantilla con un campo ausente.
- Conformidad de almacenamiento (`storage/conformance`): `Extra` se guarda y se lee en
  las cuatro entidades y en todos los backends.
- Refresh: el refresh token guardado no contiene `openstack_token`, y el token
  refrescado tampoco.
- Conector: `Extra` en `Login`, `TokenIdentity` y `Refresh` contra el Keystone falso de
  `keystone_test.go`.
- En vivo contra `Ejemplos/keystone`: login por formulario y por SSO con un cliente
  configurado como Commvault, comprobando el ID token decodificado.
- Cada test nuevo se sabotea una vez.

## Lo que se deja al implementador

- La forma exacta del sustituto de plantillas (basta con `strings.NewReplacer`).
- Los nombres de tipos y funciones internas.
- Cómo pasa `cmd/dex` al conector la opción de pedir roles.
