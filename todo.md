# TODO

## Najwazniejsze

### Publiczny `http.Handler` i porzadny start serwera
- [ ] `app.Handler() http.Handler` – dzis `intoHandler()` jest prywatne, wiec nie da sie podpiac aplikacji
      pod wlasny `http.Server`, zamontowac jej w innym muxie ani testowac przez `httptest` spoza pakietu.
- [ ] `Run(ctx, addr)` z graceful shutdown (`Shutdown` po anulowaniu `ctx`).
- [ ] Timeouty serwera – `http.ListenAndServe` nie ma zadnych (ryzyko slowloris);
      np. `WithServer(func(*http.Server))` albo jawne opcje timeoutow.

### Kontrola nad odpowiedzia w typowanych handlerach
- [x] Status sukcesu z konwencji: `201` dla POST, `204` bez ciala dla pustego `Out`, `200` dla reszty
      (w odpowiedzi i w OpenAPI).
- [ ] Naglowki i ciasteczka odpowiedzi – tagi `header:"Location"`, `cookie:"..."` w `Out`
      (symetrycznie do bindowania wejscia), opisane tez w OpenAPI.

### Reguly walidacji w schemacie OpenAPI
- [x] Mapowanie tagow `validate` na JSON Schema:
  - `required` → lista `required`
  - `gte`/`lte`/`gt`/`lt` → `minimum`/`maximum` (`exclusiveMinimum`/`exclusiveMaximum`)
  - `min`/`max`/`len` → `minLength`/`maxLength` (stringi), `minItems`/`maxItems` (slice'y)
  - `oneof=a b` → `enum`
  - `dive` → reguly elementow tablicy
  - `email`, `uuid`, `url`, `uri`, `hostname`, `ipv4`, `ipv6`, `datetime` → `format`
- [ ] Mapy: `min`/`max`/`len` → `minProperties`/`maxProperties`, `dive,keys,...,endkeys`.
- [ ] Reguly alternatywne (`|`) i pozostale tagi (`alpha`, `numeric`, `startswith`... → `pattern`).

## Warto dodac

### Czytelne bledy walidacji
- [ ] Helper zamieniajacy `validator.ValidationErrors` (z `HTTPError.Err`) na liste `{field, message}`
      (np. pole `errors` jako rozszerzenie RFC 9457), z nazwami pol z tagow `json`/`query`, a nie z Go.

### Middleware'y
- [ ] CORS – preflight juz jest, ale nie ustawia naglowkow `Access-Control-*`.
- [x] `BodyLimit` – `http.MaxBytesReader`, odpowiedz 413.
- [ ] `RequestID`.
- [ ] `Timeout` – kontekst z deadline'em.
- [ ] Tracing i metryki (OpenTelemetry).
- [ ] Egzekwowanie `WithSecurity` – dzis schematy bezpieczenstwa sa tylko dokumentacja;
      middleware przyjmujacy funkcje uzytkownika, np. `func(ctx, token string) (context.Context, error)`.

### Typowane wartosci w kontekscie
- [ ] `aio.SetValue[T](ctx, v)` / `aio.Value[T](ctx)` – przekazywanie danych z middleware'u
      (np. zalogowany uzytkownik) do handlera bez recznych kluczy i rzutowania.

### Inne formaty body
- [ ] Wejscie: `multipart/form-data` (upload plikow), `application/x-www-form-urlencoded`.
- [ ] Wyjscie: strumienie i pliki (`io.Reader`, `[]byte` z wlasnym `Content-Type`), SSE –
      dzis `Out` musi byc structem, wiec pobranie pliku wymaga handlera `Std`.

## OpenAPI
- [ ] Tagi `doc:"..."` i `example:"..."` na polach – opisy i przyklady.
- [ ] Lista `servers`.
- [ ] Wlasne `operationId` – `WithOperationID`.
- [ ] `WithResponse(status, typ)` – dodatkowe odpowiedzi sukcesu (np. 202 z innym cialem).
