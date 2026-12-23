# OpenWA Go SDK

Cliente HTTP Go para el contrato OpenWA `0.41.4`. Reutilizable entre proyectos, sin dependencias externas y compatible con Go 1.22 o posterior.

```sh
go get github.com/unkcode-org/openwa-go-sdk@v0.6.2
```

Si el repositorio es privado, el consumidor necesita acceso Git y una configuración
`GOPRIVATE` que incluya `github.com/unkcode-org/*` para evitar consultas al proxy
y al servicio público de checksums.

```go
import openwa "github.com/unkcode-org/openwa-go-sdk"
```

## Uso

```go
client, err := openwa.NewClient(openwa.Config{
    BaseURL: os.Getenv("OPENWA_BASE_URL"),
    APIKey:  os.Getenv("OPENWA_API_KEY"),
    Timeout: 30 * time.Second,
})
if err != nil {
    return err
}

ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
defer cancel()

result, err := client.SendText(ctx, os.Getenv("OPENWA_SESSION_ID"), openwa.TextMessage{
    ChatID: "5493510000000@c.us",
    Text:   "Tu reserva está confirmada",
})
if err != nil {
    // Ver la clasificación de errores antes de decidir un reintento.
    return err
}
// result.MessageID identifica la aceptación en el gateway, no la entrega.
_ = result
```

`BaseURL` es la raíz del gateway, por ejemplo `https://whatsapp.example.com` o una base con prefijo como `https://example.com/openwa`. El SDK agrega `/api/...`. Se permite HTTP en redes privadas; usar HTTPS al cruzar redes no confiables.

El cliente es seguro para uso concurrente con un transporte que también lo sea. No lee variables de entorno, conecta sesiones ni hace requests durante su construcción. Las variables del ejemplo las administra la aplicación.

## Operaciones incluidas

| Método | Endpoint | Comportamiento |
| --- | --- | --- |
| `CreateSession` | `POST /api/sessions` | Crea una sesión con nombre único; el ID lo devuelve el gateway. |
| `ListSessions` | `GET /api/sessions` | Lee una página para recuperar por nombre una creación previa. |
| `GetSession` | `GET /api/sessions/{id}` | Lee estado, identidad y `engineLoaded`, sin iniciar la sesión. |
| `StartSession` | `POST /api/sessions/{id}/start` | Inicia una sesión existente; conserva los errores de conflicto del gateway. |
| `GetQRCode` | `GET /api/sessions/{id}/qr` | Obtiene el QR disponible; no espera un escaneo ni inicia sesiones. |
| `CheckNumber` | `GET /api/sessions/{id}/contacts/check/{number}` | Consulta existencia y devuelve el identificador canónico del proveedor. |
| `SendText` | `POST /api/sessions/{id}/messages/send-text` | Espera aceptación; soporta menciones, respuesta citada y opciones de preview. |
| `SendDocument` | `POST /api/sessions/{id}/messages/send-document` | Envía bytes base64 o una URL de documento, con nombre, MIME y caption. |
| `SendImage` | `POST /api/sessions/{id}/messages/send-image` | Envía una imagen base64 o por URL, con MIME y caption. |
| `ListWebhooks` | `GET /api/sessions/{id}/webhooks` | Lista las suscripciones de la sesión. |
| `CreateWebhook` | `POST /api/sessions/{id}/webhooks` | Registra una suscripción con eventos y secreto de firma opcional. |
| `UpdateWebhook` | `PUT /api/sessions/{id}/webhooks/{webhookId}` | Actualiza los campos suministrados, incluido el estado activo. |

La administración de claves y grupos queda fuera de esta versión. Stop, logout y delete son operaciones explícitas y nunca se ejecutan como fallback. El cliente HTTP no reconecta automáticamente; el supervisor opcional descrito abajo sí puede recuperar motores descargados cuando la aplicación lo habilita. Los estados nuevos no vacíos se conservan para compatibilidad futura. La aplicación decide cuándo iniciar una sesión según `EngineLoaded`; `disconnected` también puede significar que un motor está reconectando.

Para enviar un PDF privado:

```go
result, err := client.SendDocument(ctx, sessionID, openwa.DocumentMessage{
    ChatID:   chatID,
    Base64:   base64.StdEncoding.EncodeToString(pdfBytes),
    MIMEType: "application/pdf",
    Filename: "factura.pdf",
    Caption:  "Tu factura",
})
```

