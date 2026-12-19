# Claims de Keystone configurables por cliente — plan de implementación

> **Para agentes:** usar superpowers:executing-plans (o subagent-driven-development)
> tarea a tarea. Los pasos llevan casillas (`- [ ]`).

**Objetivo:** que dex emita `keystone_user_id`, `domain_id`, `domain_name`, `roles`,
`upn` y `openstack_token` según una configuración por cliente.

**Arquitectura:** el conector deja los datos en un campo genérico `Extra` de la
identidad. `Extra` viaja en `storage.Claims` por todos los backends, y el emisor de
tokens decide al firmar qué recibe cada cliente. `openstack_token` se elimina antes de
guardar cualquier fila de larga vida.

**Stack:** Go, ent (`make generate-ent`), SQL con migraciones propias, etcd y CRDs de
kubernetes.

**Diseño:** [2026-12-19-claims-keystone.md](2026-12-19-claims-keystone.md)

## Restricciones globales

- Nombres de claim exactos: `keystone_user_id`, `domain_id`, `domain_name`, `roles`,
  `upn`, `openstack_token`.
- Configuración: `keystoneClaims.connectorID`, `keystoneClaims.clients.<id>.upn`,
  `.emailFromUPN` y `.openstackToken`.
- Sin el bloque `keystoneClaims`, los tokens no cambian en nada.
- `openstack_token` nunca se guarda en `refresh_token` ni en `user_identity`.
- Código, comentarios y tests en inglés; commits en español sin tildes, con prefijo
  convencional. Antes de cada commit: `go test` del paquete y `pre-commit run --files`.
- Cada test nuevo se sabotea una vez (revertir el arreglo y comprobar que falla por lo
  que importa).
- `Extra` es `map[string]any`. Tras pasar por JSON (SQL, etcd, k8s), un `[]string` vuelve
  como `[]any`. Los tests de almacenamiento usan valores nativos de JSON (`string`,
  `[]any`, `bool`) y nadie compara `Extra` con `[]string` tras leerlo.

## Puntos de revisión

1. Un cliente con `emailFromUPN` cuyo usuario no tiene `domain_id`: el UPN no se emite y
   `email` conserva el correo real (no se vacía).
2. `Extra` con una clave estándar (`email`, `sub`): no pisa el claim estándar.
3. Refresh de un token emitido con `openstack_token`: el token refrescado no lo lleva y
   la fila guardada tampoco.
4. Filas antiguas sin `claims_extra` (sqlite con datos previos): se leen sin error y con
   `Extra` vacío.
5. Cliente con `openstackToken: true` y login por sesión ya abierta: no hay token y no
   se emite el claim, sin error.

---

### Tarea 1: `Extra` en la identidad y en los claims

**Ficheros:**
- Modificar: `connector/connector.go` (`Identity`), `storage/storage.go:264` (`Claims`)
- Modificar: `server/tokens/refresh_store.go:112-135` (`IdentityFromClaims`,
  `ClaimsFromIdentity`) y `:232-236` (rotación: copiar también `Extra`)
- Modificar: `server/authflow/sessionlogin.go:83` (copiar `ui.Claims.Extra`)
- Modificar: `server/authflow/finalize.go:51`. Construye los claims a mano y es el
  camino del formulario, del callback y del SSO: copiar `identity.Extra`.
- Test: `server/tokens/refresh_store_test.go`

**Interfaces:**
- Produce: `connector.Identity.Extra map[string]any`, `storage.Claims.Extra map[string]any`.

- [ ] **Paso 1:** test `TestClaimsIdentityRoundTripKeepsExtra`: `ClaimsFromIdentity`
      de una identidad con `Extra{"domain_id":"d1"}` da `Claims.Extra["domain_id"]=="d1"`,
      e `IdentityFromClaims` lo devuelve igual.
- [ ] **Paso 2:** `go test ./server/tokens -run RoundTripKeepsExtra`, que falla al
      compilar.
- [ ] **Paso 3:** añadir los campos y copiarlos en las dos funciones, en la rotación, en
      `finalize.go` y en `sessionlogin.go`.
- [ ] **Paso 4:** `go build ./... && go test ./server/...`, que pasa.
- [ ] **Paso 5:** commit `feat(storage): campo extra en los claims de identidad`.

### Tarea 2: persistir `Extra` en todos los backends

**Ficheros:**
- SQL: `storage/sql/migrate.go` (migración nueva al final: `alter table <t> add column
  claims_extra bytea;` para `auth_request`, `auth_code`, `refresh_token` y
  `user_identity`) y `storage/sql/crud.go` (insertar, actualizar y leer `claims_extra` en
  las cuatro entidades con `encoder`/`decoder`; un `NULL` se lee como `nil`).
- ent: `storage/ent/schema/{authrequest,authcode,refreshtoken,useridentity}.go`, con
  `field.JSON("claims_extra", map[string]any{}).Optional()`. Después `make
  generate-ent`, los setters `SetClaimsExtra` en `storage/ent/client/*.go` y la lectura
  en `storage/ent/client/types.go`.
