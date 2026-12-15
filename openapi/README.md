# openapi

Automatic OpenAPI v3.1.0 specification generation from `mux` router routes.

Converts Go types to JSON Schema (Draft 2020-12) via reflection and `openapi` struct tags. Named struct types are deduplicated into `#/components/schemas` with
`$ref` references. Path parameter macros (`{id:uuid}`, `{page:int}`, etc.) are mapped to OpenAPI types automatically.

## Getting started

Create a spec, define routes on the mux router, and attach OpenAPI metadata.

```go
r := mux.NewRouter()
spec := openapi.NewSpec(openapi.Info{Title: "My API", Version: "1.0.0"})
```

### Attaching metadata with Route

`Route` takes a `*mux.Route` directly. Full mux flexibility is preserved -- use any `mux.Route` configuration (Methods, Headers, Queries, Schemes, etc.).

```go
spec.Route(r.HandleFunc("/users", listUsers).Methods(http.MethodGet)).
    Summary("List all users").
    Tags("users").
    Response(http.StatusOK, []User{})

spec.Route(r.HandleFunc("/users", createUser).Methods(http.MethodPost)).
    Summary("Create a user").
    Tags("users").
    Request(CreateUserRequest{}).
    Response(http.StatusCreated, User{}).
    Response(http.StatusBadRequest, ErrorResponse{})
```

### Attaching metadata with Op (named routes)

`Op` matches metadata to routes by name. Define routes first with `.Name()`, then attach metadata separately.

```go
r.HandleFunc("/users", listUsers).Methods(http.MethodGet).Name("listUsers")
r.HandleFunc("/users/{id:uuid}", getUser).Methods(http.MethodGet).Name("getUser")

spec.Op("listUsers").
    Summary("List all users").
    Tags("users").
    Response(http.StatusOK, []User{})

spec.Op("getUser").
    Summary("Get user by ID").
    Tags("users").
    Response(http.StatusOK, User{})
```

Both `Route` and `Op` return an `*OperationBuilder` with the same fluent API.

## Route groups

Use `Group` to apply shared OpenAPI metadata defaults to a logical group of operations. Groups are a metadata concept only -- they do not affect routing.

```go
users := spec.Group().
    Tags("users").
    Security(openapi.SecurityRequirement{"bearerAuth": {}}).
    Response(http.StatusForbidden, ErrorResponse{}).
    ResponseDescription(http.StatusForbidden, "Insufficient permissions").
    Response(http.StatusNotFound, ErrorResponse{})

users.Route(r.HandleFunc("/users", listUsers).Methods(http.MethodGet)).
    Summary("List users").
    Response(http.StatusOK, []User{})
    // inherits 403 and 404 from group

users.Route(r.HandleFunc("/users/{id}", getUser).Methods(http.MethodGet)).
    Summary("Get user").
    Response(http.StatusOK, User{})
    // inherits 403 and 404 from group
```

Groups support `Tags`, `Security`, `Deprecated`, `Server`, `Parameter`, `Parameters`, `Query`, `ExternalDocs`, and the full response API: `Response`,
`ResponseContent`, `ResponseDescription`, `ResponseHeader`, `ResponseLink`, `DefaultResponse`, `DefaultResponseDescription`, `DefaultResponseHeader`. Both
`Route` and `Op` are available on a group.

An operation-level `Response` call for the same status code overrides the group default for that code.

Override/merge semantics per field:

| Field | Behavior | Description |
|-------|----------|-------------|
| Tags | Append | Group tags + operation tags combined |
| Security | Replace | Operation-level `Security` call overrides group value |
| Deprecated | One-way latch | Group deprecation cannot be undone per-operation |
| Servers | Append | Group servers + operation servers combined |
| Parameters | Append | Group parameters + operation parameters combined |
| Responses | Merge | Group responses + operation responses; operation overrides per status code |
| ExternalDocs | Replace | Operation-level `ExternalDocs` call overrides group value |

### Nested groups

Call `Group()` on a `*RouteGroup` to create a child group seeded with the parent's defaults. The child can extend or override without affecting the parent or
any sibling groups. The same `*Spec` is shared, so operations registered through any group land in one document.

```go
api := spec.Group().Tags("api")

oauth2 := api.Group().
    Tags("oauth2").
    Security(openapi.SecurityRequirement{"oauthFlow": {"read"}})

bearer := api.Group().
    Tags("bearer").
    Security(openapi.SecurityRequirement{"bearerAuth": {}}).
    Response(http.StatusUnauthorized, ErrorResponse{})

oauth2.Route(r.HandleFunc("/oauth/token", tokenHandler).Methods(http.MethodPost)).
    Summary("Issue token")
    // tags: ["api", "oauth2"], security: oauthFlow

bearer.Route(r.HandleFunc("/me", meHandler).Methods(http.MethodGet)).
    Summary("Current user")
    // tags: ["api", "bearer"], security: bearerAuth, 401 from group
```

Child inheritance follows the same per-field semantics as the parent-to-operation table above: slice fields (`Tags`, `Server`, `Parameter`) append;
`Security`/`ExternalDocs` replace; `Deprecated` is a one-way latch; response entries are merged per status code with the child overriding for any status code it
sets. Groups are deep-copied at `Group()` time, so mutating a child never mutates the parent or its already-registered operations.

## Request and response bodies

### Schema constructors

Constructors return a fresh `*openapi.Schema` for the common primitive JSON types, avoiding repeated struct literals:

```go
openapi.StringSchema()                       // {type: string}
openapi.IntegerSchema()                       // {type: integer}
openapi.NumberSchema()                        // {type: number}
openapi.BooleanSchema()                       // {type: boolean}
openapi.EnumSchema("admin", "editor")         // {type: string, enum: [...]}
openapi.ArraySchema(openapi.StringSchema())   // {type: array, items: {type: string}}
openapi.ObjectSchema()                         // {type: object}
```

Modifier methods refine a schema fluently and return it for chaining:

```go
openapi.StringSchema().WithFormat(openapi.FormatUUID)
openapi.IntegerSchema().WithDescription("Page number").WithDefault(1)
openapi.StringSchema().WithExample("alice@example.com")
openapi.StringSchema().Nullable()             // type becomes [string, null]
```

| Method | Sets |
|--------|------|
| `WithFormat(format)` | `Format` |
| `WithDescription(desc)` | `Description` |
| `WithExample(value)` | `Example` |
| `WithDefault(value)` | `Default` |
| `Nullable()` | appends `"null"` to the type set (idempotent; no-op on an unset type) |

Constraint modifiers set JSON Schema validation keywords and also chain:

```go
openapi.IntegerSchema().WithMinimum(1).WithMaximum(100)
openapi.NumberSchema().WithExclusiveMinimum(0).WithMultipleOf(0.5)
openapi.StringSchema().WithMinLength(3).WithMaxLength(32).WithPattern("^[a-z0-9_]+$")
openapi.ArraySchema(openapi.StringSchema()).WithMinItems(1).WithMaxItems(10).WithUniqueItems()
openapi.IntegerSchema().WithEnum(1, 2, 3)     // enum on a non-string type
```

| Method | Sets |
|--------|------|
| `WithMinimum(v)` / `WithMaximum(v)` | inclusive numeric bounds |
| `WithExclusiveMinimum(v)` / `WithExclusiveMaximum(v)` | exclusive numeric bounds |
| `WithMultipleOf(v)` | `multipleOf` |
| `WithMinLength(n)` / `WithMaxLength(n)` | string length bounds |
| `WithPattern(re)` | `pattern` |
| `WithMinItems(n)` / `WithMaxItems(n)` | array length bounds |
| `WithUniqueItems()` | `uniqueItems: true` |
| `WithItems(schema)` | array element schema |
| `WithEnum(values...)` | `enum` on a schema of any type |

### Schema composition

Composition constructors build `oneOf` / `anyOf` / `allOf` / `not` schemas and references to named component schemas:

```go
openapi.OneOf(openapi.RefSchema("Cat"), openapi.RefSchema("Dog"))
openapi.AnyOf(openapi.StringSchema(), openapi.IntegerSchema())
openapi.AllOf(openapi.RefSchema("Base"), openapi.ObjectSchema())
openapi.Not(openapi.StringSchema())
openapi.RefSchema("User")                     // {$ref: #/components/schemas/User}
```

`WithDiscriminator` adds an OpenAPI discriminator to a `oneOf`/`anyOf` schema for tagged unions. Pass `nil` mapping to rely on implicit mapping by schema name:

```go
openapi.OneOf(openapi.RefSchema("Cat"), openapi.RefSchema("Dog")).
    WithDiscriminator("petType", map[string]string{
        "cat": "#/components/schemas/Cat",
        "dog": "#/components/schemas/Dog",
    })
```

### JSON (default)

`Request` and `Response` are JSON shortcuts. Pass a Go type for automatic schema generation via reflection.

```go
spec.Op("create").
    Request(CreateUserRequest{}).
    Response(http.StatusCreated, User{}).
    Response(http.StatusBadRequest, ErrorResponse{})
```

Pass `nil` body to `Response` for status codes with no content:

```go
spec.Op("delete").Response(http.StatusNoContent, nil)
```

### Custom content types

Use `RequestContent` and `ResponseContent` for any content type:

```go
// XML
spec.Op("create").RequestContent("application/xml", Employee{})

// Multiple content types for the same operation
spec.Op("get").
    Response(http.StatusOK, Employee{}).
    ResponseContent(http.StatusOK, "application/xml", Employee{})

// Binary file upload
spec.Op("upload").RequestContent("application/octet-stream", &openapi.Schema{
    Type: openapi.SchemaTypeString, Format: openapi.FormatBinary,
})

// Image response
spec.Op("avatar").ResponseContent(http.StatusOK, "image/png", &openapi.Schema{
    Type: openapi.SchemaTypeString, Format: openapi.FormatBinary,
})

// Form data
spec.Op("submit").RequestContent("multipart/form-data", FormInput{})

// Plain text
spec.Op("text").ResponseContent(http.StatusOK, "text/plain", &openapi.Schema{
    Type: openapi.SchemaTypeString,
})

// Vendor-specific type
spec.Op("create").RequestContent("application/vnd.mycompany.v2+json", Employee{})
```

Pass a `*Schema` directly for explicit schema control (binary, text, etc.) or a Go type for automatic schema generation via reflection.

#### Content-type aware struct tags

When a Go type is generated by reflection, the property names are read from the struct tag that matches the content type, so the documented schema stays in sync
with the matching `mux` binder:

| Content type | Struct tag | Binder |
|--------------|-----------|--------|
| `application/json` (and `+json`) | `json` | `mux.BindJSON` |
| `application/x-www-form-urlencoded`, `multipart/form-data` | `form` | `mux.BindForm` |
| `application/xml`, `text/xml` (and `+xml`) | `xml` | `mux.BindXML` |

