# dex-dashboard

Panel de administración para un servidor dex: enseña su estado y, a quien tenga
permiso de escritura, le deja cambiarlo.

> **Cómo funciona por dentro** — arquitectura, flujo de autenticación, sesiones,
> operación y diagnóstico: [documentacion/dashboard-administracion.md](../../documentacion/dashboard-administracion.md).

Es un **binario aparte** de dex a propósito: dex es el proveedor de identidad, y un
fallo en una interfaz de gestión no debe ser un fallo del IdP. El panel habla con
dex por la API gRPC, guarda el token de administración en el servidor y autentica a
sus propios usuarios contra el mismo dex.

## Qué hace

| Vista | Qué enseña | Qué se puede cambiar (con escritura) |
| ----- | ---------- | ------------------------------------ |
| Overview | versión de dex, número de clientes, usuarios locales y conectores, y tu nivel de acceso | — |
| Clients | clientes OAuth2, su tipo y sus redirect URIs | crear, editar, borrar |
| Connectors | conectores configurados (id, tipo, nombre) | crear, editar, borrar, recargar la configuración, cerrar las sesiones de un conector |
| Local users | el password DB de dex, con los grupos de cada usuario | crear, editar, borrar |
| Sessions | de un usuario buscado por `sub`: identidad, segundos factores, consentimientos, navegadores y refresh tokens | revocar tokens, cerrar navegadores, retirar consentimientos, quitar un segundo factor, borrado RGPD |
| Status | salud y métricas de dex | — |
| Discovery | el documento de discovery de dex | — |

Además, `/export` descarga la configuración en YAML. La tabla completa de rutas
está en la [documentación](../../documentacion/dashboard-administracion.md#12-rutas).

## Permisos

- **Entrar**: `admin.groups` o `admin.emails`.
- **Escribir**: `admin.writeGroups` o `admin.writeEmails`. Leer no implica escribir.
  **Si las dos se dejan vacías, el panel es de solo lectura para todo el mundo**, que
  es el valor por defecto.
- Las listas se evalúan en cada petición: quitar a alguien de `writeGroups` surte
  efecto en su siguiente clic, aunque su sesión siga abierta.
- Las acciones destructivas (borrar, revocar o cerrar todo, borrado RGPD, quitar un
  segundo factor, exportar) piden además un login reciente, de hace menos de
  `admin.reauthWindow` (15 min por defecto). Si es más antiguo, la página de
  confirmación (`GET`) manda a volver a entrar en dex, y un `POST` directo recibe `403`.

## Qué no es

La vista **Local users** lista el password DB de dex y nada más. Los usuarios que
entran por Keystone, LDAP, GitHub o cualquier otro conector viven en ese proveedor;
dex no los crea ni los borra, así que no se gestionan desde aquí.

## Arrancarlo

```sh
go build ./cmd/dex-dashboard
./dex-dashboard --config dashboard.yaml
```

Parte de [config.example.yaml](config.example.yaml). Antes de arrancar tienen que
cuadrar tres cosas:

1. **La API gRPC de dex está activada** y accesible en `dex.grpcAddress`.
2. **El panel está registrado como cliente en dex**, con `<baseURL>/callback` entre
   sus `redirectURIs`.
3. **`admin.groups` o `admin.emails` está definido.** Sin ninguno, el panel se niega
   a arrancar: un panel de administración que deja entrar a cualquier usuario
   autenticado no tiene puerta.

`baseURL` puede llevar ruta (`https://sso.example.com/dex-dashboard`): el panel sirve
entonces todas sus páginas bajo ella, y `/healthz` y `/readyz` responden también en la
raíz para las sondas. El cliente registrado en dex tiene que llevar
`<baseURL>/callback` con esa ruta.

La vista de conectores necesita además el feature flag `api_connectors_crud` de dex
(`DEX_API_CONNECTORS_CRUD=true`); sin él, esa vista avisa del flag en lugar de
romper la página entera.

## Notas de seguridad

- El token de administración gRPC no sale de este proceso. El navegador solo tiene un
  id de sesión opaco.
- Las sesiones viven en memoria salvo que se configure `valkey`: entonces se
  comparten entre réplicas del panel y sobreviven a un reinicio. **Quien pueda
  escribir en ese Valkey puede darse acceso de administrador**, porque la sesión lleva
  el correo y los grupos de los que salen los permisos: autentica la conexión.
- Una sesión dura como mucho `admin.sessionTTL` (8 h) y caduca tras `admin.idleTTL`
  (1 h) sin uso.
- Las cookies de sesión son `HttpOnly`, `SameSite=Lax`, y `Secure` siempre que
  `baseURL` sea HTTPS.
- Todo formulario que escribe, y el logout, va por `POST` con token CSRF.
- Los inicios de sesión están limitados a 10 por minuto y dirección; con Valkey, el
  límite es común a todas las réplicas. `trustForwardedFor` hace que cuente la
  dirección de `X-Forwarded-For`: actívalo solo si un proxy de confianza pone esa
  cabecera en todas las peticiones. Si no, cualquiera la falsea y estrena contador en
  cada intento.
- Un login rechazado queda en el log con la identidad rechazada.

## Auditoría

La API gRPC de dex autentica **tokens, no personas**. Con `grpc.tokens` cada token
lleva un nombre, y dex lo registra como `caller`; el panel manda además en cada
llamada la cabecera `x-dex-actor` con el administrador autenticado. Dex registra las
dos cosas junto a cada operación que cambia estado:

```text
msg="gRPC API call" method=DeleteConnector caller=dashboard actor=jane@example.com
```

Dale al panel su propio token con nombre (`{name: dashboard, token: …}` en
`grpc.tokens`) y pon ese mismo valor en `dex.token`: así el log distingue lo que hizo
el panel de lo que hizo cualquier otro cliente, y se le puede retirar el acceso sin
tocar a los demás. El token único de siempre (`grpc.token`) sigue valiendo y sale como
`caller=default`.

Dex **no verifica** `actor`: es un cliente que ya tiene poder total diciendo quién
pidió la acción.
