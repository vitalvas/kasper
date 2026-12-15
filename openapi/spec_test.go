package openapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.vitalvas.com/kasper/mux"
)

func dummyHandler(http.ResponseWriter, *http.Request) {}

func TestNewSpec(t *testing.T) {
	t.Run("creates spec with info", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test API", Version: "1.0.0"})
		assert.NotNil(t, spec)
		assert.Equal(t, "Test API", spec.info.Title)
	})

	t.Run("add servers", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddServer(Server{URL: "https://api.example.com", Description: "Production"}).
			AddServer(Server{URL: "http://localhost:8080", Description: "Local"})

		assert.Len(t, spec.servers, 2)
	})
}

func TestParsePath(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expectedPath string
		paramCount   int
		params       []struct {
			name       string
			schemaType SchemaType
			format     string
		}
	}{
		{
			name:         "no variables",
			input:        "/users",
			expectedPath: "/users",
			paramCount:   0,
		},
		{
			name:         "simple variable",
			input:        "/users/{id}",
			expectedPath: "/users/{id}",
			paramCount:   1,
			params: []struct {
				name       string
				schemaType SchemaType
				format     string
			}{
				{"id", SchemaTypeString, ""},
			},
		},
		{
			name:         "uuid macro",
			input:        "/users/{id:uuid}",
			expectedPath: "/users/{id}",
			paramCount:   1,
			params: []struct {
				name       string
				schemaType SchemaType
				format     string
			}{
				{"id", SchemaTypeString, "uuid"},
			},
		},
		{
			name:         "int macro",
			input:        "/articles/{page:int}",
			expectedPath: "/articles/{page}",
			paramCount:   1,
			params: []struct {
				name       string
				schemaType SchemaType
				format     string
			}{
				{"page", SchemaTypeInteger, ""},
			},
		},
		{
			name:         "float macro",
			input:        "/values/{v:float}",
			expectedPath: "/values/{v}",
			paramCount:   1,
			params: []struct {
				name       string
				schemaType SchemaType
				format     string
			}{
				{"v", SchemaTypeNumber, ""},
			},
		},
		{
			name:         "int64 macro",
			input:        "/groups/{id:int64}",
			expectedPath: "/groups/{id}",
			paramCount:   1,
			params: []struct {
				name       string
				schemaType SchemaType
				format     string
			}{
				{"id", SchemaTypeInteger, "int64"},
			},
		},
		{
			name:         "date macro",
			input:        "/events/{d:date}",
			expectedPath: "/events/{d}",
			paramCount:   1,
			params: []struct {
				name       string
				schemaType SchemaType
				format     string
			}{
				{"d", SchemaTypeString, "date"},
			},
		},
		{
			name:         "domain macro",
			input:        "/sites/{host:domain}",
			expectedPath: "/sites/{host}",
			paramCount:   1,
			params: []struct {
				name       string
				schemaType SchemaType
				format     string
			}{
				{"host", SchemaTypeString, "hostname"},
			},
		},
		{
			name:         "unknown macro treated as regex",
			input:        "/items/{code:[A-Z]+}",
			expectedPath: "/items/{code}",
			paramCount:   1,
			params: []struct {
				name       string
				schemaType SchemaType
				format     string
			}{
				{"code", SchemaTypeString, ""},
			},
		},
		{
			name:         "multiple variables",
			input:        "/users/{userId:uuid}/posts/{postId:int}",
			expectedPath: "/users/{userId}/posts/{postId}",
			paramCount:   2,
			params: []struct {
				name       string
				schemaType SchemaType
				format     string
			}{
				{"userId", SchemaTypeString, "uuid"},
				{"postId", SchemaTypeInteger, ""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path, params := parsePath(tt.input)
			assert.Equal(t, tt.expectedPath, path)
			require.Len(t, params, tt.paramCount)

			for i, expected := range tt.params {
				assert.Equal(t, expected.name, params[i].Name)
				assert.Equal(t, ParameterInPath, params[i].In)
				assert.True(t, params[i].Required)
				assert.Equal(t, expected.schemaType, params[i].Schema.Type)
				if expected.format != "" {
					assert.Equal(t, expected.format, params[i].Schema.Format)
				}
			}
		})
	}
}

func TestParsePathWithQuantifiersAndLiteralSuffix(t *testing.T) {
	path, params := parsePath("/files/{code:[A-Z]{2,4}-[0-9]{3}}.json")
	assert.Equal(t, "/files/{code}.json", path)
	assert.Equal(t, []*Parameter{PathParam("code", "", StringSchema())}, params)
}

func TestExpandOptionalPath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []pathVariant
	}{
		{name: "no optional", input: "/users/{id:uuid}", expected: []pathVariant{{template: "/users/{id:uuid}"}}},
		{
			name:  "optional with regex quantifier",
			input: "/archive/{year?:[0-9]{4}}",
			expected: []pathVariant{
				{template: "/archive"},
				{template: "/archive/{year:[0-9]{4}}", idSuffix: "Year"},
			},
		},
		{
			name:  "two optional",
			input: "/archive/{year?:int}/{month?}",
			expected: []pathVariant{
				{template: "/archive"},
				{template: "/archive/{year:int}", idSuffix: "Year"},
				{template: "/archive/{year:int}/{month}", idSuffix: "YearMonth"},
			},
		},
		{
			name:  "required before optional",
			input: "/users/{id}/{tab?}",
			expected: []pathVariant{
				{template: "/users/{id}"},
				{template: "/users/{id}/{tab}", idSuffix: "Tab"},
			},
		},
		{
			name:  "root optional",
			input: "/{page?}",
			expected: []pathVariant{
				{template: "/"},
				{template: "/{page}", idSuffix: "Page"},
			},
		},
		{
			name:  "non-ASCII optional name",
			input: "/{étape?}",
			expected: []pathVariant{
				{template: "/"},
				{template: "/{étape}", idSuffix: "Étape"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, expandOptionalPath(tt.input))
		})
	}
}

func TestMalformedOptionalPaths(t *testing.T) {
	for _, tpl := range []string{"/users/{id?}/{tab?", "/users/{id?}}"} {
		t.Run(tpl, func(t *testing.T) {
			// A complete variable before an unbalanced brace must not
			// produce a partial expansion or a stray parameter.
			assert.Equal(t, []pathVariant{{template: tpl}}, expandOptionalPath(tpl))
			path, params := parsePath(tpl)
			assert.Equal(t, tpl, path)
			assert.Empty(t, params)

			r := mux.NewRouter()
			route := r.HandleFunc(tpl, dummyHandler).Methods(http.MethodGet)
			require.Error(t, route.GetError())
			spec := NewSpec(Info{Title: "Users", Version: "1.0.0"})
			spec.Route(route).Response(http.StatusOK, nil)
			assert.Empty(t, spec.Build(r).Paths)
		})
	}
}

func BenchmarkExpandOptionalPath(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		expandOptionalPath("/archive/{year?:int}/{month?:int}")
	}
}

func FuzzExpandOptionalPath(f *testing.F) {
	f.Add("/archive/{year?:int}/{month?}")
	f.Add("/{page?}")
	f.Add("/users/{id}")
	f.Add(`/archives/{year:[0-9]{4}}/{month?:[0-9]{2}}`)
	f.Add("/{unclosed?")
	f.Add("/unopened}")
	f.Fuzz(func(_ *testing.T, tpl string) {
		expandOptionalPath(tpl)
	})
}

func TestBuildOptionalPathParams(t *testing.T) {
	r := mux.NewRouter()
	r.HandleFunc("/archive/{year?:int}/{month?:int}", dummyHandler).
		Methods(http.MethodGet, http.MethodHead).
		Name("archiveShow")
	r.HandleFunc("/pages/{slug?}", dummyHandler).Methods(http.MethodGet).Name("page")

	spec := NewSpec(Info{Title: "Archive", Version: "1.0.0"})
	spec.Op("archiveShow").Summary("Show archive")
	spec.Op("page").OperationID("showPage")

	doc := spec.Build(r)

	expected := map[string]struct {
		opID   string
		params []string
	}{
		"/archive":                {opID: "archiveShowGet"},
		"/archive/{year}":         {opID: "archiveShowGetYear", params: []string{"year"}},
		"/archive/{year}/{month}": {opID: "archiveShowGetYearMonth", params: []string{"year", "month"}},
	}
	for path, want := range expected {
		item := doc.Paths[path]
		require.NotNil(t, item, path)
		require.NotNil(t, item.Get, path)
		require.NotNil(t, item.Head, path)
		assert.Equal(t, want.opID, item.Get.OperationID, path)
		assert.Equal(t, "Show archive", item.Get.Summary, path)
		var names []string
		for _, p := range item.Get.Parameters {
			assert.True(t, p.Required, path)
			assert.Equal(t, SchemaTypeInteger, p.Schema.Type, path)
			names = append(names, p.Name)
		}
		assert.Equal(t, want.params, names, path)
	}

	require.Contains(t, doc.Paths, "/pages")
	require.Contains(t, doc.Paths, "/pages/{slug}")
	assert.Equal(t, "showPage", doc.Paths["/pages"].Get.OperationID)
	assert.Equal(t, "showPageSlug", doc.Paths["/pages/{slug}"].Get.OperationID)
	assert.NotContains(t, doc.Paths, "/archive/{year?}/{month?}")
}