For XML, the `XMLName` field sets the root element name and `,attr` fields are marked as XML attributes. Each tag falls back to the `json` tag and then the Go
field name when its own tag is absent.

```go
type Order struct {
    XMLName xml.Name `xml:"order"`
    ID      string   `xml:"id,attr" json:"id"`
    Total   string   `xml:"total" json:"total"`
}

// Documented with element "order", attribute "id", element "total".
spec.Op("createOrder").RequestContent("application/xml", Order{})
```

### Request body metadata

Set description and required flag on request bodies:

```go
spec.Op("create").
    Request(CreateInput{}).
    RequestDescription("The resource to create").
    RequestRequired(false)
```

By default, request bodies are required (`true`).

### Default response

Use `DefaultResponse` to define a catch-all response for status codes not covered by specific responses:

```go
spec.Op("getUser").
    Response(http.StatusOK, User{}).
    DefaultResponse(ErrorResponse{})
```

`DefaultResponseContent` works like `ResponseContent` for custom content types.

### Reusing error responses

When several status codes share one error-body type, `ApplyJSONResponses` declares them in a single call. It is available on both `RouteGroup` and the operation
builder:

```go
spec.Op("token").
    Response(http.StatusOK, TokenResponse{}).
    ApplyJSONResponses(
        openapi.JSONResponse{Status: http.StatusBadRequest, Body: ErrorResponse{}},
        openapi.JSONResponse{Status: http.StatusUnauthorized, Body: ErrorResponse{}},
    )
```

`StandardErrorResponses` is a shortcut for the canonical 400/401/403 error set mapped to a single body type, available on both the operation builder and groups:

```go
// Per operation
spec.Op("token").
    Response(http.StatusOK, TokenResponse{}).
    StandardErrorResponses(ErrorResponse{})

// Shared across a whole group
spec.Group().
    Tags("oauth2").
    StandardErrorResponses(ErrorResponse{})
```

Both declare JSON responses only; use `ResponseContent` or `ResponseDescription` for other content types or custom descriptions.

### Response headers and links

Add headers and links to responses:

```go
spec.Op("listUsers").
    Response(http.StatusOK, []User{}).
    ResponseHeader(http.StatusOK, "X-Total-Count", &openapi.Header{
        Description: "Total number of users",
        Schema:      &openapi.Schema{Type: openapi.SchemaTypeInteger},
    }).
    ResponseLink(http.StatusOK, "GetNext", &openapi.Link{
        OperationID: "listUsers",
        Parameters:  map[string]any{"page": "$response.body#/nextPage"},
    })
```

`DefaultResponseHeader` and `DefaultResponseLink` target the default response:

```go
spec.Op("getUser").
    Response(http.StatusOK, User{}).
    DefaultResponse(ErrorResponse{}).
    DefaultResponseHeader("X-Request-ID", &openapi.Header{
        Schema: &openapi.Schema{Type: openapi.SchemaTypeString},
    }).
    DefaultResponseLink("GetError", &openapi.Link{OperationID: "getErrorDetails"})
```

#### Header constructors

`StringHeader` and `IntegerHeader` build the common primitive-typed headers; `HeaderOf` takes any schema for non-primitive cases:

```go
spec.Op("listUsers").
    Response(http.StatusOK, []User{}).
    ResponseHeader(http.StatusOK, "X-Total-Count", openapi.IntegerHeader("Total number of users")).
    DefaultResponseHeader("X-Request-ID",
        openapi.HeaderOf("Request trace ID", openapi.StringSchema().WithFormat(openapi.FormatUUID)))
```

| Constructor | Schema |
|-------------|--------|
| `StringHeader(description)` | string |
| `IntegerHeader(description)` | integer |
| `HeaderOf(description, schema)` | caller-supplied |

#### Headers on multiple statuses

Middleware-emitted headers (rate-limit counters, correlation IDs) appear on every response, but OpenAPI 3.1 attaches headers per status code.
`ResponseHeaderOnStatuses` declares one header across several declared statuses in a single call. It is available on both `RouteGroup` and the operation
builder:

```go
rateLimited := []int{http.StatusOK, http.StatusBadRequest, http.StatusTooManyRequests}

spec.Group().
    ResponseHeaderOnStatuses("RateLimit", openapi.IntegerHeader("RFC 9331 rate limit"), rateLimited...).
    ResponseHeaderOnStatuses("RateLimit-Policy", openapi.StringHeader("Rate limit policy"), rateLimited...)
```

The header is only attached to statuses the route actually declares (via `Response` or `ResponseContent`); other statuses are ignored. This differs from
`DefaultResponseHeader`: OpenAPI's `default` response is a catch-all for undeclared statuses and does not propagate headers to declared ones.

### Response descriptions

Response descriptions are auto-generated from HTTP status text (e.g., "OK", "Not Found"). Override them per status code:

```go
spec.Op("getUser").
    Response(http.StatusOK, User{}).
    ResponseDescription(http.StatusOK, "The requested user").
    DefaultResponse(ErrorResponse{}).
    DefaultResponseDescription("Unexpected error")
```

## Operation ID

When using `Op`, the route name becomes the `operationId` automatically. When using `Route`, the mux route name is used if set. Use `OperationID` to set or
override the operation ID explicitly:

```go
spec.Route(r.HandleFunc("/users", listUsers).Methods(http.MethodGet)).
    OperationID("listAllUsers").
    Summary("List users").
    Response(http.StatusOK, []User{})
```