`Base64` contiene base64 estándar, sin prefijo data URL ni saltos de línea. Se requiere exactamente una fuente: `Base64` o `URL`. Las URLs las descarga el gateway, por lo que el límite local de bytes de documento solo aplica a base64. Restringir URLs admitidas por la aplicación para evitar SSRF en el gateway; preferir base64 para archivos privados. El SDK no normaliza teléfonos por país: usar el ID de `CheckNumber`. OpenWA 0.41.3 devuelve ese ID en formato `<phone>@c.us` en ambos motores. `Number` conserva la consulta original; usar `WhatsAppID` como destino, porque WhatsApp puede resolver otros dígitos.

### Imágenes y webhooks

```go
result, err := client.SendImage(ctx, sessionID, openwa.ImageMessage{
    ChatID:   chatID,
    Base64:   base64.StdEncoding.EncodeToString(imageBytes),
    MIMEType: "image/png",
    Caption:  "Tu pedido",
})
```

`MaxRequestBytes` limita el JSON de la imagen, incluida la expansión de base64. El gateway aplica sus límites de medios. Las URL son descargadas por el gateway.

```go
hook, err := client.CreateWebhook(ctx, sessionID, openwa.CreateWebhookInput{
    URL:    callbackURL,
    Events: []string{"message.ack"},
    Secret: signingSecret,
})
```

Usá `ListWebhooks` para recuperar la suscripción por URL antes de repetir una creación cuyo resultado quedó incierto. Usá `UpdateWebhook` para actualizar una suscripción existente por ID. El secreto y los encabezados configurados son de escritura. El receptor del webhook verifica la firma y procesa los eventos.

## Errores y reintentos

OpenWA admite idempotencia en rutas de envío; este SDK todavía no expone esa opción. El cliente no realiza reintentos automáticos de ninguna operación ni agrega encabezados de idempotencia.

```go
if errors.Is(err, openwa.ErrOutcomeUnknown) {
    // El mensaje pudo haber sido aceptado: persistir y reconciliar el intento.
    // No repetirlo automáticamente.
}

var apiErr *openwa.APIError
if errors.As(err, &apiErr) {
    // StatusCode, Code y RetryAfter permiten clasificar la respuesta.
    // RetryAfter no acredita por sí solo que sea seguro reenviar.
}

if errors.Is(err, context.DeadlineExceeded) {
    // Se conserva la causa aunque el error también sea ErrOutcomeUnknown.
}
```

| Caso de envío | Resultado |
| --- | --- |
| Configuración/input inválido, límite local o contexto ya cancelado | Fallo local anterior al dispatch; no se clasifica como resultado incierto. |
| Respuesta HTTP 4xx, excepto 408 y 409 | `APIError`: el gateway rechazó el request. No significa que repetir vaya a resolverlo. |
| HTTP 409 con `ENGINE_PAGE_RELOADING` | `APIError`: rechazo anterior al envío por recarga de WhatsApp Web. No se reintenta automáticamente. |
| HTTP 409 con otro código o sin código | `SendError` con `ErrOutcomeUnknown`; reconciliar antes de reenviar. |
| HTTP 408/5xx u otro estado inesperado | `SendError`, identificable con `errors.Is(err, ErrOutcomeUnknown)`; conserva el `APIError`. |
| Fallo de transporte, cancelación/timeout tras dispatch, respuesta truncada, demasiado grande o inválida | `SendError` con resultado incierto. |
| HTTP 201 con `messageId` y `timestamp` válidos | Aceptación confirmada por el gateway; no confirma entrega ni lectura. |

La clasificación es conservadora: un error de transporte después de invocar el cliente HTTP se considera incierto incluso si la conexión pudo haber fallado antes de enviar bytes. La persistencia de intentos, deduplicación por evento y reconciliación pertenecen a la aplicación. Una respuesta `201` puede existir incluso para un destinatario no registrado; usar `CheckNumber` cuando sea necesario verificarlo.

Los errores imprimibles omiten cuerpos remotos, claves, URLs y mensajes del proveedor. `APIError.Code`, los errores subyacentes accesibles con `errors.Unwrap`, los datos de sesión y el QR siguen siendo datos sensibles/no confiables: no registrarlos sin tratamiento. Un error de lookup nunca se transforma en `Exists=false`.

## Límites y transporte