func TestBuildOptionalPathWithNamedOverride(t *testing.T) {
	r := mux.NewRouter()
	r.HandleFunc("/users/{id?}", dummyHandler).Methods(http.MethodGet).Name("getUser")
	spec := NewSpec(Info{Title: "Users", Version: "1.0.0"})
	id := PathParam("id", "User ID", StringSchema())
	spec.Op("getUser").Parameter(id)

	doc := spec.Build(r)
	require.Contains(t, doc.Paths, "/users")
	require.Contains(t, doc.Paths, "/users/{id}")
	assert.Empty(t, doc.Paths["/users"].Get.Parameters)
	assert.Equal(t, []*Parameter{PathParam("id", "User ID", StringSchema())}, doc.Paths["/users/{id}"].Get.Parameters)
}

func TestBuildOptionalPathParameterJSON(t *testing.T) {
	r := mux.NewRouter()
	route := r.HandleFunc("/{id?:int}/{filter?}", dummyHandler).Methods(http.MethodGet, http.MethodHead)
	require.NoError(t, route.GetError())
	spec := NewSpec(Info{Title: "Search", Version: "1.0.0"})
	filter := &Parameter{
		Name:    "filter",
		In:      ParameterInPath,
		Content: map[string]*MediaType{mux.ContentTypeApplicationJSON: {Schema: StringSchema()}},
	}
	spec.Route(route).Parameters(
		PathParam("id", "External ID", StringSchema()),
		filter,
		CookieParam("id", "Session", StringSchema()),
	).Response(http.StatusOK, nil)

	data, err := spec.Build(r).JSON()
	require.NoError(t, err)
	doc, err := DocumentFromJSON(data)
	require.NoError(t, err)
	require.Len(t, doc.Paths, 3)
	id := PathParam("id", "External ID", StringSchema())
	cookie := CookieParam("id", "Session", StringSchema())
	requiredFilter := *filter
	requiredFilter.Required = true
	for path, want := range map[string][]*Parameter{
		"/":              {cookie},
		"/{id}":          {id, cookie},
		"/{id}/{filter}": {id, &requiredFilter, cookie},
	} {
		item := doc.Paths[path]
		require.NotNil(t, item, path)
		for _, op := range []*Operation{item.Get, item.Head} {
			require.NotNil(t, op, path)
			assert.Empty(t, op.OperationID, path)
			assert.Equal(t, want, op.Parameters, path)
		}
	}
	assert.Nil(t, filter.Schema)
	assert.False(t, filter.Required)
}

func TestBuildOptionalPathWithExplicitID(t *testing.T) {
	r := mux.NewRouter()
	r.HandleFunc("/pages/{slug?}", dummyHandler).Methods(http.MethodGet, http.MethodHead).Name("page")
	spec := NewSpec(Info{Title: "Pages", Version: "1.0.0"})
	spec.Op("page").OperationID("showPage").Response(http.StatusOK, nil)

	doc := spec.Build(r)
	assert.Equal(t, "showPageGet", doc.Paths["/pages"].Get.OperationID)
	assert.Equal(t, "showPageHead", doc.Paths["/pages"].Head.OperationID)
	assert.Equal(t, "showPageGetSlug", doc.Paths["/pages/{slug}"].Get.OperationID)
	assert.Equal(t, "showPageHeadSlug", doc.Paths["/pages/{slug}"].Head.OperationID)
}

func TestBuildOptionalPathWithGroupParameters(t *testing.T) {
	r := mux.NewRouter()
	route := r.HandleFunc("/archive/{year?:int}/{month?:int}", dummyHandler).Methods(http.MethodGet)
	spec := NewSpec(Info{Title: "Archive", Version: "1.0.0"})
	group := spec.Group().Parameter(PathParam("year", "Default year", IntegerSchema()))
	year := PathParam("year", "Calendar year", IntegerSchema())
	month := &Parameter{Name: "month", In: ParameterInPath, Description: "Calendar month"}
	group.Route(route).Parameters(year, month).Response(http.StatusOK, nil)

	doc := spec.Build(r)
	assert.Empty(t, doc.Paths["/archive"].Get.Parameters)
	partial := doc.Paths["/archive/{year}"].Get.Parameters
	assert.Equal(t, []*Parameter{year}, partial)
	full := doc.Paths["/archive/{year}/{month}"].Get.Parameters
	assert.Equal(t, []*Parameter{year, PathParam("month", "Calendar month", IntegerSchema())}, full)
	assert.Nil(t, month.Schema)
	assert.False(t, month.Required)
}

func TestBuildOptionalPathWithRegex(t *testing.T) {
	r := mux.NewRouter()
	route := r.HandleFunc(`/archives/{year:[0-9]{4}}/{month?:[0-9]{2}}/{day?:int}`, dummyHandler).
		Methods(http.MethodGet).Name("archive")
	require.NoError(t, route.GetError())

	spec := NewSpec(Info{Title: "Archive", Version: "1.0.0"})
	spec.Route(route).Response(http.StatusOK, nil)
	doc := spec.Build(r)

	require.Len(t, doc.Paths, 3)
	for _, path := range []string{"/archives/{year}", "/archives/{year}/{month}", "/archives/{year}/{month}/{day}"} {
		require.Contains(t, doc.Paths, path)
	}
	full := doc.Paths["/archives/{year}/{month}/{day}"].Get
	assert.Equal(t, "archiveMonthDay", full.OperationID)
	require.Len(t, full.Parameters, 3)
	assert.Equal(t, "year", full.Parameters[0].Name)
	assert.Equal(t, "month", full.Parameters[1].Name)
	assert.Equal(t, "day", full.Parameters[2].Name)
	assert.Equal(t, SchemaTypeInteger, full.Parameters[2].Schema.Type)
}

func TestBuildOptionalPathWithCustomParameters(t *testing.T) {
	r := mux.NewRouter()
	route := r.HandleFunc("/archives/{year:int}/{month?:int}", dummyHandler).
		Methods(http.MethodGet).Headers("X-Archive", "public")
	monthSchema := IntegerSchema()
	month := &Parameter{Name: "month", In: ParameterInPath, Schema: monthSchema, Description: "Calendar month"}
	query := QueryParam("month", "Filter by month", IntegerSchema())
	spec := NewSpec(Info{Title: "Archive", Version: "1.0.0"})
	spec.Route(route).Parameters(month, query).Response(http.StatusOK, nil)

	doc := spec.Build(r)
	short := doc.Paths["/archives/{year}"].Get
	full := doc.Paths["/archives/{year}/{month}"].Get
	header := HeaderParam("X-Archive", "", StringSchema())
	header.Required = true
	header.Schema.Enum = []any{"public"}
	year := PathParam("year", "", IntegerSchema())
	requiredMonth := *month
	requiredMonth.Required = true
	assert.Equal(t, []*Parameter{year, header, query}, short.Parameters)
	assert.Equal(t, []*Parameter{year, header, &requiredMonth, query}, full.Parameters)
	assert.False(t, month.Required)
	assert.Equal(t, doc.Paths, spec.Build(r).Paths)
}

func TestBuildVariantB(t *testing.T) {
	t.Run("named routes with metadata", func(t *testing.T) {
		r := mux.NewRouter()
		r.HandleFunc("/users", dummyHandler).Methods(http.MethodGet).Name("listUsers")
		r.HandleFunc("/users", dummyHandler).Methods(http.MethodPost).Name("createUser")
		r.HandleFunc("/users/{id:uuid}", dummyHandler).Methods(http.MethodGet).Name("getUser")

		type User struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
		type CreateUserInput struct {
			Name string `json:"name"`
		}

		spec := NewSpec(Info{Title: "User API", Version: "1.0.0"})

		spec.Op("listUsers").
			Summary("List all users").
			Tags("users").
			Response(http.StatusOK, []User{})

		spec.Op("createUser").
			Summary("Create a user").
			Tags("users").
			Request(CreateUserInput{}).
			Response(http.StatusCreated, User{})

		spec.Op("getUser").
			Summary("Get user by ID").
			Tags("users").
			Response(http.StatusOK, User{})

		doc := spec.Build(r)

		assert.Equal(t, OpenAPIVersion, doc.OpenAPI)
		assert.Equal(t, "User API", doc.Info.Title)

		// Check paths.
		require.Contains(t, doc.Paths, "/users")
		require.Contains(t, doc.Paths, "/users/{id}")

		// GET /users
		require.NotNil(t, doc.Paths["/users"].Get)
		assert.Equal(t, "List all users", doc.Paths["/users"].Get.Summary)
		assert.Equal(t, "listUsers", doc.Paths["/users"].Get.OperationID)
		assert.Equal(t, []string{"users"}, doc.Paths["/users"].Get.Tags)

		// POST /users
		require.NotNil(t, doc.Paths["/users"].Post)
		assert.Equal(t, "Create a user", doc.Paths["/users"].Post.Summary)
		require.NotNil(t, doc.Paths["/users"].Post.RequestBody)

		// GET /users/{id}
		require.NotNil(t, doc.Paths["/users/{id}"].Get)
		assert.Equal(t, "Get user by ID", doc.Paths["/users/{id}"].Get.Summary)
		require.Len(t, doc.Paths["/users/{id}"].Get.Parameters, 1)
		assert.Equal(t, "id", doc.Paths["/users/{id}"].Get.Parameters[0].Name)
		assert.Equal(t, "uuid", doc.Paths["/users/{id}"].Get.Parameters[0].Schema.Format)

		// Check components.
		require.NotNil(t, doc.Components)
		assert.Contains(t, doc.Components.Schemas, "User")
		assert.Contains(t, doc.Components.Schemas, "CreateUserInput")

		// Check tags auto-aggregation.
		require.Len(t, doc.Tags, 1)
		assert.Equal(t, "users", doc.Tags[0].Name)
	})
}