## Parameters

### Path parameters

Path parameters from mux route macros are generated automatically with correct OpenAPI types. No manual parameter registration is needed.

```go
// {id:uuid} -> type: string, format: uuid
spec.Route(r.HandleFunc("/users/{id:uuid}", getUser).Methods(http.MethodGet))
```

OpenAPI path parameters are always required, so a route with optional parameters (`{name?}`) is documented as one path per combination, each with the same operation. A non-empty operationId gets the capitalized names of the present optional parameters appended to stay unique:

```go
r.HandleFunc("/archive/{year?:int}/{month?:int}", show).Methods(http.MethodGet).Name("archive")
// /archive                 operationId: archive
// /archive/{year}          operationId: archiveYear
// /archive/{year}/{month}  operationId: archiveYearMonth
```

### Query, header, and cookie parameters

Add custom parameters at the operation level:

```go
spec.Op("listUsers").
    Parameter(&openapi.Parameter{
        Name: "page", In: openapi.ParameterInQuery,
        Schema: &openapi.Schema{Type: openapi.SchemaTypeInteger},
    }).
    Parameter(&openapi.Parameter{
        Name: "X-Request-ID", In: openapi.ParameterInHeader,
        Schema: &openapi.Schema{Type: openapi.SchemaTypeString},
    })
```

#### Parameter constructors