- etcd: `storage/etcd/types.go:214-245`, campo `Extra map[string]any
  \`json:"extra,omitempty"\``.
- kubernetes: `storage/kubernetes/types.go:354-385`, el mismo campo.
- Test: `storage/conformance/conformance.go`.

**Interfaces:**
- Consume: `storage.Claims.Extra` (tarea 1).

- [ ] **Paso 1:** en `testAuthRequestCRUD`, `testAuthCodeCRUD`,
      `testRefreshTokenCRUD` y `testUserIdentityCRUD`, crear con
      `Extra: map[string]any{"domain_id": "d1", "roles": []any{"member@demo"}}` y
      comprobar que se lee igual. En las tres que tienen `Update`, cambiar `Extra` y
      comprobar que el cambio persiste.
- [ ] **Paso 2:** `go test ./storage/memory ./storage/sql/... ./storage/ent/...`, que
      falla en sql y ent.
- [ ] **Paso 3:** implementar la persistencia backend por backend.
- [ ] **Paso 4:** `go test ./storage/...`. Pasan memory, sqlite y ent-sqlite; postgres,
      mysql y etcd se saltan sin sus variables y corren en CI.
- [ ] **Paso 5:** test de regresión para el punto de revisión 4: una base sqlite creada
      con las migraciones anteriores y una fila de `refresh_token` se migra y se lee con
      `Extra == nil`.
- [ ] **Paso 6:** commit `feat(storage): persistir los claims extra en todos los backends`.

### Tarea 3: no guardar `openstack_token`

**Ficheros:**
- Modificar: `server/tokens/refresh_store.go:39` (crear) y la rotación (`:232`);
  `server/useridentity/*.go:43,64` (`RecordLogin`).
- Crear: en `server/tokens`, `const ClaimOpenStackToken = "openstack_token"` y
  `func withoutTransient(extra map[string]any) map[string]any`, que devuelve una copia
  sin esa clave y sin tocar el mapa original.
- Test: `server/tokens/refresh_store_test.go`, `server/useridentity/*_test.go`.

**Interfaces:**
- Produce: `tokens.ClaimOpenStackToken`, que la tarea 5 usa.

- [ ] **Paso 1:** tests. Crear un refresh con `Extra{"openstack_token":"t","domain_id":"d"}`
      deja la fila con `domain_id` y sin `openstack_token`, y la `Authorization` de
      entrada no se modifica. `RecordLogin` cumple lo mismo sobre `UserIdentity.Claims`.
- [ ] **Paso 2:** ejecutar los tests, que fallan.
- [ ] **Paso 3:** aplicar `withoutTransient` en los tres sitios.
- [ ] **Paso 4:** ejecutar los tests, que pasan. Sabotaje: quitar la llamada en el create.
- [ ] **Paso 5:** commit `fix(tokens): no guardar el token de keystone en filas de larga vida`.

### Tarea 4: el conector Keystone rellena `Extra`

**Ficheros:**
- Modificar: `connector/keystone/keystone.go`: `Login` (~236), `TokenIdentity` (~332)
  y `Refresh` (~431).
- Test: `connector/keystone/keystone_test.go` (Keystone falso con `mockKeystoneServer`).

**Interfaces:**
- Consume: `connector.Identity.Extra`.
- Produce, con claves literales (el conector no importa `server/`):
  `keystone_user_id`, `domain_id`, `domain_name`, `roles` (`[]string`, solo con
  `fetchRoles`) y `openstack_token` (solo `Login` y `TokenIdentity`).

- [ ] **Paso 1:** tests `TestLogin_ExtraClaims`, `TestTokenIdentity_ExtraClaims` y
      `TestRefresh_ExtraClaimsWithoutToken`. La respuesta falsa de `/v3/auth/tokens`
      lleva `user.domain = {id: "d1", name: "Default"}`, y `/v3/role_assignments` devuelve
      `member` en el proyecto `demo` con `fetchRoles: true`. Se espera
      `keystone_user_id` igual al id del token aunque `userIDKey: email`, `domain_id ==
      "d1"`, `domain_name == "Default"` y `roles == []string{"member@demo"}`. En `Login`,
      `openstack_token` es el `X-Subject-Token`; en `TokenIdentity`, el token presentado;
      en `Refresh` no está. Con `fetchRoles: false` no hay clave `roles`.
- [ ] **Paso 2:** ejecutar los tests, que fallan.
- [ ] **Paso 3:** implementarlo. La caché de `TokenIdentity` guarda la identidad
      completa, así que guarda también `Extra`, token incluido, y eso es correcto porque
      la clave de la caché es el propio token. Si `getUserRoles` falla, `roles` no se
      pone.
- [ ] **Paso 4:** ejecutar los tests, que pasan; sabotaje. `go test ./connector/keystone`.
- [ ] **Paso 5:** commit `feat(keystone): dominio, roles y token como claims extra`.

### Tarea 5: configuración y emisión por cliente