func TestBuildRoute(t *testing.T) {
	t.Run("route with full mux flexibility", func(t *testing.T) {
		r := mux.NewRouter()

		type Item struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}

		spec := NewSpec(Info{Title: "Item API", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/items", dummyHandler).Methods(http.MethodGet)).
			Summary("List items").
			Tags("items").
			Response(http.StatusOK, []Item{})

		spec.Route(r.HandleFunc("/items", dummyHandler).Methods(http.MethodPost)).
			Summary("Create item").
			Tags("items").
			Request(Item{}).
			Response(http.StatusCreated, Item{})

		spec.Route(r.HandleFunc("/items/{id:uuid}", dummyHandler).Methods(http.MethodDelete)).
			Summary("Delete item").
			Tags("items").
			Response(http.StatusNoContent, nil)

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/items")
		require.Contains(t, doc.Paths, "/items/{id}")

		require.NotNil(t, doc.Paths["/items"].Get)
		assert.Equal(t, "List items", doc.Paths["/items"].Get.Summary)

		require.NotNil(t, doc.Paths["/items"].Post)
		assert.Equal(t, "Create item", doc.Paths["/items"].Post.Summary)

		require.NotNil(t, doc.Paths["/items/{id}"].Delete)
		assert.Equal(t, "Delete item", doc.Paths["/items/{id}"].Delete.Summary)
	})
}

func TestBuildRouteAllMethods(t *testing.T) {
	tests := []struct {
		method  string
		summary string
		check   func(*PathItem) *Operation
	}{
		{http.MethodPut, "Update item", func(pi *PathItem) *Operation { return pi.Put }},
		{http.MethodPatch, "Patch item", func(pi *PathItem) *Operation { return pi.Patch }},
		{http.MethodHead, "Head item", func(pi *PathItem) *Operation { return pi.Head }},
	}

	r := mux.NewRouter()
	spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

	for _, tt := range tests {
		spec.Route(r.HandleFunc("/items/{id}", dummyHandler).Methods(tt.method)).
			Summary(tt.summary)
	}

	doc := spec.Build(r)
	require.Contains(t, doc.Paths, "/items/{id}")

	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			op := tt.check(doc.Paths["/items/{id}"])
			require.NotNil(t, op)
			assert.Equal(t, tt.summary, op.Summary)
		})
	}
}

func TestBuildTagAutoAggregation(t *testing.T) {
	t.Run("collects unique tags sorted", func(t *testing.T) {
		r := mux.NewRouter()

		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/users", dummyHandler).Methods(http.MethodGet)).Tags("users")
		spec.Route(r.HandleFunc("/posts", dummyHandler).Methods(http.MethodGet)).Tags("posts")
		spec.Route(r.HandleFunc("/admin/users", dummyHandler).Methods(http.MethodGet)).Tags("admin", "users")

		doc := spec.Build(r)

		require.Len(t, doc.Tags, 3)
		assert.Equal(t, "admin", doc.Tags[0].Name)
		assert.Equal(t, "posts", doc.Tags[1].Name)
		assert.Equal(t, "users", doc.Tags[2].Name)
	})
}

func TestBuildServers(t *testing.T) {
	t.Run("servers included in document", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddServer(Server{URL: "https://api.example.com", Description: "Production"})

		spec.Route(r.HandleFunc("/health", dummyHandler).Methods(http.MethodGet)).
			Summary("Health check").
			Response(http.StatusOK, nil)

		doc := spec.Build(r)

		require.Len(t, doc.Servers, 1)
		assert.Equal(t, "https://api.example.com", doc.Servers[0].URL)
	})
}

func TestBuildNoComponents(t *testing.T) {
	t.Run("no components when no types registered", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/health", dummyHandler).Methods(http.MethodGet)).
			Summary("Health check").
			Response(http.StatusOK, nil)

		doc := spec.Build(r)
		assert.Nil(t, doc.Components)
	})
}

func TestBuildRouteWithoutOp(t *testing.T) {
	t.Run("route without operation metadata is skipped", func(t *testing.T) {
		r := mux.NewRouter()
		r.HandleFunc("/internal", dummyHandler).Methods(http.MethodGet).Name("internal")

		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})
		doc := spec.Build(r)

		assert.Empty(t, doc.Paths)
	})
}

func TestBuildDocumentJSON(t *testing.T) {
	t.Run("full document serializes to valid JSON", func(t *testing.T) {
		r := mux.NewRouter()

		type User struct {
			ID    string `json:"id"`
			Name  string `json:"name" openapi:"description=User name,minLength=1"`
			Email string `json:"email" openapi:"format=email"`
		}

		spec := NewSpec(Info{Title: "My API", Version: "1.0.0"}).
			AddServer(Server{URL: "https://api.example.com", Description: "Production"})

		spec.Route(r.HandleFunc("/users/{id:uuid}", dummyHandler).Methods(http.MethodGet)).
			Summary("Get user").
			Tags("users").
			Response(http.StatusOK, User{})

		doc := spec.Build(r)

		data, err := json.MarshalIndent(doc, "", "  ")
		require.NoError(t, err)

		var parsed map[string]any
		require.NoError(t, json.Unmarshal(data, &parsed))
		assert.Equal(t, OpenAPIVersion, parsed["openapi"])

		paths := parsed["paths"].(map[string]any)
		assert.Contains(t, paths, "/users/{id}")

		components := parsed["components"].(map[string]any)
		schemas := components["schemas"].(map[string]any)
		assert.Contains(t, schemas, "User")
	})
}

func TestSpecBuilderMethods(t *testing.T) {
	t.Run("SetExternalDocs", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			SetExternalDocs("https://docs.example.com", "Full docs")
		assert.NotNil(t, spec.externalDocs)
		assert.Equal(t, "https://docs.example.com", spec.externalDocs.URL)
		assert.Equal(t, "Full docs", spec.externalDocs.Description)
	})

	t.Run("SetSecurity", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			SetSecurity(SecurityRequirement{"bearerAuth": {}})
		require.Len(t, spec.security, 1)
		assert.Contains(t, spec.security[0], "bearerAuth")
	})

	t.Run("AddTag", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddTag(Tag{Name: "users", Description: "User operations"}).
			AddTag(Tag{Name: "admin", Description: "Admin operations"})
		assert.Len(t, spec.tags, 2)
	})

	t.Run("AddSecurityScheme", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddSecurityScheme("bearerAuth", &SecurityScheme{Type: SecurityTypeHTTP, Scheme: SchemeBearer})
		require.NotNil(t, spec.securitySchemes)
		assert.Contains(t, spec.securitySchemes, "bearerAuth")
	})

	t.Run("AddComponentResponse", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddComponentResponse("NotFound", &Response{Description: "Not found"})
		require.NotNil(t, spec.compResponses)
		assert.Contains(t, spec.compResponses, "NotFound")
	})

	t.Run("AddComponentParameter", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddComponentParameter("pageParam", &Parameter{Name: "page", In: ParameterInQuery})
		require.NotNil(t, spec.compParameters)
		assert.Contains(t, spec.compParameters, "pageParam")
	})

	t.Run("AddComponentExample", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddComponentExample("sample", &Example{Summary: "Sample", Value: "test"})
		require.NotNil(t, spec.compExamples)
		assert.Contains(t, spec.compExamples, "sample")
	})

	t.Run("AddComponentRequestBody", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddComponentRequestBody("CreatePet", &RequestBody{Description: "Pet to create"})
		require.NotNil(t, spec.compReqBodies)
		assert.Contains(t, spec.compReqBodies, "CreatePet")
	})

	t.Run("AddComponentHeader", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddComponentHeader("X-Rate-Limit", &Header{Schema: &Schema{Type: SchemaTypeInteger}})
		require.NotNil(t, spec.compHeaders)
		assert.Contains(t, spec.compHeaders, "X-Rate-Limit")
	})

	t.Run("AddComponentLink", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddComponentLink("GetUser", &Link{OperationID: "getUser"})
		require.NotNil(t, spec.compLinks)
		assert.Contains(t, spec.compLinks, "GetUser")
	})

	t.Run("AddComponentCallback", func(t *testing.T) {
		cb := Callback{"{$request.body#/url}": &PathItem{Post: &Operation{Summary: "cb"}}}
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddComponentCallback("onEvent", &cb)
		require.NotNil(t, spec.compCallbacks)
		assert.Contains(t, spec.compCallbacks, "onEvent")
	})

	t.Run("AddComponentPathItem", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddComponentPathItem("shared", &PathItem{Get: &Operation{Summary: "Shared"}})
		require.NotNil(t, spec.compPathItems)
		assert.Contains(t, spec.compPathItems, "shared")
	})

	t.Run("chaining returns spec", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			SetExternalDocs("https://docs.example.com", "Docs").
			SetSecurity(SecurityRequirement{"bearerAuth": {}}).
			AddTag(Tag{Name: "users"}).
			AddSecurityScheme("bearerAuth", &SecurityScheme{Type: SecurityTypeHTTP, Scheme: SchemeBearer}).
			AddComponentResponse("NotFound", &Response{Description: "Not found"}).
			AddComponentParameter("page", &Parameter{Name: "page", In: ParameterInQuery}).
			AddComponentExample("sample", &Example{Value: "test"}).
			AddComponentRequestBody("Create", &RequestBody{Description: "Create"}).
			AddComponentHeader("X-Rate", &Header{}).
			AddComponentLink("GetUser", &Link{OperationID: "getUser"}).
			AddServer(Server{URL: "https://api.example.com", Description: "Production"})

		assert.NotNil(t, spec.externalDocs)
		assert.Len(t, spec.security, 1)
		assert.Len(t, spec.tags, 1)
		assert.Len(t, spec.securitySchemes, 1)
		assert.Len(t, spec.compResponses, 1)
		assert.Len(t, spec.compParameters, 1)
		assert.Len(t, spec.compExamples, 1)
		assert.Len(t, spec.compReqBodies, 1)
		assert.Len(t, spec.compHeaders, 1)
		assert.Len(t, spec.compLinks, 1)
		assert.Len(t, spec.servers, 1)
	})
}