| Configuración | Default |
| --- | --- |
| `Timeout` | 30 segundos; si se inyecta un cliente con timeout positivo se conserva, salvo override explícito. |
| `MaxResponseBytes` | 1 MiB por respuesta. |
| `MaxRequestBytes` | 16 MiB de JSON serializado. |
| `MaxDocumentBytes` | 10 MiB decodificados, para base64. |

Cero selecciona el default; valores negativos son inválidos. Configurar límites acordes al proxy/gateway, considerando la expansión base64. Texto: hasta 4096 caracteres; caption: hasta 1024. `HTTPClient` se copia sin mutar la instancia inyectada. Todas las redirecciones se rechazan, incluso hacia el mismo host. Los transportes personalizados deben respetar contextos y no agregar reintentos de envíos ni logs de credenciales.

Para cada cliente/ambiente, persistir la identidad de su sesión. Las claves restringidas mediante `allowedSessions` sirven para operar sesiones ya asignadas. Crear y recuperar sesiones requiere una credencial con permisos de creación/listado; el SDK no amplía permisos ni modifica claves automáticamente. El SDK no impone pertenencia entre tenants: corresponde al consumidor y al gateway. Mantener credenciales administrativas fuera de las aplicaciones y proteger el QR como material de autenticación.

## Contrato fijado