Parameter constructors collapse the common literal forms. The location follows from the constructor, path parameters are marked required automatically, and the
schema is passed in (usually a [schema constructor](#schema-constructors)):

```go
spec.Op("listUsers").
    Parameter(openapi.QueryParam("page", "Page number", openapi.IntegerSchema())).
    Parameter(openapi.RequiredQueryParam("client_id", "RP identifier", openapi.StringSchema())).
    Parameter(openapi.HeaderParam("X-Request-ID", "Request trace ID", openapi.StringSchema()))
```

| Constructor | Location (`In`) | Required |
|-------------|-----------------|----------|
| `QueryParam(name, description, schema)` | query | no |
| `RequiredQueryParam(name, description, schema)` | query | yes |
| `PathParam(name, description, schema)` | path | yes (always) |
| `HeaderParam(name, description, schema)` | header | no |
| `RequiredHeaderParam(name, description, schema)` | header | yes |
| `CookieParam(name, description, schema)` | cookie | no |

Each returns a `*openapi.Parameter`, so additional fields (`Deprecated`, `Example`, etc.) can still be set on the result before passing it to `Parameter`.

#### Query parameters from a struct

Query parameters are usually already declared on the struct passed to `mux.BindQuery`. `QueryParamsFromStruct` reads that struct and returns one `*Parameter`
per field, so the documented parameters stay in sync with what the binder accepts. The `Query` method is a shortcut that registers them all in one call:

```go
type ListUsersQuery struct {
    Page  int      `query:"page,omitempty"`
    Limit int      `query:"limit,omitempty" openapi:"maximum=100"`
    Tags  []string `query:"tag,omitempty"`
}

// Shortcut: one query parameter per field.
spec.Op("listUsers").Query(ListUsersQuery{})

// Equivalent explicit form.
spec.Op("listUsers").Parameters(openapi.QueryParamsFromStruct(ListUsersQuery{})...)
```

Field handling mirrors `mux.BindQuery`:

| Field tag | Result |
|-----------|--------|
| `query:"name"` | parameter named `name`, required |
| `query:"name,omitempty"` | parameter named `name`, optional |
| no `query` tag | parameter named after the Go field, required |
| `query:"-"` | skipped |
| `openapi:"maximum=100"` | constraint applied to the parameter schema |

`Parameters(params ...*Parameter)` and `Query(v any)` are available on both operations and groups (group-level parameters are inherited by every operation in
the group).

#### Example sets

A single inline example is set with `WithExample` on a schema. To document several named examples for one parameter, header, or media type, build them with
`NewExample` (or `ExternalExample`) and attach the map with `WithExamples`:

```go
openapi.QueryParam("status", "Filter by status", openapi.StringSchema()).
    WithExamples(map[string]*openapi.Example{
        "active":   openapi.NewExample("Active items", "active"),
        "archived": openapi.NewExample("Archived items", "archived").WithDescription("soft-deleted"),
    })
```

| Builder | Use |
|---------|-----|
| `NewExample(summary, value)` | inline example value |
| `ExternalExample(summary, url)` | reference an external value by URI |
| `(*Example).WithDescription(desc)` | add a longer description |
| `(*Parameter / *Header / *MediaType).WithExamples(map)` | attach the named example set |

### Path-level parameters

Parameters shared across all operations under a path:

```go
spec.AddPathParameter("/users/{id}", &openapi.Parameter{
    Name: "X-Tenant-ID", In: openapi.ParameterInHeader,
    Schema: &openapi.Schema{Type: openapi.SchemaTypeString},
})
```

## Security

Register security schemes and apply them at the document or operation level:

```go
spec.AddSecurityScheme("bearerAuth", &openapi.SecurityScheme{
    Type:         openapi.SecurityTypeHTTP,
    Scheme:       openapi.SchemeBearer,
    BearerFormat: "JWT",
})
spec.SetSecurity(openapi.SecurityRequirement{"bearerAuth": {}})
```

### Security scheme constructors

Constructors set the spec-determined field combinations for the common scheme types:

```go
spec.AddSecurityScheme("bearerAuth", openapi.BearerAuth("JWT"))
spec.AddSecurityScheme("basicAuth", openapi.BasicAuth())
spec.AddSecurityScheme("apiKey", openapi.APIKeyAuth(openapi.SecurityInHeader, "X-API-Key"))
spec.AddSecurityScheme("oidc", openapi.OpenIDConnectAuth("https://idp.example.com/.well-known/openid-configuration"))
```

| Constructor | Type | Sets |
|-------------|------|------|
| `BearerAuth(bearerFormat)` | http | `Scheme: bearer`, `BearerFormat` (empty string omits it) |
| `BasicAuth()` | http | `Scheme: basic` |
| `APIKeyAuth(in, name)` | apiKey | `In`, `Name` |
| `OpenIDConnectAuth(url)` | openIdConnect | `OpenIDConnectURL` |

`RequireScheme(name, scopes...)` builds a `SecurityRequirement` for one scheme. Pass no scopes for schemes that do not use them (bearer, basic):

```go
spec.SetSecurity(openapi.RequireScheme("bearerAuth"))

spec.Group().Security(openapi.RequireScheme("oauth2", "read:users", "write:users"))
```

OAuth2 schemes keep a struct literal because the `Flows` block dominates; validate a hand-built scheme before registering it (see [Validation](#validation)).

Override security per operation. Call `Security()` with no arguments to mark an endpoint as public:

```go
spec.Route(r.HandleFunc("/health", healthHandler).Methods(http.MethodGet)).
    Summary("Health check").
    Security()
```

## Validation

`Parameter` and `SecurityScheme` carry `Validate()` methods that report spec conformance for hand-built values. Validation is opt-in -- nothing calls it
automatically -- and is most useful for guarding struct literals before registration. Values produced by the constructors above are valid by construction.

```go
oauth2Scheme := &openapi.SecurityScheme{
    Type:  openapi.SecurityTypeOAuth2,
    Flows: &openapi.OAuthFlows{ /* ... */ },
}
if err := oauth2Scheme.Validate(); err != nil {
    log.Fatalf("invalid oauth2 security scheme: %v", err)
}
spec.AddSecurityScheme("oauth2", oauth2Scheme)
```

`(*Parameter).Validate` checks that `Name` is set, `In` is a valid location, and path parameters are required. `(*SecurityScheme).Validate` checks that `Type`
is valid and the fields required for that type are present (apiKey needs `Name` + `In`, http needs `Scheme`, mutualTLS has no additional required fields, oauth2
needs `Flows`, openIdConnect needs `OpenIDConnectURL`).

The permitted values are exported for reuse: `ValidParameterLocations`, `ValidSecuritySchemeTypes`, `ValidSecuritySchemeLocations`.

## Servers

Servers can be set at three levels: document, path, and operation. Lower levels override higher levels.

```go
// Document-level (all operations inherit by default).
spec.AddServer(openapi.Server{URL: "https://api.example.com", Description: "Main"})

// Path-level: all operations under /files use the file server.
spec.AddPathServer("/files", openapi.Server{URL: "https://files.example.com"})

// Operation-level: only this operation uses the upload server.
spec.Op("upload").Server(openapi.Server{URL: "https://upload.example.com"})
```

Servers support URL template variables with enum and default values:

```go
spec.AddServer(openapi.Server{
    URL: "https://{environment}.example.com/v2",
    Variables: map[string]*openapi.ServerVariable{
        "environment": {
            Default: "api",
            Enum:    []string{"api", "api.dev", "api.staging"},
        },
    },
})
```

## Tags

Tags used in operations are auto-collected and sorted alphabetically. Use `AddTag` to provide descriptions and external documentation:

```go
spec.AddTag(openapi.Tag{
    Name:         "users",
    Description:  "User management operations",
    ExternalDocs: &openapi.ExternalDocs{URL: "https://docs.example.com/users"},
})
```

User-defined tags take precedence over auto-collected tags. Tags defined via `AddTag` but not used by any operation are still included.

## External documentation

Attach external docs at the document level:

```go
spec.SetExternalDocs("https://docs.example.com", "Full documentation")
```

Or at the operation level:

```go
spec.Op("listUsers").ExternalDocs("https://docs.example.com/users", "User API docs")
```

## Path-level metadata

Set summary, description, and shared parameters on a path. These apply to all operations under the path:

```go
spec.SetPathSummary("/users/{id}", "Represents a user")
spec.SetPathDescription("/users/{id}", "Individual user identified by ID.")
spec.AddPathParameter("/users/{id}", &openapi.Parameter{
    Name: "X-Tenant-ID", In: openapi.ParameterInHeader,
    Schema: &openapi.Schema{Type: openapi.SchemaTypeString},
})
```

## Reusable components

Register reusable objects in `components`:

```go
spec.AddComponentResponse("NotFound", &openapi.Response{Description: "Not found"})
spec.AddComponentParameter("pageParam", &openapi.Parameter{Name: "page", In: openapi.ParameterInQuery})
spec.AddComponentExample("sample", &openapi.Example{Summary: "A sample", Value: "test"})
spec.AddComponentRequestBody("CreatePet", &openapi.RequestBody{Description: "Pet to create"})
spec.AddComponentHeader("X-Rate-Limit", &openapi.Header{
    Schema: &openapi.Schema{Type: openapi.SchemaTypeInteger},
})
spec.AddComponentLink("GetUser", &openapi.Link{OperationID: "getUser"})
spec.AddComponentCallback("onEvent", &cb)
spec.AddComponentPathItem("shared", &openapi.PathItem{})
```

## Callbacks

Operations support callbacks:

```go
cb := openapi.Callback{"{$request.body#/callbackUrl}": &openapi.PathItem{}}
spec.Op("subscribe").Callback("onEvent", &cb)
```

## Webhooks

Webhooks describe API-initiated callbacks that are not tied to a specific path on the mux router. They appear in the `webhooks` section of the OpenAPI document.

```go
spec.Webhook("newUser", http.MethodPost).
    Summary("New user notification").
    Tags("webhooks").
    Request(UserEvent{}).
    Response(http.StatusOK, nil)
```

Webhooks support the same fluent API as `Route` and `Op`. Group defaults also apply to webhooks:

```go
events := spec.Group().
    Tags("events").
    Security(openapi.SecurityRequirement{"bearerAuth": {}})

events.Webhook("userCreated", http.MethodPost).
    Summary("User created event").
    Request(UserEvent{})
```

## Struct tags

Use the `openapi` struct tag for schema enrichment:

```go
type CreateUserInput struct {
    Name  string `json:"name" openapi:"description=User name,example=John,minLength=1,maxLength=100"`
    Email string `json:"email" openapi:"description=Email address,format=email"`
    Age   int    `json:"age,omitempty" openapi:"minimum=0,maximum=150"`
    Role  string `json:"role" openapi:"enum=admin|user|guest,description=User role"`
}
```

Supported keys:

| Key | Type | Description |
|-----|------|-------------|
| `description` | string | Field description |
| `example` | any | Example value (type-aware parsing) |
| `format` | string | JSON Schema format (email, uuid, date-time, etc.) |
| `title` | string | Schema title |
| `minimum` | float64 | Minimum value |
| `maximum` | float64 | Maximum value |
| `exclusiveMinimum` | float64 | Exclusive minimum |
| `exclusiveMaximum` | float64 | Exclusive maximum |
| `multipleOf` | float64 | Value must be a multiple of this |
| `minLength` | int | Minimum string length |
| `maxLength` | int | Maximum string length |
| `pattern` | string | Regex pattern |
| `minItems` | int | Minimum array items |
| `maxItems` | int | Maximum array items |
| `uniqueItems` | bool | Array items must be unique |
| `minProperties` | int | Minimum object properties |
| `maxProperties` | int | Maximum object properties |
| `const` | any | Fixed constant value |
| `enum` | string | Pipe-separated enum values |
| `deprecated` | bool | Mark as deprecated |
| `readOnly` | bool | Read-only field |
| `writeOnly` | bool | Write-only field |

## Type-level examples

Implement `openapi.Exampler` to provide a complete example for a type's component schema:

```go
type User struct {
    ID    string `json:"id" openapi:"format=uuid"`
    Name  string `json:"name"`
    Email string `json:"email" openapi:"format=email"`
}

func (User) OpenAPIExample() any {
    return User{
        ID:    "550e8400-e29b-41d4-a716-446655440000",
        Name:  "Alice Smith",
        Email: "alice@example.com",
    }
}
```

The returned value is serialized as the `example` field on the component schema. This works alongside field-level examples set via struct tags.

## Custom schema names

Implement `openapi.Namer` to override the default component schema name for a type:

```go
type User struct {
    ID   string `json:"id"`
    Name string `json:"name"`
}

func (User) OpenAPIName() string {
    return "UserAccount"
}
```

The returned string is used as the base name in `#/components/schemas`. Standard collision resolution (package prefix, numeric suffix) still applies. If
`OpenAPIName` returns an empty string, the default Go type name is used.

## Generic response wrappers

Go generics work naturally with the schema generator. Each concrete instantiation produces a distinct component schema with a sanitized name:

```go
type ResponseData[T any] struct {
    Success  bool          `json:"success"`
    Errors   []ErrorDetail `json:"errors,omitempty"`
    Messages []string      `json:"messages,omitempty"`
    Result   T             `json:"result"`
}

// Single user → schema "ResponseDataUser"
spec.Op("getUser").Response(http.StatusOK, ResponseData[User]{})

// User list → schema "ResponseDataUserList"
spec.Op("listUsers").Response(http.StatusOK, ResponseData[[]User]{})
```

Schema name mapping:

| Go type | Component schema name |
|---------|----------------------|
| `ResponseData[User]` | `ResponseDataUser` |
| `ResponseData[[]User]` | `ResponseDataUserList` |
| `ResponseData[pkg.Item]` | `ResponseDataItem` |

## Path parameter macros

| Macro | OpenAPI type | format |
|-------|-------------|--------|
| `uuid` | string | uuid |
| `int` | integer | - |
| `int64` | integer | int64 |
| `float` | number | - |
| `date` | string | date |
| `domain` | string | hostname |
| `slug` | string | - |
| `alpha` | string | - |
| `alphanum` | string | - |
| `hex` | string | - |

## Type mapping

| Go type | JSON Schema |
|---------|------------|
| `bool` | `{type: "boolean"}` |
| `int`, `int8`..`int64`, `uint`..`uint64` | `{type: "integer"}` |
| `float32`, `float64` | `{type: "number"}` |
| `string` | `{type: "string"}` |
| `[]byte` | `{type: "string", format: "byte"}` |
| `time.Time` | `{type: "string", format: "date-time"}` |
| `*T` | nullable via type array `["<type>", "null"]` |
| `[]T` | `{type: "array", items: schema(T)}` |
| `map[string]V` | `{type: "object", additionalProperties: schema(V)}` |
| `struct` | `{type: "object", properties: {...}, required: [...]}` |

## Serving

`Handle` registers all endpoints under a single base path. The config parameter is optional -- pass `nil` for defaults.

| Field | Type | Description |
|-------|------|-------------|
| `UI` | `DocsUI` | Interactive docs UI; default `DocsSwaggerUI` |
| `Title` | `string` | HTML page title; default = spec `info.title` |
| `JSONFilename` | `string` | JSON spec endpoint path; default `"schema.json"`; `SchemaDisabled` to disable |
| `YAMLFilename` | `string` | YAML spec endpoint path; default `SchemaDisabled` |
| `DisableDocs` | `bool` | Disable interactive HTML docs UI |
| `DisableETag` | `bool` | Disable ETag and If-None-Match on schema endpoints; enabled by default |
| `SwaggerUIConfig` | `map[string]any` | Additional SwaggerUIBundle options; only for `DocsSwaggerUI` |
| `InitOAuth` | `map[string]any` | Rendered as `ui.initOAuth({...})` after the bundle constructor; only for `DocsSwaggerUI` |

```go
// Swagger UI (default) at /swagger/, schema at /swagger/schema.json (YAML disabled by default)
spec.Handle(r, "/swagger", nil)

// RapiDoc
spec.Handle(r, "/swagger", &openapi.HandleConfig{UI: openapi.DocsRapiDoc})

// Redoc
spec.Handle(r, "/swagger", &openapi.HandleConfig{UI: openapi.DocsRedoc})

// Enable YAML endpoint (disabled by default)
spec.Handle(r, "/swagger", &openapi.HandleConfig{YAMLFilename: "schema.yaml"})

// Custom filenames (relative to base path)
spec.Handle(r, "/swagger", &openapi.HandleConfig{JSONFilename: "openapi.json", YAMLFilename: "openapi.yaml"})

// Disable JSON endpoint using the SchemaDisabled constant
spec.Handle(r, "/swagger", &openapi.HandleConfig{JSONFilename: openapi.SchemaDisabled, YAMLFilename: "schema.yaml"})

// Disable interactive docs, serve only spec files
spec.Handle(r, "/swagger", &openapi.HandleConfig{DisableDocs: true})

// Disable ETag on schema endpoints
spec.Handle(r, "/swagger", &openapi.HandleConfig{DisableETag: true})
```

### Swagger UI configuration

Pass additional SwaggerUIBundle options via `SwaggerUIConfig`. Values are JSON-encoded and rendered as JavaScript object properties:

```go
spec.Handle(r, "/swagger", &openapi.HandleConfig{
    SwaggerUIConfig: map[string]any{
        "docExpansion":             "none",
        "deepLinking":              true,
        "defaultModelsExpandDepth": 0,
    },
})
```

This produces:

```js
SwaggerUIBundle({url: "...", dom_id: "#swagger-ui", deepLinking: true, defaultModelsExpandDepth: 0, docExpansion: "none"});
```

Keys are sorted alphabetically for deterministic output. `SwaggerUIConfig` is only used when UI is `DocsSwaggerUI` (the default). See [Swagger UI
Configuration](https://swagger.io/docs/open-source-tools/swagger-ui/usage/configuration/) for available options.

### Swagger UI OAuth2

Configure the authorize popup (PKCE, default `client_id`, scope separator, etc.) via `InitOAuth`. When non-empty, the rendered HTML binds the bundle to `ui` and
calls `ui.initOAuth({...})`:

```go
spec.Handle(r, "/swagger", &openapi.HandleConfig{
    InitOAuth: map[string]any{
        "usePkceWithAuthorizationCodeGrant": true,
        "clientId":                          "my-client",
        "scopeSeparator":                    " ",
    },
})
```

This produces:

```js
const ui = SwaggerUIBundle({url: "...", dom_id: "#swagger-ui"});
ui.initOAuth({"clientId":"my-client","scopeSeparator":" ","usePkceWithAuthorizationCodeGrant":true});
```

`InitOAuth` is only used when UI is `DocsSwaggerUI`. See [Swagger UI OAuth 2.0](https://swagger.io/docs/open-source-tools/swagger-ui/usage/oauth2/) for
available options.

### Filename path resolution

Filenames are relative to the base path by default. Use an absolute path (starting with `/`) to serve the schema at an independent location:

```go
// Relative (default): schema at /swagger/schema.json
spec.Handle(r, "/swagger", nil)

// Relative custom name: schema at /swagger/swagger.json
spec.Handle(r, "/swagger", &openapi.HandleConfig{JSONFilename: "swagger.json"})

// Relative nested path: schema at /swagger/data/openapi.json
spec.Handle(r, "/swagger", &openapi.HandleConfig{JSONFilename: "data/openapi.json"})

// Absolute path: docs at /swagger/, schema at /api/v1/swagger.json
spec.Handle(r, "/swagger", &openapi.HandleConfig{
    JSONFilename: "/api/v1/swagger.json",
})
```

Path resolution examples with base path `/swagger`:

| JSONFilename | Resolved path |
|---|---|
| `"schema.json"` (default) | `/swagger/schema.json` |
| `"swagger.json"` | `/swagger/swagger.json` |
| `"data/openapi.json"` | `/swagger/data/openapi.json` |
| `"/api/v1/swagger.json"` | `/api/v1/swagger.json` |

The same rules apply to `YAMLFilename`. JSON and YAML can use different path styles independently.

Both `<basePath>` and `<basePath>/` serve the docs UI. The docs UI automatically references the correct schema path. All handlers build the document once on
first request and cache the result.

## Building the document

`Build` walks the mux router and assembles a complete `*Document`. This is called automatically by `Handle`, but can be used directly for custom serialization
or testing:

```go
doc := spec.Build(r)
jsonBytes, _ := doc.JSON()
yamlBytes, _ := doc.YAML()
```

`Build` resolves all registered routes (via `Route` and `Op`), generates JSON schemas for Go types, collects tags, and assembles components. Routes without
OpenAPI metadata are skipped.

## Exporting to JSON or YAML

Any `*Document` can be serialized to bytes using `JSON()` (indented) or `YAML()`:

```go
doc := spec.Build(r)
jsonBytes, _ := doc.JSON()
yamlBytes, _ := doc.YAML()

os.WriteFile("openapi.json", jsonBytes, 0644)
os.WriteFile("openapi.yaml", yamlBytes, 0644)
```

This works for all document sources: `Build`, `SchemaGenerator.Document`, `DocumentFromJSON`, `DocumentFromYAML`, and `MergeDocuments`.

## Subrouter integration

The openapi package works with mux subrouters. `Build` walks the entire router tree, so routes registered on subrouters appear with their full paths:

```go
r := mux.NewRouter()
api := r.PathPrefix("/api/v1").Subrouter()

spec := openapi.NewSpec(openapi.Info{Title: "My API", Version: "1.0.0"})

users := spec.Group().Tags("users")

users.Route(api.HandleFunc("/users", listUsers).Methods(http.MethodGet)).
    Summary("List users").
    Response(http.StatusOK, []User{})

users.Route(api.HandleFunc("/users/{id:uuid}", getUser).Methods(http.MethodGet)).
    Summary("Get user").
    Response(http.StatusOK, User{})

// Build walks the root router -- subrouter routes appear as /api/v1/users, /api/v1/users/{id}
doc := spec.Build(r)
```

Pass the root router (not the subrouter) to `Build` and `Handle`.

## Schema-only document (no server required)

Use `SchemaGenerator.Document` to produce a complete OpenAPI document from Go types without a mux router. This is useful for schema-only documentation, code
generation tooling, or non-HTTP applications:

```go
gen := openapi.NewSchemaGenerator()
gen.Generate(User{})
gen.Generate(Order{})
gen.Generate(ResponseData[User]{})

doc := gen.Document(openapi.Info{Title: "My Schemas", Version: "1.0.0"})
jsonBytes, _ := doc.JSON()
yamlBytes, _ := doc.YAML()
```

The resulting document contains `openapi`, `info`, and `components.schemas`. Named struct types and their transitive dependencies are included automatically.

## Parsing documents

Use `DocumentFromJSON` or `DocumentFromYAML` to parse existing OpenAPI documents from serialized form:

```go
jsonDoc, err := openapi.DocumentFromJSON(jsonBytes)
yamlDoc, err := openapi.DocumentFromYAML(yamlBytes)
```

Parsed documents can be inspected, modified, re-exported, or passed to `MergeDocuments`.

## Merging documents

`MergeDocuments` combines multiple OpenAPI documents into a single unified document. This is useful in microservice architectures where each service produces
its own spec:

```go
merged, err := openapi.MergeDocuments(
    openapi.Info{Title: "Platform API", Version: "1.0.0"},
    usersDoc,
    billingDoc,
    notificationsDoc,
)
if err != nil {
    log.Fatal(err) // conflict details in error message
}
data, _ := merged.JSON()
```

Merge behavior:

| Field | Behavior |
|-------|----------|
| Paths | Merged; duplicate path with different definition produces conflict error |
| Webhooks | Merged; duplicate name with different definition produces conflict error |
| Components | All 10 types merged; identical entries deduplicated, different entries produce conflict error |
| Tags | Deduplicated by name; first non-empty description wins; sorted alphabetically |
| Security | Union; deduplicated via JSON serialization |
| Servers | Dropped (set on the returned document) |

All conflicts are collected and returned in a single error (not fail-fast). Identical entries (compared via JSON serialization) are silently deduplicated.

## Serving documents (SpecFromDocuments)

`SpecFromDocuments` ingests one or more built documents into a `Spec`, so a set of documents (for example schemas pulled from
child services) can be served with `Handle` — JSON, YAML, and the interactive docs UI — without building a custom handler:

```go
usersDoc, _ := openapi.DocumentFromJSON(usersSchema)
postsDoc, _ := openapi.DocumentFromJSON(postsSchema)

spec, err := openapi.SpecFromDocuments(usersDoc, postsDoc)
if err != nil {
    log.Fatal(err) // conflict details in error message
}
spec.Handle(r, "/swagger", nil) // serves /swagger/schema.json + Swagger UI
```

The resulting `Spec` may still register routes; route-derived operations combine with the ingested ones per-method.

Ingest behavior:

| Field | Behavior |
|-------|----------|
| Paths | Merged per-method; the same method on the same path in two documents produces a conflict error |
| Webhooks | Merged per-method, same as paths |
| Components | All 10 types merged; identical entries deduplicated, different entries produce conflict error |
| Info / external docs / security | Taken from the first document that sets them |
| Servers / tags | Accumulated across documents |

Unlike `MergeDocuments` (which conflicts on any duplicate path), `SpecFromDocuments` merges paths per-method, so a `GET` from one
document and a `POST` from another on the same path coexist. Conflicts are collected and returned in a single error; on error the
returned `Spec` is nil.