func TestMergeTags(t *testing.T) {
	tests := []struct {
		name         string
		pathMaps     []map[string]*PathItem
		expectedTags []string
	}{
		{
			name:         "empty paths",
			pathMaps:     nil,
			expectedTags: nil,
		},
		{
			name: "deduplicates and sorts",
			pathMaps: []map[string]*PathItem{
				{
					"/a": {
						Get:  &Operation{Tags: []string{"zebra", "alpha"}},
						Post: &Operation{Tags: []string{"alpha"}},
					},
				},
			},
			expectedTags: []string{"alpha", "zebra"},
		},
		{
			name: "merges tags from multiple path maps",
			pathMaps: []map[string]*PathItem{
				{"/a": {Get: &Operation{Tags: []string{"api"}}}},
				{"onEvent": {Post: &Operation{Tags: []string{"webhooks", "api"}}}},
			},
			expectedTags: []string{"api", "webhooks"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Spec{}
			tags := s.mergeTags(tt.pathMaps...)
			if tt.expectedTags == nil {
				assert.Empty(t, tags)
			} else {
				require.Len(t, tags, len(tt.expectedTags))
				for i, name := range tt.expectedTags {
					assert.Equal(t, name, tags[i].Name)
				}
			}
		})
	}
}

func TestBuildExternalDocs(t *testing.T) {
	t.Run("appears in document", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			SetExternalDocs("https://docs.example.com", "Full documentation")

		spec.Route(r.HandleFunc("/health", dummyHandler).Methods(http.MethodGet)).
			Summary("Health check").
			Response(http.StatusOK, nil)

		doc := spec.Build(r)
		require.NotNil(t, doc.ExternalDocs)
		assert.Equal(t, "https://docs.example.com", doc.ExternalDocs.URL)
		assert.Equal(t, "Full documentation", doc.ExternalDocs.Description)
	})
}

func TestBuildSecurity(t *testing.T) {
	t.Run("doc-level and operation-level coexist", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			SetSecurity(SecurityRequirement{"bearerAuth": {}}).
			AddSecurityScheme("bearerAuth", &SecurityScheme{Type: SecurityTypeHTTP, Scheme: SchemeBearer})

		spec.Route(r.HandleFunc("/users", dummyHandler).Methods(http.MethodGet)).
			Summary("List users").
			Tags("users")

		spec.Route(r.HandleFunc("/health", dummyHandler).Methods(http.MethodGet)).
			Summary("Health check").
			Security()

		doc := spec.Build(r)

		// Document-level security is set.
		require.Len(t, doc.Security, 1)
		assert.Contains(t, doc.Security[0], "bearerAuth")

		// Health endpoint has empty security (overrides global).
		require.NotNil(t, doc.Paths["/health"].Get.Security)
		assert.Empty(t, doc.Paths["/health"].Get.Security)

		// Users endpoint has no operation-level security (inherits doc-level).
		assert.Nil(t, doc.Paths["/users"].Get.Security)
	})
}

func TestBuildSecuritySchemes(t *testing.T) {
	t.Run("in doc.Components.SecuritySchemes", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddSecurityScheme("bearerAuth", &SecurityScheme{Type: SecurityTypeHTTP, Scheme: SchemeBearer, BearerFormat: "JWT"}).
			AddSecurityScheme("apiKey", &SecurityScheme{Type: SecurityTypeAPIKey, Name: "X-API-Key", In: SecurityInHeader})

		spec.Route(r.HandleFunc("/health", dummyHandler).Methods(http.MethodGet)).
			Summary("Health").
			Response(http.StatusOK, nil)

		doc := spec.Build(r)
		require.NotNil(t, doc.Components)
		require.NotNil(t, doc.Components.SecuritySchemes)
		assert.Contains(t, doc.Components.SecuritySchemes, "bearerAuth")
		assert.Contains(t, doc.Components.SecuritySchemes, "apiKey")
		assert.Equal(t, "JWT", doc.Components.SecuritySchemes["bearerAuth"].BearerFormat)
	})
}

func TestBuildUserDefinedTags(t *testing.T) {
	t.Run("merge with descriptions", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddTag(Tag{Name: "users", Description: "User operations"}).
			AddTag(Tag{Name: "admin", Description: "Admin operations", ExternalDocs: &ExternalDocs{URL: "https://docs.example.com/admin"}})

		spec.Route(r.HandleFunc("/users", dummyHandler).Methods(http.MethodGet)).
			Tags("users")
		spec.Route(r.HandleFunc("/admin", dummyHandler).Methods(http.MethodGet)).
			Tags("admin")

		doc := spec.Build(r)

		require.Len(t, doc.Tags, 2)
		// Sorted alphabetically.
		assert.Equal(t, "admin", doc.Tags[0].Name)
		assert.Equal(t, "Admin operations", doc.Tags[0].Description)
		require.NotNil(t, doc.Tags[0].ExternalDocs)
		assert.Equal(t, "https://docs.example.com/admin", doc.Tags[0].ExternalDocs.URL)

		assert.Equal(t, "users", doc.Tags[1].Name)
		assert.Equal(t, "User operations", doc.Tags[1].Description)
	})

	t.Run("tag not in operations still included", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddTag(Tag{Name: "experimental", Description: "Experimental endpoints"})

		spec.Route(r.HandleFunc("/users", dummyHandler).Methods(http.MethodGet)).
			Tags("users")

		doc := spec.Build(r)

		require.Len(t, doc.Tags, 2)
		assert.Equal(t, "experimental", doc.Tags[0].Name)
		assert.Equal(t, "Experimental endpoints", doc.Tags[0].Description)
		assert.Equal(t, "users", doc.Tags[1].Name)
	})
}

func TestBuildComponents(t *testing.T) {
	cb := Callback{"{$url}": &PathItem{Post: &Operation{Summary: "cb"}}}

	tests := []struct {
		name      string
		setup     func(*Spec)
		checkFunc func(*testing.T, *Components)
	}{
		{
			name: "responses in components",
			setup: func(s *Spec) {
				s.AddComponentResponse("NotFound", &Response{Description: "Not found"})
			},
			checkFunc: func(t *testing.T, c *Components) {
				assert.Contains(t, c.Responses, "NotFound")
			},
		},
		{
			name: "parameters in components",
			setup: func(s *Spec) {
				s.AddComponentParameter("pageParam", &Parameter{Name: "page", In: ParameterInQuery, Schema: &Schema{Type: SchemaTypeInteger}})
			},
			checkFunc: func(t *testing.T, c *Components) {
				assert.Contains(t, c.Parameters, "pageParam")
			},
		},
		{
			name: "examples in components",
			setup: func(s *Spec) {
				s.AddComponentExample("sample", &Example{Summary: "A sample", Value: "test"})
			},
			checkFunc: func(t *testing.T, c *Components) {
				assert.Contains(t, c.Examples, "sample")
			},
		},
		{
			name: "request bodies in components",
			setup: func(s *Spec) {
				s.AddComponentRequestBody("CreatePet", &RequestBody{Description: "Pet to create"})
			},
			checkFunc: func(t *testing.T, c *Components) {
				assert.Contains(t, c.RequestBodies, "CreatePet")
			},
		},
		{
			name: "headers in components",
			setup: func(s *Spec) {
				s.AddComponentHeader("X-Rate-Limit", &Header{Schema: &Schema{Type: SchemaTypeInteger}})
			},
			checkFunc: func(t *testing.T, c *Components) {
				assert.Contains(t, c.Headers, "X-Rate-Limit")
			},
		},
		{
			name: "links in components",
			setup: func(s *Spec) {
				s.AddComponentLink("GetUser", &Link{OperationID: "getUser"})
			},
			checkFunc: func(t *testing.T, c *Components) {
				assert.Contains(t, c.Links, "GetUser")
			},
		},
		{
			name: "callbacks in components",
			setup: func(s *Spec) {
				s.AddComponentCallback("onEvent", &cb)
			},
			checkFunc: func(t *testing.T, c *Components) {
				assert.Contains(t, c.Callbacks, "onEvent")
			},
		},
		{
			name: "path items in components",
			setup: func(s *Spec) {
				s.AddComponentPathItem("shared", &PathItem{Get: &Operation{Summary: "Shared"}})
			},
			checkFunc: func(t *testing.T, c *Components) {
				assert.Contains(t, c.PathItems, "shared")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := mux.NewRouter()
			spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})
			tt.setup(spec)

			spec.Route(r.HandleFunc("/health", dummyHandler).Methods(http.MethodGet)).
				Summary("Health").
				Response(http.StatusOK, nil)

			doc := spec.Build(r)
			require.NotNil(t, doc.Components)
			tt.checkFunc(t, doc.Components)
		})
	}

	t.Run("schemas and security schemes coexist", func(t *testing.T) {
		r := mux.NewRouter()

		type Item struct {
			ID string `json:"id"`
		}

		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddSecurityScheme("bearerAuth", &SecurityScheme{Type: SecurityTypeHTTP, Scheme: SchemeBearer})

		spec.Route(r.HandleFunc("/items", dummyHandler).Methods(http.MethodGet)).
			Summary("List items").
			Response(http.StatusOK, []Item{})

		doc := spec.Build(r)
		require.NotNil(t, doc.Components)
		assert.Contains(t, doc.Components.Schemas, "Item")
		assert.Contains(t, doc.Components.SecuritySchemes, "bearerAuth")
	})
}