**Ficheros:**
- Crear: `server/tokens/keystoneclaims.go`, con

  ```go
  type KeystoneClaimsConfig struct {
      ConnectorID string                          `json:"connectorID"`
      Clients     map[string]KeystoneClientClaims `json:"clients"`
  }
  type KeystoneClientClaims struct {
      UPN            string `json:"upn"`
      EmailFromUPN   bool   `json:"emailFromUPN"`
      OpenStackToken bool   `json:"openstackToken"`
  }
  // extraClaims returns the claims to add for clientID and, if non-empty, the
  // value that replaces the email claim.
  func (c *KeystoneClaimsConfig) extraClaims(clientID string, extra map[string]any) (claims map[string]any, email string)
  ```

  La plantilla del UPN sustituye `{clave}` por `fmt.Sprint(extra[clave])`. Si una clave
  de la plantilla no está en `extra` o está vacía, no hay UPN.
- Modificar: `server/tokens/issuer.go`. El campo `KeystoneClaims *KeystoneClaimsConfig`
  va en `Issuer`. En `signToken`, si no es nil y `auth.ConnectorID == ConnectorID`,
  aplicar `extraClaims`, sustituir `tok.Email` solo si el scope `email` está presente,
  marshal de `tok`, unmarshal a `map[string]any` y añadir las claves extra que no
  existan.
- Modificar: `server/config.go` y `server/server.go:107` (`s.issuer.KeystoneClaims =
  c.KeystoneClaims`); `cmd/dex/config.go` (campo `KeystoneClaims
  *tokens.KeystoneClaimsConfig \`json:"keystoneClaims"\`` y validación); `cmd/dex/serve.go`
  (pasarlo y registrarlo en el log).
- Validación en `Config.Validate`: `connectorID` vacío da `keystoneClaims: connectorID
  is required`; `emailFromUPN` sin `upn` da `keystoneClaims: client %q sets emailFromUPN
  without upn`; una plantilla con `{` sin `}` da `keystoneClaims: client %q has a
  malformed upn template`.
- Tests: `server/tokens/keystoneclaims_test.go` y `cmd/dex/config_test.go`.

**Interfaces:**
- Consume: `tokens.ClaimOpenStackToken` (tarea 3) y las claves de la tarea 4.

- [ ] **Paso 1:** test de tabla `TestSignTokenKeystoneClaims` con `newTestIssuer`,
      decodificando el payload del ID token:
  - sin configuración: no aparece ninguna de las seis claves;
  - otro conector: lo mismo;
  - cliente no listado: aparecen `domain_id`, `domain_name`, `keystone_user_id` y
    `roles`; no aparecen `upn` ni `openstack_token`;
  - cliente con `upn: "{keystone_user_id}@{domain_id}.commvault"` y `emailFromUPN` con
    scope `email`: `upn == "u1@d1.commvault"` y `email == "u1@d1.commvault"`;
  - lo mismo sin `domain_id` en `Extra`: sin `upn` y `email` con el correo real (punto 1);
  - `openstackToken: true`: `openstack_token == "t"`; con `false`, ausente;
  - `Extra{"email":"x","sub":"y"}`: el `email` y el `sub` estándar no cambian (punto 2).
- [ ] **Paso 2:** test de la validación con los tres mensajes y un caso válido.
- [ ] **Paso 3:** ejecutar los tests, que fallan.
- [ ] **Paso 4:** implementarlo.
- [ ] **Paso 5:** `go test ./server/... ./cmd/...`, que pasa; sabotaje de la
      comprobación de `OpenStackToken` y de la de no pisar.
- [ ] **Paso 6:** commit `feat(tokens): claims de keystone configurables por cliente`.

### Tarea 6: refresh de punta a punta, documentación y prueba en vivo

**Ficheros:**
- Test: `server/server_grant_refresh_test.go`. Un login con un conector falso cuya
  identidad lleva `Extra` con token, un cliente con `openstackToken: true` y un refresh:
  el ID token refrescado no lleva `openstack_token` y sí `domain_id` (punto 3).
- Modificar: `documentacion/keystone_connector.md`, con una sección de claims extra:
  configuración, qué recibe cada cliente, `fetchRoles`, y que `openstack_token` solo va
  en el login, ni en el refresh ni en el login por sesión (punto 5).
- Modificar: `TODO.md` y `DONE.md` (§26 o nueva, con lo que destape la prueba en vivo).

- [ ] **Paso 1:** test de refresh; ejecutar, pasa; sabotaje (quitar `withoutTransient`
      en la rotación).
- [ ] **Paso 2:** prueba en vivo contra `Ejemplos/keystone`, con un dex local con
      `keystoneClaims`, `fetchRoles: true` y un cliente `commvault-client` con `upn` y
      `emailFromUPN`. Hacer login por formulario y por SSO, decodificar el ID token y
      comprobar `upn`, `email`, `domain_*` y `roles`. Repetir con otro cliente, que no
      recibe ni `upn` ni el `email` cambiado. Después, `go test ./...` y `pre-commit`.
- [ ] **Paso 3:** documentación y commit `docs: claims de keystone por cliente`.
- [ ] **Paso 4:** `graphify update .`.