- Fuente: [OpenWA v0.41.4 OpenAPI](https://github.com/rmyndharis/OpenWA/blob/6f4f61f07a2200af8f84a2956090c6ba618e689d/openapi.json).
- Versión declarada: `0.41.4`.
- Copia exacta: `testdata/openapi.json`.
- SHA-256: `ded75ab0858d74fb97e36388b89aba7b08a0bdcdb4e325e6fe05c769ee6ceae8`.

Los tests verifican el hash y los nombres de campos/operaciones soportados. No representan una prueba contra una instancia real ni garantizan compatibilidad con otras versiones.

### Compatibilidad con OpenWA 0.41.4 (v0.7.0)

Desde el contrato 0.41.3 ya integrado en main, el OpenAPI solo cambia la versión y tres descripciones; conserva rutas, parámetros, tipos y respuestas. No requiere cambios adicionales en las operaciones del SDK. En ambos motores, un documento enviado por URL sin `Filename` usa el último componente de la ruta como nombre; especificarlo permite controlar el nombre recibido. OpenWA 0.41.4 también corrige la clasificación de un envío interrumpido como resultado incierto. El SDK conserva `ErrOutcomeUnknown` y no reintenta envíos. Consultar las [notas de 0.41.4](https://github.com/rmyndharis/OpenWA/releases/tag/v0.41.4).

Esta publicación incluye las funciones previamente integradas para 0.41.3 descritas debajo. Al actualizar desde v0.6.2, usar campos nombrados en las estructuras ampliadas. La actualización del servidor desde 0.35.0 requiere revisar las [migraciones y cambios de comportamiento de 0.40.0](https://github.com/rmyndharis/OpenWA/releases/tag/v0.40.0), incluidos inicio y eliminación de sesiones en HA.

### Auditoría de 0.35.0 a 0.41.3

Se compararon rutas, parámetros, cuerpos, respuestas y esquemas referenciados de las 18 operaciones. Todas conservan verbo, ruta y estado de éxito. Las rutas son relativas a `/api/sessions` y `{s}` representa `{sessionId}`.

| Métodos | Ruta y éxito | Resultado |
|---|---|---|
| CreateSession | POST 201 | `config` admite `quietHours`. Sigue devolviendo una sesión. |
| ListSessions | GET 200 | Lista paginada. Además de `limit` y `offset`, el SDK expone el filtro existente `Name` por coincidencia exacta, sensible a mayúsculas. Vacío omite el filtro. |
| GetSession, DeleteSession | GET 200, DELETE 204 `/{s}` | Lectura sin cambios. El borrado puede devolver 421 y aclara casos de 503. |
| StartSession | POST 200 `/{s}/start` | Nuevo parámetro opcional `relink`. Se amplían los errores 400, 409 y 503 y se agrega 421. |
| StopSession, LogoutSession | POST 200 `/{s}/stop`, `/{s}/logout` | Misma respuesta de sesión. Se aclara el 503 al detener. |
| RequestPairingCode, GetQRCode | POST 201 `/{s}/pairing-code`, GET 200 `/{s}/qr` | Sin cambios de parámetros, cuerpos ni respuestas. |
| GetSessionConfig, UpdateSessionConfig | GET y PATCH 200 `/{s}/config` | Nueva propiedad `quietHours` en la respuesta y el parche. |
| CheckNumber | GET 200 `/{s}/contacts/check/{number}` | El gateway aclara el 400 para agentes distintos de .0. Se conserva la consulta original y se propaga el error. |
| SendText, SendDocument, SendImage | POST 201 `/{s}/messages/send-{text,document,image}` | Mismos cuerpos y resultados. Cambia la descripción de cuándo se libera la clave opcional de idempotencia. El SDK sigue sin enviarla. |
| ListWebhooks, CreateWebhook, UpdateWebhook | GET 200 y POST 201 `/{s}/webhooks`, PUT 200 `/{s}/webhooks/{id}` | Se suma `chat.update`. Las escrituras validan los 28 nombres admitidos y aceptan de 1 a 28 elementos si se especifican. |

`StartSession` y el supervisor nunca solicitan revinculación. Si las credenciales están en otro nodo y se decide iniciar un QR nuevo, usar explícitamente `StartSessionWithOptions(ctx, id, openwa.StartSessionOptions{Relink: true})`. Los errores de nodo se devuelven como `APIError`.

En `SessionConfig`, usar `QuietHours: &openwa.QuietHours{Start: 22, End: 7, TimeZone: "America/Argentina/Cordoba"}`. Las horas van de 0 a 23, deben ser distintas y el final es exclusivo. La zona opcional se valida con la base IANA local de Go. Si se omite, el gateway usa su configuración o UTC.

En `SessionConfigPatch`, omitir el campo conserva la configuración. Para desactivar la ventana enviar `&openwa.ConfigValue[openwa.QuietHours]{Value: &openwa.QuietHours{Disabled: true}}` y para heredar la global enviar `&openwa.ConfigValue[openwa.QuietHours]{}`. En la respuesta, `nil` indica herencia. Por compatibilidad se acepta también la ausencia del campo en servidores anteriores.

El esquema de errores y la configuración describen HTTP 429 `SEND_PACING_LIMITED` aunque los tres envíos no lo enumeran individualmente. Consultar `APIError.Reason` y `APIError.RetryAfterSeconds` (opcional) sin registrar datos del servidor. Los resultados ambiguos siguen identificándose con `ErrOutcomeUnknown`, incluso ante 503.

Las firmas existentes se mantienen. Usar literales con campos nombrados en las estructuras ampliadas para evitar errores de compilación al actualizar.

## Desarrollo

```sh
gofmt -w .
go vet ./...
go test -race -coverprofile=coverage.out ./...
go build ./...
```

El CI ejecuta los checks en Go 1.22 y 1.26. Las pruebas usan `httptest` o transportes locales; no requieren secretos ni envían mensajes reales.

## Creación recuperable de sesiones

```go
created, err := client.CreateSession(ctx, openwa.CreateSessionInput{Name: persistedUniqueName})
page, err := client.ListSessions(ctx, &openwa.ListSessionsOptions{Limit: 100, Offset: 0})
```

Persistir un nombre único por instalación antes del POST. Si se pierde la respuesta,
recuperar mediante listado paginado y coincidencia exacta del nombre; no elegir la
primera sesión ni generar otro nombre al reintentar. Un 409 indica que el nombre
ya existe. La creación no vincula automáticamente la cuenta: iniciar la sesión
y presentar su QR sigue siendo un paso independiente. El SDK no persiste estado
ni reintenta automáticamente la creación.

## Ciclo de vida explícito (v0.3.0)

`StopSession`, `LogoutSession`, `DeleteSession` y `RequestPairingCode` completan
las operaciones de administración usadas por Gofip. Son llamadas únicas: no
reintentan ni convierten un fallo de teardown en éxito. Logout elimina credenciales
y exige volver a vincular. El código de vinculación es material de autenticación.
`CreateSessionInput` admite `ProxyURL` y `ProxyType` (http/https/socks4/socks5).

`GetSessionConfig` y `UpdateSessionConfig` consultan y modifican configuración
sin reiniciar. En `SessionConfigPatch`, un campo nil se omite; un
`&openwa.ConfigValue[int]{}` envía null y restaura el default del gateway:

```go
_, err = client.UpdateSessionConfig(ctx, sessionID, openwa.SessionConfigPatch{
    MaxReconnectAttempts: &openwa.ConfigValue[int]{}, // ilimitado
})
```

Para enviar cero/false explícitamente, usar `Value: &value` dentro de ConfigValue.
**Cero deshabilita la reconexión**; nil/null significa ilimitado. Los cambios de
reconexión se aplican en el próximo start. No cambian un backoff ya en curso.

## Supervisión opcional de sesiones (v0.3.0)

```go
supervisor, err := openwa.NewSupervisor(client, openwa.SupervisorConfig{
    PollInterval: 30 * time.Second,
    OnChange: func(result openwa.SupervisionResult) {
        // Persistir/publicar estado mediante la aplicación. No incluye QR ni teléfono.
    },
})
if err != nil { return err }
// Esta sesión ya fue validada como propia y deseada activa por la aplicación.
// Run bloquea; el caller puede ejecutarlo en su worker y debe esperar su retorno.
err = supervisor.Run(ctx, sessionID)
```

No se inicia ninguna goroutine al construir el cliente o el supervisor. `Run`
consulta inmediatamente y periódicamente, usa espera creciente con jitter ante
recuperación/fallos y devuelve `ctx.Err()` cuando termina. Defaults: polling 30 s,
timeout por reconciliación 15 s, backoff máximo 5 min y concurrencia máxima 4.
`OnChange` recibe transiciones y debe retornar rápidamente; corre sin locks de
ciclo de vida. Un segundo Run para la misma sesión en el mismo supervisor devuelve
`ErrAlreadySupervised`.

`Reconcile(ctx, sessionID)` realiza una sola observación/recuperación, útil para
workers con scheduling durable propio. Serializa llamadas por sesión dentro de
esa instancia; la aplicación conserva backoff, locks distribuidos y scope.

El supervisor sólo llama GET y, si corresponde, START. No interrumpe un motor
cargado aunque el estado sea disconnected. Espera durante autenticación y ante
QR, restricciones, acción humana o estados desconocidos; una sesión 404 se informa
como missing y nunca se recrea. Tras 400/409 de start vuelve a consultar una vez.
Los motores descargados en estados conocidos recuperables pueden iniciarse.
Un motor estancado pero aún cargado se informa como recovering: no se fuerza un
stop, logout, delete ni force-kill.

La conexión WebSocket y sus heartbeats pertenecen al motor del gateway. Leer
estado no es un ping extremo a extremo ni garantiza la recepción de un mensaje.

La aplicación debe:

- Registrar sólo sesiones propias y deseadas activas; persistir esa intención y
  reconstruir los workers tras reinicios.
- Cancelar Run y esperar su retorno antes de detener, desvincular o eliminar una
  sesión manualmente. Reconcile debe coordinarse con esas operaciones del mismo modo.
- Coordinar exclusión entre procesos/réplicas; los locks del SDK sólo son locales.
- Mantener la cola de mensajes y reactivarla al recuperar disponibilidad. Nunca
  consumir todos los intentos por una caída ni repetir `ErrOutcomeUnknown` a ciegas.

Ni Run ni Reconcile llaman a métodos de envío. El cambio no altera la política
sin reintentos automáticos de mensajes.

## Compatibilidad con OpenWA 0.35.0 (v0.6.2)

El contrato fijado se actualiza de 0.32.1 a 0.35.0 para las operaciones existentes. Sus campos, tipos y respuestas conservan la estructura compatible; no se requieren cambios en las firmas públicas. La nueva operación de álbumes del gateway no está expuesta por este SDK.

La compatibilidad de las estructuras no elimina los cambios de comportamiento del servidor:

- Desde 0.33.0, un envío puede almacenarse bajo el número resuelto por WhatsApp o un `@lid`. Usar el `WhatsAppID` que devuelve `CheckNumber` para el destino y revisar `allowedChats` e historial: una clave limitada a la otra escritura del número puede dejar de ver sus envíos. Las filas anteriores conservan su chat ID.
- Desde 0.33.0, un webhook pendiente de un mensaje revocado puede retirarse sin POST; si el mensaje se elimina por API puede llevar un placeholder. La aplicación conserva la responsabilidad de persistencia y conciliación.
- Las claves pueden denegar capacidades mediante `deniedPermissions`: incluso una clave ADMIN puede recibir 403. Crear sesiones con proxy requiere ADMIN y permiso `sessions:proxy`; configurar sesiones requiere `sessions:config`. El SDK devuelve `APIError` y no modifica los permisos.
- En 0.35.0 se endurece la validación de identificadores y menciones (incluidos números que empiezan por 0 o 10 o superan 20 dígitos). whatsapp-web.js responde `exists: false` al consultar números imposibles con código de país; un fallo de consulta sigue siendo un error. Proporcionar números con código de país y usar el ID canónico devuelto, sin reconstruirlo desde `Number`.
- Los HTTP 503 de envío siguen siendo conservadoramente `ErrOutcomeUnknown`: aunque el gateway documenta rechazos de base de datos previos al envío, el estado HTTP por sí solo no demuestra que no se haya enviado. No hay reintentos automáticos.

Esta versión adapta el cliente; no migra datos ni verifica la versión efectiva del servidor. El primer arranque de 0.33.0 crea un índice bloqueante en PostgreSQL. Revisar las [notas de 0.33.0](https://github.com/rmyndharis/OpenWA/releases/tag/v0.33.0) y [0.35.0](https://github.com/rmyndharis/OpenWA/releases/tag/v0.35.0) al conciliar el servidor ya actualizado con los alcances y datos de la aplicación.

## Compatibilidad con OpenWA 0.32.1 (v0.6.1)

El contrato fijado se actualiza de 0.30.3 a 0.32.1 únicamente para las operaciones existentes. Los modelos actuales siguen siendo compatibles: los campos numéricos de configuración y reintentos de webhooks ya usan enteros; para borrar el secreto de un webhook se sigue enviando una cadena vacía.

Un envío puede responder HTTP 409 después de que su primer intento haya corrido. El SDK conserva ese resultado como `ErrOutcomeUnknown`, incluso al envolver el error, y mantiene el `APIError` accesible. Solo el código documentado `ENGINE_PAGE_RELOADING` distingue un rechazo previo al envío; los códigos desconocidos o ausentes se tratan conservadoramente. No se interpreta el texto remoto ni se reintenta.

`StopSession` también registra la intención de detener una sesión sin motor cargado: el gateway no la inicia automáticamente tras reiniciar hasta recibir un start explícito. Los errores 503 de logout siguen exponiéndose como `APIError`.

Actualizar el SDK no actualiza el servidor. Para migrar el servidor a 0.32.1, revisar los cambios acumulados de permisos, estadísticas, configuración de WhatsApp Web y apagado en las [notas de 0.32.0](https://github.com/rmyndharis/OpenWA/releases/tag/v0.32.0).

### Soporte incorporado en v0.6.0

El SDK v0.6.0 fija el contrato de OpenWA 0.30.3. `SessionConfig.LinkPreview` y `SessionConfigPatch.LinkPreview` configuran la vista previa predeterminada para envíos de texto y plantilla. La preferencia del envío tiene prioridad. El cambio surte efecto en el próximo envío y un `ConfigValue[bool]{}` restaura el valor del motor. Las respuestas de OpenWA 0.30.2 se siguen leyendo con `EffectiveSessionConfig.LinkPreview` en `nil`. Consultar las [notas de OpenWA v0.30.3](https://github.com/rmyndharis/OpenWA/releases/tag/v0.30.3).

En el servidor, Baileys ahora emite el evento `poll.vote` cuando el mensaje original de la encuesta sigue en el almacén de la sesión. Los votos anteriores no se recuperan. Ambos motores limitan el evento a 32 opciones seleccionadas y a 1024 caracteres por opción y por nombre de encuesta. Consultar las [notas de OpenWA v0.30.2](https://github.com/rmyndharis/OpenWA/releases/tag/v0.30.2).

El SDK cubre únicamente las operaciones listadas arriba y las de ciclo de vida y configuración; no implementa toda la API. `CustomLinkPreview` admite `ThumbnailURL` y `ThumbnailBase64` (si se envían ambos, el gateway prioriza base64). La URL de imagen la descarga el gateway y debe tratarse como dato no confiable. `RestrictionPasskeyRequired` identifica una solicitud de passkey; se conservan valores desconocidos. Los códigos de vinculación requieren entre 6 y 15 dígitos.

Revisar antes de actualizar el servidor desde 0.23.4: crear sesiones con proxy requiere clave ADMIN, comprobar números requiere al menos OPERATOR y el rechazo por alcance responde 403 en vez de 401. `ProxyType` está obsoleto y lo determina el esquema de `ProxyURL`. Hay validaciones más estrictas, migraciones y condiciones de rollback entre versiones; consultar las [notas de actualización](https://github.com/rmyndharis/OpenWA/blob/v0.30.3/docs/14-migration-guide.md) y probar en staging con copias de seguridad. Este SDK no garantiza compatibilidad automática de todas las integraciones ni realiza el despliegue.