func TestBuildOperationCallbacks(t *testing.T) {
	t.Run("callbacks appear in operation", func(t *testing.T) {
		r := mux.NewRouter()
		cb := Callback{
			"{$request.body#/callbackUrl}": &PathItem{
				Post: &Operation{Summary: "Webhook notification"},
			},
		}

		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})
		spec.Route(r.HandleFunc("/subscribe", dummyHandler).Methods(http.MethodPost)).
			Summary("Subscribe to events").
			Callback("onEvent", &cb)

		doc := spec.Build(r)
		require.NotNil(t, doc.Paths["/subscribe"].Post.Callbacks)
		assert.Contains(t, doc.Paths["/subscribe"].Post.Callbacks, "onEvent")
	})
}

func TestBuildOperationServers(t *testing.T) {
	t.Run("servers appear in operation", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})
		spec.Route(r.HandleFunc("/upload", dummyHandler).Methods(http.MethodPost)).
			Summary("Upload file").
			Server(Server{URL: "https://upload.example.com", Description: "Upload server"})

		doc := spec.Build(r)
		require.Len(t, doc.Paths["/upload"].Post.Servers, 1)
		assert.Equal(t, "https://upload.example.com", doc.Paths["/upload"].Post.Servers[0].URL)
	})
}

func TestBuildPathServers(t *testing.T) {
	t.Run("path-level server override", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddServer(Server{URL: "https://api.example.com", Description: "Main"}).
			AddPathServer("/files", Server{URL: "https://files.example.com", Description: "File server"})

		spec.Route(r.HandleFunc("/files", dummyHandler).Methods(http.MethodGet)).
			Summary("List files")
		spec.Route(r.HandleFunc("/files", dummyHandler).Methods(http.MethodPost)).
			Summary("Upload file")
		spec.Route(r.HandleFunc("/users", dummyHandler).Methods(http.MethodGet)).
			Summary("List users")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/files")
		require.Len(t, doc.Paths["/files"].Servers, 1)
		assert.Equal(t, "https://files.example.com", doc.Paths["/files"].Servers[0].URL)

		require.Contains(t, doc.Paths, "/users")
		assert.Empty(t, doc.Paths["/users"].Servers)
	})

	t.Run("multiple path servers", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddPathServer("/files", Server{URL: "https://files1.example.com", Description: "Primary"}).
			AddPathServer("/files", Server{URL: "https://files2.example.com", Description: "Fallback"})

		spec.Route(r.HandleFunc("/files", dummyHandler).Methods(http.MethodGet)).
			Summary("List files")

		doc := spec.Build(r)

		require.Len(t, doc.Paths["/files"].Servers, 2)
		assert.Equal(t, "https://files1.example.com", doc.Paths["/files"].Servers[0].URL)
		assert.Equal(t, "https://files2.example.com", doc.Paths["/files"].Servers[1].URL)
	})

	t.Run("path server with variables", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddPathServer("/files", Server{
				URL:         "https://{region}.files.example.com",
				Description: "Regional file server",
				Variables: map[string]*ServerVariable{
					"region": {
						Default: "us-east",
						Enum:    []string{"us-east", "eu-west"},
					},
				},
			})

		spec.Route(r.HandleFunc("/files", dummyHandler).Methods(http.MethodGet)).
			Summary("List files")

		doc := spec.Build(r)

		require.Len(t, doc.Paths["/files"].Servers, 1)
		srv := doc.Paths["/files"].Servers[0]
		assert.Equal(t, "https://{region}.files.example.com", srv.URL)
		require.Contains(t, srv.Variables, "region")
		assert.Equal(t, "us-east", srv.Variables["region"].Default)
		assert.Equal(t, []string{"us-east", "eu-west"}, srv.Variables["region"].Enum)
	})

	t.Run("path server on parameterized path", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddPathServer("/users/{id}", Server{URL: "https://users.example.com"})

		spec.Route(r.HandleFunc("/users/{id:uuid}", dummyHandler).Methods(http.MethodGet)).
			Summary("Get user")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/users/{id}")
		require.Len(t, doc.Paths["/users/{id}"].Servers, 1)
		assert.Equal(t, "https://users.example.com", doc.Paths["/users/{id}"].Servers[0].URL)
	})

	t.Run("unmatched path server ignored", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddPathServer("/nonexistent", Server{URL: "https://nowhere.example.com"})

		spec.Route(r.HandleFunc("/users", dummyHandler).Methods(http.MethodGet)).
			Summary("List users")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/users")
		assert.Empty(t, doc.Paths["/users"].Servers)
		assert.NotContains(t, doc.Paths, "/nonexistent")
	})
}

func TestAddPathServer(t *testing.T) {
	t.Run("lazy init and chaining", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddPathServer("/a", Server{URL: "https://a.example.com"}).
			AddPathServer("/b", Server{URL: "https://b.example.com"})

		require.Len(t, spec.pathServers, 2)
		assert.Len(t, spec.pathServers["/a"], 1)
		assert.Len(t, spec.pathServers["/b"], 1)
	})
}

func TestBuildPathSummaryAndDescription(t *testing.T) {
	t.Run("path-level summary and description", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			SetPathSummary("/users/{id}", "Represents a user").
			SetPathDescription("/users/{id}", "Individual user in the system, identified by numeric `id`.")

		spec.Route(r.HandleFunc("/users/{id}", dummyHandler).Methods(http.MethodGet)).
			Summary("Get user")
		spec.Route(r.HandleFunc("/users/{id}", dummyHandler).Methods(http.MethodDelete)).
			Summary("Delete user")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/users/{id}")
		assert.Equal(t, "Represents a user", doc.Paths["/users/{id}"].Summary)
		assert.Equal(t, "Individual user in the system, identified by numeric `id`.", doc.Paths["/users/{id}"].Description)
		assert.NotNil(t, doc.Paths["/users/{id}"].Get)
		assert.NotNil(t, doc.Paths["/users/{id}"].Delete)
	})

	t.Run("unmatched path ignored", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			SetPathSummary("/nonexistent", "Should not appear")

		spec.Route(r.HandleFunc("/users", dummyHandler).Methods(http.MethodGet)).
			Summary("List users")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/users")
		assert.Empty(t, doc.Paths["/users"].Summary)
		assert.NotContains(t, doc.Paths, "/nonexistent")
	})

	t.Run("chaining returns spec", func(t *testing.T) {
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			SetPathSummary("/a", "Summary A").
			SetPathDescription("/a", "Description A").
			SetPathSummary("/b", "Summary B")

		assert.Len(t, spec.pathSummaries, 2)
		assert.Len(t, spec.pathDescriptions, 1)
	})
}

