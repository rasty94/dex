# Keystone local para probar el conector

Un Keystone 30.0.0 (OpenStack 2026.2) en un contenedor, con SQLite y las políticas de
serie, para probar el conector de dex contra un Keystone de verdad en lugar de los mocks
de `connector/keystone/keystone_test.go`. No es un despliegue: sin TLS, sin memcached y
con contraseñas conocidas.

```sh
docker compose up -d --build   # la primera vez tarda: instala Keystone con pip
docker compose ps              # "healthy" cuando ha terminado de sembrar
```

Keystone queda en `http://127.0.0.1:5050` (API en `/v3`). Es el 5050 y no el 5000
porque en macOS el 5000 lo ocupa el receptor AirPlay.

`docker compose restart` conserva los datos; `docker compose down` y `up` empiezan de
cero y vuelven a sembrar.

## Lo que trae sembrado

| Usuario       | Contraseña  | Para qué                                                                 |
| ------------- | ----------- | ------------------------------------------------------------------------ |
| `admin`       | `admin-pass`| El admin de `keystone-manage bootstrap`.                                 |
| `dex-service` | `dex-pass`  | El usuario de servicio del conector: `reader` con scope de sistema, la opción A de [la documentación](../../documentacion/keystone_connector.md). |
| `ana`         | `ana-pass`  | Correo `ana@example.com`, grupos `developers` y `admins`, rol `member` en el proyecto `demo`. |
| `totp`        | `totp-pass` | Correo `totp@example.com`, grupo `developers`, con TOTP y la regla MFA `password,totp`. |

El secreto TOTP es fijo, `JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP` (base32), para poder
calcular el código desde fuera. Cualquier app de autenticación que acepte el secreto a
mano sirve.

## Tests de integración

```sh
DEX_KEYSTONE_URL=http://127.0.0.1:5050 go test ./connector/keystone/ -run RealKeystone -v
```

Sin `DEX_KEYSTONE_URL` se saltan, así que `go test ./...` sigue funcionando sin el
contenedor. Las credenciales del usuario de servicio y el secreto TOTP se pueden
cambiar con `DEX_KEYSTONE_ADMIN_USER`, `DEX_KEYSTONE_ADMIN_PASS` y
`DEX_KEYSTONE_TOTP_SECRET`; por defecto son los de esta siembra.

## Con dex

Desde el dex de `Ejemplos/dashboard`, que corre en otra red de Docker, Keystone se
alcanza en `http://host.docker.internal:5050`:

```yaml
connectors:
    - type: keystone
      id: keystone
      name: Keystone
      config:
          keystoneHost: http://host.docker.internal:5050
          domain: default
          keystoneUsername: dex-service
          keystonePassword: dex-pass
```

## Lo que ya ha destapado

- **El refresh fallaba con el usuario de servicio que recomienda la documentación.** El
  conector pedía su token sin scope, y con las políticas de serie de 2026.2 un token sin
  scope no puede leer usuarios ni grupos: `GET /v3/users/{id}` daba 403. Ahora lo pide
  con scope de sistema y, si Keystone se lo niega, sin scope. Keystone contesta 401
  igual a «sin rol de sistema» que a «contraseña mala», así que no hay forma de
  distinguirlos: una contraseña mala cuesta una petición más y falla como siempre.
- **Para que Keystone pida el TOTP no basta con la credencial.** Hacen falta además
  `--enable-multi-factor-auth` y una regla `--multi-factor-auth-rule password,totp` en
  el usuario. Y la credencial se crea con el secreto tal cual
  (`openstack credential create --type totp <usuario> <secreto>`), no con un JSON.