func TestBuildPathParameters(t *testing.T) {
	t.Run("shared path-level parameter", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddPathParameter("/users", &Parameter{
				Name:   "X-Tenant-ID",
				In:     ParameterInHeader,
				Schema: &Schema{Type: SchemaTypeString},
			})

		spec.Route(r.HandleFunc("/users", dummyHandler).Methods(http.MethodGet)).
			Summary("List users")
		spec.Route(r.HandleFunc("/users", dummyHandler).Methods(http.MethodPost)).
			Summary("Create user")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/users")
		require.Len(t, doc.Paths["/users"].Parameters, 1)
		assert.Equal(t, "X-Tenant-ID", doc.Paths["/users"].Parameters[0].Name)
		assert.Equal(t, ParameterInHeader, doc.Paths["/users"].Parameters[0].In)
	})

	t.Run("multiple path parameters", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddPathParameter("/items", &Parameter{
				Name:   "X-Tenant-ID",
				In:     ParameterInHeader,
				Schema: &Schema{Type: SchemaTypeString},
			}).
			AddPathParameter("/items", &Parameter{
				Name:   "Accept-Language",
				In:     ParameterInHeader,
				Schema: &Schema{Type: SchemaTypeString},
			})

		spec.Route(r.HandleFunc("/items", dummyHandler).Methods(http.MethodGet)).
			Summary("List items")

		doc := spec.Build(r)

		require.Len(t, doc.Paths["/items"].Parameters, 2)
		assert.Equal(t, "X-Tenant-ID", doc.Paths["/items"].Parameters[0].Name)
		assert.Equal(t, "Accept-Language", doc.Paths["/items"].Parameters[1].Name)
	})

	t.Run("path parameter on parameterized path", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddPathParameter("/users/{id}", &Parameter{
				Name:   "X-Request-ID",
				In:     ParameterInHeader,
				Schema: &Schema{Type: SchemaTypeString},
			})

		spec.Route(r.HandleFunc("/users/{id:uuid}", dummyHandler).Methods(http.MethodGet)).
			Summary("Get user")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/users/{id}")
		require.Len(t, doc.Paths["/users/{id}"].Parameters, 1)
		assert.Equal(t, "X-Request-ID", doc.Paths["/users/{id}"].Parameters[0].Name)
	})

	t.Run("unmatched path parameter ignored", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddPathParameter("/nonexistent", &Parameter{Name: "x", In: ParameterInHeader})

		spec.Route(r.HandleFunc("/users", dummyHandler).Methods(http.MethodGet)).
			Summary("List users")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/users")
		assert.Nil(t, doc.Paths["/users"].Parameters)
	})

	t.Run("combined path metadata", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			SetPathSummary("/users/{id}", "Represents a user").
			SetPathDescription("/users/{id}", "A single user resource.").
			AddPathServer("/users/{id}", Server{URL: "https://users.example.com"}).
			AddPathParameter("/users/{id}", &Parameter{
				Name:   "X-Trace-ID",
				In:     ParameterInHeader,
				Schema: &Schema{Type: SchemaTypeString},
			})

		spec.Route(r.HandleFunc("/users/{id:uuid}", dummyHandler).Methods(http.MethodGet)).
			Summary("Get user")

		doc := spec.Build(r)

		pi := doc.Paths["/users/{id}"]
		require.NotNil(t, pi)
		assert.Equal(t, "Represents a user", pi.Summary)
		assert.Equal(t, "A single user resource.", pi.Description)
		require.Len(t, pi.Servers, 1)
		assert.Equal(t, "https://users.example.com", pi.Servers[0].URL)
		require.Len(t, pi.Parameters, 1)
		assert.Equal(t, "X-Trace-ID", pi.Parameters[0].Name)
	})
}

func TestBuildTrace(t *testing.T) {
	t.Run("TRACE method route", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})
		spec.Route(r.HandleFunc("/debug", dummyHandler).Methods(http.MethodTrace)).
			Summary("Trace debug")

		doc := spec.Build(r)
		require.Contains(t, doc.Paths, "/debug")
		require.NotNil(t, doc.Paths["/debug"].Trace)
		assert.Equal(t, "Trace debug", doc.Paths["/debug"].Trace.Summary)
	})
}

func TestBuildOperationIDOverride(t *testing.T) {
	t.Run("Route with custom OperationID", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/users", dummyHandler).Methods(http.MethodGet)).
			OperationID("listAllUsers").
			Summary("List users")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/users")
		require.NotNil(t, doc.Paths["/users"].Get)
		assert.Equal(t, "listAllUsers", doc.Paths["/users"].Get.OperationID)
	})

	t.Run("Op with custom OperationID overrides route name", func(t *testing.T) {
		r := mux.NewRouter()
		r.HandleFunc("/users", dummyHandler).Methods(http.MethodGet).Name("listUsers")

		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})
		spec.Op("listUsers").
			OperationID("customListUsers").
			Summary("List users")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/users")
		assert.Equal(t, "customListUsers", doc.Paths["/users"].Get.OperationID)
	})
}

func TestBuildWebhooks(t *testing.T) {
	t.Run("single webhook", func(t *testing.T) {
		r := mux.NewRouter()

		type UserEvent struct {
			UserID string `json:"userId"`
			Action string `json:"action"`
		}

		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Webhook("newUser", http.MethodPost).
			Summary("New user event").
			Tags("webhooks").
			Request(UserEvent{}).
			Response(http.StatusOK, nil)

		spec.Route(r.HandleFunc("/health", dummyHandler).Methods(http.MethodGet)).
			Summary("Health")

		doc := spec.Build(r)

		require.NotNil(t, doc.Webhooks)
		require.Contains(t, doc.Webhooks, "newUser")
		require.NotNil(t, doc.Webhooks["newUser"].Post)
		assert.Equal(t, "New user event", doc.Webhooks["newUser"].Post.Summary)
		assert.Equal(t, []string{"webhooks"}, doc.Webhooks["newUser"].Post.Tags)
		require.NotNil(t, doc.Webhooks["newUser"].Post.RequestBody)
	})

	t.Run("multiple webhooks", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Webhook("userCreated", http.MethodPost).
			Summary("User created event")
		spec.Webhook("userDeleted", http.MethodPost).
			Summary("User deleted event")

		spec.Route(r.HandleFunc("/health", dummyHandler).Methods(http.MethodGet)).
			Summary("Health")

		doc := spec.Build(r)

		require.Len(t, doc.Webhooks, 2)
		assert.Contains(t, doc.Webhooks, "userCreated")
		assert.Contains(t, doc.Webhooks, "userDeleted")
	})

	t.Run("webhook tags merged into document", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Webhook("onEvent", http.MethodPost).
			Tags("webhooks").
			Summary("Event webhook")

		spec.Route(r.HandleFunc("/users", dummyHandler).Methods(http.MethodGet)).
			Tags("users").
			Summary("List users")

		doc := spec.Build(r)

		require.Len(t, doc.Tags, 2)
		assert.Equal(t, "users", doc.Tags[0].Name)
		assert.Equal(t, "webhooks", doc.Tags[1].Name)
	})

	t.Run("no webhooks when none registered", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/health", dummyHandler).Methods(http.MethodGet)).
			Summary("Health")

		doc := spec.Build(r)
		assert.Nil(t, doc.Webhooks)
	})

	t.Run("webhook with group defaults", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		events := spec.Group().
			Tags("events").
			Security(SecurityRequirement{"bearerAuth": {}})

		events.Webhook("userCreated", http.MethodPost).
			Summary("User created")

		spec.Route(r.HandleFunc("/health", dummyHandler).Methods(http.MethodGet)).
			Summary("Health")

		doc := spec.Build(r)

		require.Contains(t, doc.Webhooks, "userCreated")
		wh := doc.Webhooks["userCreated"].Post
		assert.Equal(t, []string{"events"}, wh.Tags)
		require.Len(t, wh.Security, 1)
		assert.Contains(t, wh.Security[0], "bearerAuth")
	})

	t.Run("webhook with schemas generates components", func(t *testing.T) {
		r := mux.NewRouter()

		type WebhookPayload struct {
			Event string `json:"event"`
		}

		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})
		spec.Webhook("onEvent", http.MethodPost).
			Request(WebhookPayload{})

		spec.Route(r.HandleFunc("/health", dummyHandler).Methods(http.MethodGet)).
			Summary("Health")

		doc := spec.Build(r)

		require.NotNil(t, doc.Components)
		assert.Contains(t, doc.Components.Schemas, "WebhookPayload")
	})
}

func TestAssignOperation(t *testing.T) {
	t.Run("all HTTP methods", func(t *testing.T) {
		methods := []struct {
			method string
			check  func(*PathItem) *Operation
		}{
			{http.MethodGet, func(pi *PathItem) *Operation { return pi.Get }},
			{http.MethodPost, func(pi *PathItem) *Operation { return pi.Post }},
			{http.MethodPut, func(pi *PathItem) *Operation { return pi.Put }},
			{http.MethodDelete, func(pi *PathItem) *Operation { return pi.Delete }},
			{http.MethodPatch, func(pi *PathItem) *Operation { return pi.Patch }},
			{http.MethodHead, func(pi *PathItem) *Operation { return pi.Head }},
			{http.MethodOptions, func(pi *PathItem) *Operation { return pi.Options }},
			{http.MethodTrace, func(pi *PathItem) *Operation { return pi.Trace }},
		}

		for _, m := range methods {
			t.Run(m.method, func(t *testing.T) {
				pi := &PathItem{}
				op := &Operation{Summary: m.method}
				assignOperation(pi, m.method, op)
				assert.Equal(t, op, m.check(pi))
			})
		}
	})

	t.Run("unknown method is no-op", func(t *testing.T) {
		pi := &PathItem{}
		op := &Operation{Summary: "unknown"}
		assignOperation(pi, "UNKNOWN", op)
		assert.Nil(t, pi.Get)
		assert.Nil(t, pi.Post)
	})
}

func TestMultiMethodOperationID(t *testing.T) {
	t.Run("explicit ID on a fixed path gets method suffixes", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})
		spec.Route(r.HandleFunc("/items", dummyHandler).Methods(http.MethodGet, http.MethodHead)).
			OperationID("items")

		item := spec.Build(r).Paths["/items"]
		assert.Equal(t, "itemsGet", item.Get.OperationID)
		assert.Equal(t, "itemsHead", item.Head.OperationID)
	})

	t.Run("multi-method route gets unique operation IDs", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/items", dummyHandler).
			Methods(http.MethodGet, http.MethodPost)).
			Summary("Items endpoint")

		doc := spec.Build(r)
		pathItem := doc.Paths["/items"]
		require.NotNil(t, pathItem)
		require.NotNil(t, pathItem.Get)
		require.NotNil(t, pathItem.Post)

		// Each method should have its own operation object.
		assert.NotSame(t, pathItem.Get, pathItem.Post)
	})

	t.Run("named multi-method route gets suffixed operation IDs", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/items", dummyHandler).
			Methods(http.MethodGet, http.MethodPost).
			Name("items")).
			Summary("Items endpoint")

		doc := spec.Build(r)
		pathItem := doc.Paths["/items"]
		require.NotNil(t, pathItem)
		require.NotNil(t, pathItem.Get)
		require.NotNil(t, pathItem.Post)

		assert.Equal(t, "itemsGet", pathItem.Get.OperationID)
		assert.Equal(t, "itemsPost", pathItem.Post.OperationID)
	})

	t.Run("single method route keeps original operation ID", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/items", dummyHandler).
			Methods(http.MethodGet).
			Name("listItems")).
			Summary("List items")

		doc := spec.Build(r)
		pathItem := doc.Paths["/items"]
		require.NotNil(t, pathItem)
		require.NotNil(t, pathItem.Get)

		assert.Equal(t, "listItems", pathItem.Get.OperationID)
	})
}

func TestBuildSkipsBuildOnlyRoutes(t *testing.T) {
	t.Run("build-only route with Op is skipped", func(t *testing.T) {
		r := mux.NewRouter()
		r.HandleFunc("/internal", dummyHandler).
			Methods(http.MethodGet).
			Name("internal").
			BuildOnly()

		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})
		spec.Op("internal").Summary("Should not appear")

		doc := spec.Build(r)
		assert.Empty(t, doc.Paths)
	})

	t.Run("build-only route with Route is skipped", func(t *testing.T) {
		r := mux.NewRouter()
		route := r.HandleFunc("/internal", dummyHandler).
			Methods(http.MethodGet).
			BuildOnly()

		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})
		spec.Route(route).Summary("Should not appear")

		doc := spec.Build(r)
		assert.Empty(t, doc.Paths)
	})

	t.Run("non-build-only route still appears", func(t *testing.T) {
		r := mux.NewRouter()
		r.HandleFunc("/public", dummyHandler).
			Methods(http.MethodGet).
			Name("public")

		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})
		spec.Op("public").Summary("Public endpoint")

		doc := spec.Build(r)
		require.Contains(t, doc.Paths, "/public")
		require.NotNil(t, doc.Paths["/public"].Get)
		assert.Equal(t, "Public endpoint", doc.Paths["/public"].Get.Summary)
	})
}

func TestBuildSchemesAutoServers(t *testing.T) {
	t.Run("route schemes auto-populate operation servers", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/secure", dummyHandler).
			Methods(http.MethodGet).
			Schemes("https")).
			Summary("Secure endpoint")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/secure")
		require.NotNil(t, doc.Paths["/secure"].Get)
		require.Len(t, doc.Paths["/secure"].Get.Servers, 1)
		assert.Equal(t, "https://", doc.Paths["/secure"].Get.Servers[0].URL)
	})

	t.Run("multiple schemes generate multiple servers", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/dual", dummyHandler).
			Methods(http.MethodGet).
			Schemes("http", "https")).
			Summary("Dual scheme")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/dual")
		require.NotNil(t, doc.Paths["/dual"].Get)
		require.Len(t, doc.Paths["/dual"].Get.Servers, 2)
		assert.Equal(t, "http://", doc.Paths["/dual"].Get.Servers[0].URL)
		assert.Equal(t, "https://", doc.Paths["/dual"].Get.Servers[1].URL)
	})

	t.Run("schemes not added when builder has explicit servers", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/custom", dummyHandler).
			Methods(http.MethodGet).
			Schemes("https")).
			Summary("Custom server").
			Server(Server{URL: "https://custom.example.com", Description: "Custom"})

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/custom")
		require.NotNil(t, doc.Paths["/custom"].Get)
		require.Len(t, doc.Paths["/custom"].Get.Servers, 1)
		assert.Equal(t, "https://custom.example.com", doc.Paths["/custom"].Get.Servers[0].URL)
	})

	t.Run("no schemes means no auto servers", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/plain", dummyHandler).
			Methods(http.MethodGet)).
			Summary("Plain endpoint")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/plain")
		require.NotNil(t, doc.Paths["/plain"].Get)
		assert.Empty(t, doc.Paths["/plain"].Get.Servers)
	})

	t.Run("schemes not added when document has servers", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddServer(Server{URL: "https://api.example.com", Description: "Production"})

		spec.Route(r.HandleFunc("/secure", dummyHandler).
			Methods(http.MethodGet).
			Schemes("https")).
			Summary("Secure endpoint")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/secure")
		require.NotNil(t, doc.Paths["/secure"].Get)
		assert.Empty(t, doc.Paths["/secure"].Get.Servers)
		require.Len(t, doc.Servers, 1)
		assert.Equal(t, "https://api.example.com", doc.Servers[0].URL)
	})

	t.Run("schemes not added when path has servers", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"}).
			AddPathServer("/secure", Server{URL: "https://secure.example.com", Description: "Secure"})

		spec.Route(r.HandleFunc("/secure", dummyHandler).
			Methods(http.MethodGet).
			Schemes("https")).
			Summary("Secure endpoint")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/secure")
		require.NotNil(t, doc.Paths["/secure"].Get)
		assert.Empty(t, doc.Paths["/secure"].Get.Servers)
		require.Len(t, doc.Paths["/secure"].Servers, 1)
		assert.Equal(t, "https://secure.example.com", doc.Paths["/secure"].Servers[0].URL)
	})
}

func TestBuildHeadersAutoParameters(t *testing.T) {
	t.Run("headers auto-populate parameters", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/tenant", dummyHandler).
			Methods(http.MethodGet).
			Headers("X-Tenant-ID", "")).
			Summary("Tenant endpoint")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/tenant")
		require.NotNil(t, doc.Paths["/tenant"].Get)
		require.Len(t, doc.Paths["/tenant"].Get.Parameters, 1)
		param := doc.Paths["/tenant"].Get.Parameters[0]
		assert.Equal(t, "X-Tenant-Id", param.Name)
		assert.Equal(t, ParameterInHeader, param.In)
		assert.True(t, param.Required)
		assert.Equal(t, SchemaTypeString, param.Schema.Type)
		assert.Nil(t, param.Schema.Enum)
	})

	t.Run("headers with value set enum", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/json-only", dummyHandler).
			Methods(http.MethodGet).
			Headers("Content-Type", "application/json")).
			Summary("JSON only")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/json-only")
		require.NotNil(t, doc.Paths["/json-only"].Get)
		require.Len(t, doc.Paths["/json-only"].Get.Parameters, 1)
		param := doc.Paths["/json-only"].Get.Parameters[0]
		assert.Equal(t, "Content-Type", param.Name)
		assert.Equal(t, ParameterInHeader, param.In)
		assert.True(t, param.Required)
		require.Len(t, param.Schema.Enum, 1)
		assert.Equal(t, "application/json", param.Schema.Enum[0])
	})

	t.Run("user-defined header overrides auto-generated", func(t *testing.T) {
		tests := []struct {
			name        string
			routeHeader string
			paramName   string
			paramDesc   string
			path        string
		}{
			{
				name:        "exact case match",
				routeHeader: "X-Tenant-Id",
				paramName:   "X-Tenant-Id",
				paramDesc:   "Custom tenant header",
				path:        "/override",
			},
			{
				name:        "case-insensitive match",
				routeHeader: "X-Tenant-ID",
				paramName:   "x-tenant-id",
				paramDesc:   "Custom tenant lowercase",
				path:        "/ci",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				r := mux.NewRouter()
				spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

				spec.Route(r.HandleFunc(tt.path, dummyHandler).
					Methods(http.MethodGet).
					Headers(tt.routeHeader, "")).
					Summary("Override test").
					Parameter(&Parameter{
						Name:        tt.paramName,
						In:          ParameterInHeader,
						Description: tt.paramDesc,
						Required:    false,
						Schema:      &Schema{Type: SchemaTypeString},
					})

				doc := spec.Build(r)

				require.Contains(t, doc.Paths, tt.path)
				require.NotNil(t, doc.Paths[tt.path].Get)
				params := doc.Paths[tt.path].Get.Parameters
				require.Len(t, params, 1)
				assert.Equal(t, tt.paramName, params[0].Name)
				assert.Equal(t, tt.paramDesc, params[0].Description)
				assert.False(t, params[0].Required)
			})
		}
	})

	t.Run("headers combined with path params", func(t *testing.T) {
		r := mux.NewRouter()
		spec := NewSpec(Info{Title: "Test", Version: "1.0.0"})

		spec.Route(r.HandleFunc("/items/{id:uuid}", dummyHandler).
			Methods(http.MethodGet).
			Headers("X-Tenant-Id", "")).
			Summary("Get item with tenant")

		doc := spec.Build(r)

		require.Contains(t, doc.Paths, "/items/{id}")
		require.NotNil(t, doc.Paths["/items/{id}"].Get)
		params := doc.Paths["/items/{id}"].Get.Parameters
		require.Len(t, params, 2)

		// Path param should be first (from parsePath), header param appended.
		assert.Equal(t, "id", params[0].Name)
		assert.Equal(t, ParameterInPath, params[0].In)
		assert.Equal(t, "X-Tenant-Id", params[1].Name)
		assert.Equal(t, ParameterInHeader, params[1].In)
	})
}

func TestSpecFromDocuments(t *testing.T) {
	usersDoc := func() *Document {
		return &Document{
			OpenAPI: OpenAPIVersion,
			Info:    Info{Title: "Users", Version: "1.0.0"},
			Servers: []Server{{URL: "https://users.example.com"}},
			Tags:    []Tag{{Name: "users"}},
			Paths: map[string]*PathItem{
				"/api/v1/users": {Get: &Operation{OperationID: "listUsers"}},
			},
			Components: &Components{
				Schemas: map[string]*Schema{
					"User":  {Type: SchemaTypeObject},
					"Error": {Type: SchemaTypeObject},
				},
			},
		}
	}
	postsDoc := func() *Document {
		return &Document{
			OpenAPI: OpenAPIVersion,
			Info:    Info{Title: "Posts", Version: "2.0.0"},
			Servers: []Server{{URL: "https://posts.example.com"}},
			Tags:    []Tag{{Name: "posts"}},
			Paths: map[string]*PathItem{
				"/api/v1/posts": {Get: &Operation{OperationID: "listPosts"}},
			},
			Components: &Components{
				Schemas: map[string]*Schema{
					"Post":  {Type: SchemaTypeObject},
					"Error": {Type: SchemaTypeObject}, // identical to users' Error
				},
			},
		}
	}

	t.Run("single document", func(t *testing.T) {
		spec, err := SpecFromDocuments(usersDoc())
		require.NoError(t, err)

		doc := spec.Build(mux.NewRouter())
		assert.Equal(t, "Users", doc.Info.Title)
		assert.Contains(t, doc.Paths, "/api/v1/users")
		assert.Contains(t, doc.Components.Schemas, "User")
	})

	t.Run("accumulates multiple documents", func(t *testing.T) {
		spec, err := SpecFromDocuments(usersDoc(), postsDoc())
		require.NoError(t, err)

		doc := spec.Build(mux.NewRouter())
		assert.ElementsMatch(t, []string{"/api/v1/users", "/api/v1/posts"}, keysOfPaths(doc.Paths))
		assert.Contains(t, doc.Components.Schemas, "User")
		assert.Contains(t, doc.Components.Schemas, "Post")
		assert.Contains(t, doc.Components.Schemas, "Error")
		assert.Len(t, doc.Servers, 2)
	})

	t.Run("first document wins for Info", func(t *testing.T) {
		spec, err := SpecFromDocuments(usersDoc(), postsDoc())
		require.NoError(t, err)
		assert.Equal(t, "Users", spec.Build(mux.NewRouter()).Info.Title)
	})

	t.Run("same path different methods coexist", func(t *testing.T) {
		a := &Document{Paths: map[string]*PathItem{
			"/items": {Get: &Operation{OperationID: "list"}},
		}}
		b := &Document{Paths: map[string]*PathItem{
			"/items": {Post: &Operation{OperationID: "create"}},
		}}

		spec, err := SpecFromDocuments(a, b)
		require.NoError(t, err)

		item := spec.Build(mux.NewRouter()).Paths["/items"]
		require.NotNil(t, item.Get)
		require.NotNil(t, item.Post)
		assert.Equal(t, "list", item.Get.OperationID)
		assert.Equal(t, "create", item.Post.OperationID)
	})

	t.Run("same method same path conflicts", func(t *testing.T) {
		a := &Document{Paths: map[string]*PathItem{
			"/items": {Get: &Operation{OperationID: "a"}},
		}}
		b := &Document{Paths: map[string]*PathItem{
			"/items": {Get: &Operation{OperationID: "b"}},
		}}

		spec, err := SpecFromDocuments(a, b)
		require.Error(t, err)
		assert.Nil(t, spec)
		assert.Contains(t, err.Error(), "GET /items")
	})

	t.Run("identical components dedupe", func(t *testing.T) {
		spec, err := SpecFromDocuments(usersDoc(), postsDoc())
		require.NoError(t, err)
		// "Error" defined identically in both -> single entry, no conflict.
		assert.Contains(t, spec.Build(mux.NewRouter()).Components.Schemas, "Error")
	})

	t.Run("ingests all component types", func(t *testing.T) {
		doc := &Document{Components: &Components{
			Schemas:         map[string]*Schema{"S": {Type: SchemaTypeObject}},
			Responses:       map[string]*Response{"R": {Description: "ok"}},
			Parameters:      map[string]*Parameter{"P": {Name: "p", In: ParameterInQuery}},
			Examples:        map[string]*Example{"E": {Summary: "ex"}},
			RequestBodies:   map[string]*RequestBody{"B": {Description: "body"}},
			Headers:         map[string]*Header{"H": {Description: "hdr"}},
			SecuritySchemes: map[string]*SecurityScheme{"A": {Type: SecurityTypeHTTP, Scheme: "bearer"}},
			Links:           map[string]*Link{"L": {OperationID: "op"}},
			Callbacks:       map[string]*Callback{"C": {}},
			PathItems:       map[string]*PathItem{"I": {Get: &Operation{OperationID: "g"}}},
		}}

		spec, err := SpecFromDocuments(doc)
		require.NoError(t, err)

		comp := spec.Build(mux.NewRouter()).Components
		require.NotNil(t, comp)
		assert.Contains(t, comp.Schemas, "S")
		assert.Contains(t, comp.Responses, "R")
		assert.Contains(t, comp.Parameters, "P")
		assert.Contains(t, comp.Examples, "E")
		assert.Contains(t, comp.RequestBodies, "B")
		assert.Contains(t, comp.Headers, "H")
		assert.Contains(t, comp.SecuritySchemes, "A")
		assert.Contains(t, comp.Links, "L")
		assert.Contains(t, comp.Callbacks, "C")
		assert.Contains(t, comp.PathItems, "I")
	})

	t.Run("conflicting components error", func(t *testing.T) {
		a := &Document{Components: &Components{Schemas: map[string]*Schema{
			"Error": {Type: SchemaTypeObject},
		}}}
		b := &Document{Components: &Components{Schemas: map[string]*Schema{
			"Error": {Type: SchemaTypeString},
		}}}

		spec, err := SpecFromDocuments(a, b)
		require.Error(t, err)
		assert.Nil(t, spec)
		assert.Contains(t, err.Error(), "components.schemas")
	})

	t.Run("webhooks merge per-method", func(t *testing.T) {
		a := &Document{Webhooks: map[string]*PathItem{
			"event": {Post: &Operation{OperationID: "onEvent"}},
		}}
		b := &Document{Webhooks: map[string]*PathItem{
			"event": {Put: &Operation{OperationID: "onEventPut"}},
		}}

		spec, err := SpecFromDocuments(a, b)
		require.NoError(t, err)

		hook := spec.Build(mux.NewRouter()).Webhooks["event"]
		require.NotNil(t, hook.Post)
		require.NotNil(t, hook.Put)
	})

	t.Run("nil documents are skipped", func(t *testing.T) {
		spec, err := SpecFromDocuments(nil, usersDoc(), nil)
		require.NoError(t, err)
		assert.Contains(t, spec.Build(mux.NewRouter()).Paths, "/api/v1/users")
	})

	t.Run("no documents yields empty spec", func(t *testing.T) {
		spec, err := SpecFromDocuments()
		require.NoError(t, err)
		doc := spec.Build(mux.NewRouter())
		assert.Empty(t, doc.Paths)
	})

	t.Run("ingested paths combine with route operations", func(t *testing.T) {
		spec, err := SpecFromDocuments(usersDoc())
		require.NoError(t, err)

		r := mux.NewRouter()
		spec.Route(r.HandleFunc("/api/v1/extra", dummyHandler).Methods(http.MethodGet)).
			OperationID("extra").
			Response(http.StatusOK, nil)

		doc := spec.Build(r)
		assert.Contains(t, doc.Paths, "/api/v1/users") // ingested
		assert.Contains(t, doc.Paths, "/api/v1/extra") // route-derived
	})

	t.Run("serves via Handle", func(t *testing.T) {
		spec, err := SpecFromDocuments(usersDoc(), postsDoc())
		require.NoError(t, err)

		r := mux.NewRouter()
		spec.Handle(r, "/swagger", nil)

		req := httptest.NewRequest(http.MethodGet, "/swagger/schema.json", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		var doc Document
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &doc))
		assert.ElementsMatch(t, []string{"/api/v1/users", "/api/v1/posts"}, keysOfPaths(doc.Paths))
	})
}

func keysOfPaths(m map[string]*PathItem) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
