package mux

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRouteMatch(t *testing.T) {
	t.Run("matches path", func(t *testing.T) {
		router := NewRouter()
		handler := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})
		router.HandleFunc("/users/{id}", handler)

		req := httptest.NewRequest(http.MethodGet, "/users/42", nil)
		match := &RouteMatch{}
		assert.True(t, router.Match(req, match))
		assert.Equal(t, "42", match.Vars["id"])
	})

	t.Run("does not match wrong path", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/users/{id}", func(_ http.ResponseWriter, _ *http.Request) {})

		req := httptest.NewRequest(http.MethodGet, "/posts/42", nil)
		match := &RouteMatch{}
		assert.False(t, router.Match(req, match))
	})
}

func TestRouteMatchers(t *testing.T) {
	t.Run("method matcher", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).Methods(http.MethodPost)

		req := httptest.NewRequest(http.MethodPost, "/users", nil)
		match := &RouteMatch{}
		assert.True(t, router.Match(req, match))

		req = httptest.NewRequest(http.MethodGet, "/users", nil)
		match = &RouteMatch{}
		assert.False(t, router.Match(req, match))
	})

	t.Run("header matcher", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/api", func(_ http.ResponseWriter, _ *http.Request) {}).
			Headers("Content-Type", "application/json")

		req := httptest.NewRequest(http.MethodGet, "/api", nil)
		req.Header.Set("Content-Type", "application/json")
		match := &RouteMatch{}
		assert.True(t, router.Match(req, match))

		req = httptest.NewRequest(http.MethodGet, "/api", nil)
		req.Header.Set("Content-Type", "text/html")
		match = &RouteMatch{}
		assert.False(t, router.Match(req, match))
	})

	t.Run("header regex matcher", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/api", func(_ http.ResponseWriter, _ *http.Request) {}).
			HeadersRegexp("Content-Type", "application/.*")

		req := httptest.NewRequest(http.MethodGet, "/api", nil)
		req.Header.Set("Content-Type", "application/json")
		match := &RouteMatch{}
		assert.True(t, router.Match(req, match))

		req = httptest.NewRequest(http.MethodGet, "/api", nil)
		req.Header.Set("Content-Type", "text/html")
		match = &RouteMatch{}
		assert.False(t, router.Match(req, match))
	})

	t.Run("scheme matcher", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/secure", func(_ http.ResponseWriter, _ *http.Request) {}).
			Schemes("https")

		req := httptest.NewRequest(http.MethodGet, "https://example.com/secure", nil)
		match := &RouteMatch{}
		assert.True(t, router.Match(req, match))

		req = httptest.NewRequest(http.MethodGet, "http://example.com/secure", nil)
		match = &RouteMatch{}
		assert.False(t, router.Match(req, match))
	})

	t.Run("query matcher", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/search", func(_ http.ResponseWriter, _ *http.Request) {}).
			Queries("q", "{query}")

		req := httptest.NewRequest(http.MethodGet, "/search?q=golang", nil)
		match := &RouteMatch{}
		assert.True(t, router.Match(req, match))
		assert.Equal(t, "golang", match.Vars["query"])

		req = httptest.NewRequest(http.MethodGet, "/search", nil)
		match = &RouteMatch{}
		assert.False(t, router.Match(req, match))
	})

	t.Run("query matcher with pattern", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/page", func(_ http.ResponseWriter, _ *http.Request) {}).
			Queries("page", "{page:[0-9]+}")

		req := httptest.NewRequest(http.MethodGet, "/page?page=5", nil)
		match := &RouteMatch{}
		assert.True(t, router.Match(req, match))
		assert.Equal(t, "5", match.Vars["page"])

		req = httptest.NewRequest(http.MethodGet, "/page?page=abc", nil)
		match = &RouteMatch{}
		assert.False(t, router.Match(req, match))
	})
}

func TestRouteURLBuilding(t *testing.T) {
	t.Run("builds URL with optional variables", func(t *testing.T) {
		route := NewRouter().Host("{sub}.example.com").Path("/archive/{year?}/{month?}")

		u, err := route.URL("sub", "docs")
		require.NoError(t, err)
		assert.Equal(t, "http://docs.example.com/archive", u.String())

		u, err = route.URLPath("year", "2026", "month", "10")
		require.NoError(t, err)
		assert.Equal(t, "/archive/2026/10", u.Path)

		_, err = route.URLPath("month", "10")
		assert.ErrorContains(t, err, `"month" requires "year"`)
	})

	t.Run("builds URL with path variables", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users/{id}/posts/{pid}", func(_ http.ResponseWriter, _ *http.Request) {}).
			Name("user-post")

		u, err := route.URL("id", "42", "pid", "123")
		require.NoError(t, err)
		assert.Equal(t, "/users/42/posts/123", u.Path)
	})

	t.Run("builds URL with host and path", func(t *testing.T) {
		router := NewRouter()
		route := router.Host("{subdomain}.example.com").
			Path("/users/{id}").
			Name("user")

		u, err := route.URL("subdomain", "api", "id", "42")
		require.NoError(t, err)
		assert.Equal(t, "api.example.com", u.Host)
		assert.Equal(t, "/users/42", u.Path)
		assert.Equal(t, "http", u.Scheme)
	})

	t.Run("URLPath builds only path", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/articles/{category}/{id:[0-9]+}", func(_ http.ResponseWriter, _ *http.Request) {}).
			Name("article")

		u, err := route.URLPath("category", "tech", "id", "42")
		require.NoError(t, err)
		assert.Equal(t, "/articles/tech/42", u.Path)
		assert.Empty(t, u.Host)
	})

	t.Run("URLHost builds only host", func(t *testing.T) {
		router := NewRouter()
		route := router.Host("{sub}.example.com").
			Name("host-route")

		u, err := route.URLHost("sub", "api")
		require.NoError(t, err)
		assert.Equal(t, "api.example.com", u.Host)
	})

	t.Run("URL returns error for missing variable", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users/{id}", func(_ http.ResponseWriter, _ *http.Request) {}).
			Name("user")

		_, err := route.URL()
		assert.Error(t, err)
	})

	t.Run("URLPath errors when no path template", func(t *testing.T) {
		router := NewRouter()
		route := router.Host("example.com").Name("host-only")
		_, err := route.URLPath()
		assert.Error(t, err)
	})

	t.Run("URLHost errors when no host template", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/path", func(_ http.ResponseWriter, _ *http.Request) {}).
			Name("path-only")
		_, err := route.URLHost()
		assert.Error(t, err)
	})
}

func TestRouteInspection(t *testing.T) {
	t.Run("GetPathTemplate", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users/{id}", func(_ http.ResponseWriter, _ *http.Request) {})

		tpl, err := route.GetPathTemplate()
		require.NoError(t, err)
		assert.Equal(t, "/users/{id}", tpl)
	})

	t.Run("GetPathRegexp", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users/{id:[0-9]+}", func(_ http.ResponseWriter, _ *http.Request) {})

		re, err := route.GetPathRegexp()
		require.NoError(t, err)
		assert.Contains(t, re, "[0-9]+")
	})

	t.Run("GetHostTemplate", func(t *testing.T) {
		router := NewRouter()
		route := router.Host("{sub}.example.com")

		tpl, err := route.GetHostTemplate()
		require.NoError(t, err)
		assert.Equal(t, "{sub}.example.com", tpl)
	})

	t.Run("GetHostRegexp", func(t *testing.T) {
		router := NewRouter()
		route := router.Host("{sub}.example.com")

		re, err := route.GetHostRegexp()
		require.NoError(t, err)
		assert.NotEmpty(t, re)
		assert.Contains(t, re, "example")
	})

	t.Run("GetMethods", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			Methods(http.MethodGet, http.MethodPost)

		methods, err := route.GetMethods()
		require.NoError(t, err)
		assert.Contains(t, methods, http.MethodGet)
		assert.Contains(t, methods, http.MethodPost)
	})

	t.Run("GetMethods errors when no methods", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {})
		_, err := route.GetMethods()
		assert.Error(t, err)
	})

	t.Run("GetHeaders", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/api", func(_ http.ResponseWriter, _ *http.Request) {}).
			Headers("Content-Type", "application/json", "Accept", "text/html")

		headers, err := route.GetHeaders()
		require.NoError(t, err)
		assert.Equal(t, "application/json", headers["Content-Type"])
		assert.Equal(t, "text/html", headers["Accept"])
	})

	t.Run("GetHeaders errors when no headers", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {})
		_, err := route.GetHeaders()
		assert.Error(t, err)
	})

	t.Run("GetHeadersRegexp", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/api", func(_ http.ResponseWriter, _ *http.Request) {}).
			HeadersRegexp("Content-Type", "application/.*")

		headers, err := route.GetHeadersRegexp()
		require.NoError(t, err)
		re, ok := headers["Content-Type"]
		require.True(t, ok)
		assert.True(t, re.MatchString("application/json"))
		assert.False(t, re.MatchString("text/html"))
	})

	t.Run("GetHeadersRegexp errors when no header regexps", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {})
		_, err := route.GetHeadersRegexp()
		assert.Error(t, err)
	})

	t.Run("GetSchemes", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/secure", func(_ http.ResponseWriter, _ *http.Request) {}).
			Schemes("https", "wss")

		schemes, err := route.GetSchemes()
		require.NoError(t, err)
		assert.Equal(t, []string{"https", "wss"}, schemes)
	})

	t.Run("GetSchemes errors when no schemes", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {})
		_, err := route.GetSchemes()
		assert.Error(t, err)
	})

	t.Run("GetQueriesTemplates", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/search", func(_ http.ResponseWriter, _ *http.Request) {}).
			Queries("q", "{query}", "page", "{page:[0-9]+}")

		templates, err := route.GetQueriesTemplates()
		require.NoError(t, err)
		assert.Len(t, templates, 2)
	})

	t.Run("GetQueriesRegexp", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/search", func(_ http.ResponseWriter, _ *http.Request) {}).
			Queries("q", "{query}")

		regexps, err := route.GetQueriesRegexp()
		require.NoError(t, err)
		assert.Len(t, regexps, 1)
	})

	t.Run("GetVarNames", func(t *testing.T) {
		router := NewRouter()
		route := router.Host("{sub}.example.com").
			Path("/users/{id}")

		names, err := route.GetVarNames()
		require.NoError(t, err)
		assert.Contains(t, names, "sub")
		assert.Contains(t, names, "id")
	})

	t.Run("GetError returns nil for valid route", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {})
		assert.NoError(t, route.GetError())
	})

	t.Run("GetName", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).Name("users")
		assert.Equal(t, "users", route.GetName())
	})

	t.Run("GetHandler", func(t *testing.T) {
		router := NewRouter()
		h := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})
		route := router.Handle("/users", h)
		assert.NotNil(t, route.GetHandler())
	})
}

func TestRouteErrors(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*Router) *Route
	}{
		{
			name: "duplicate name error",
			setup: func(r *Router) *Route {
				return r.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
					Name("users").
					Name("users2")
			},
		},
		{
			name: "odd query pairs error",
			setup: func(r *Router) *Route {
				return r.HandleFunc("/search", func(_ http.ResponseWriter, _ *http.Request) {}).
					Queries("q")
			},
		},
		{
			name: "odd header pairs error",
			setup: func(r *Router) *Route {
				return r.HandleFunc("/api", func(_ http.ResponseWriter, _ *http.Request) {}).
					Headers("Content-Type")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter()
			route := tt.setup(router)
			assert.Error(t, route.GetError())
		})
	}
}

func TestRouteBuildOnly(t *testing.T) {
	t.Run("build only route does not match", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/internal", func(_ http.ResponseWriter, _ *http.Request) {}).
			Name("internal").
			BuildOnly()

		req := httptest.NewRequest(http.MethodGet, "/internal", nil)
		match := &RouteMatch{}
		assert.False(t, router.Match(req, match))
	})

	t.Run("build only route can build URLs", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/articles/{id}", func(_ http.ResponseWriter, _ *http.Request) {}).
			Name("article").
			BuildOnly()

		u, err := route.URL("id", "42")
		require.NoError(t, err)
		assert.Equal(t, "/articles/42", u.Path)
	})

	t.Run("IsBuildOnly returns true when set", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/old", func(_ http.ResponseWriter, _ *http.Request) {}).
			BuildOnly()
		assert.True(t, route.IsBuildOnly())
	})

	t.Run("IsBuildOnly returns false by default", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {})
		assert.False(t, route.IsBuildOnly())
	})
}

func TestRouteMetadata(t *testing.T) {
	t.Run("set and get metadata", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			Metadata("key", "value").
			Metadata("count", 42)

		md := route.GetMetadata()
		require.Len(t, md, 2)
		assert.Equal(t, "value", md["key"])
		assert.Equal(t, 42, md["count"])
	})

	t.Run("nil metadata by default", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {})
		assert.Nil(t, route.GetMetadata())
	})

	t.Run("MetadataContains", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			Metadata("key", "value")

		assert.True(t, route.MetadataContains("key"))
		assert.False(t, route.MetadataContains("missing"))
	})

	t.Run("GetMetadataValue", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			Metadata("key", "value")

		val, err := route.GetMetadataValue("key")
		require.NoError(t, err)
		assert.Equal(t, "value", val)

		_, err = route.GetMetadataValue("missing")
		assert.ErrorIs(t, err, ErrMetadataKeyNotFound)
	})

	t.Run("GetMetadataValueOr", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			Metadata("key", "value")

		assert.Equal(t, "value", route.GetMetadataValueOr("key", "fallback"))
		assert.Equal(t, "fallback", route.GetMetadataValueOr("missing", "fallback"))
	})

	t.Run("metadata accessible via CurrentRoute", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/users", func(_ http.ResponseWriter, r *http.Request) {
			route := CurrentRoute(r)
			val, err := route.GetMetadataValue("role")
			require.NoError(t, err)
			assert.Equal(t, "admin", val)
		}).Methods(http.MethodGet).Metadata("role", "admin")

		req := httptest.NewRequest(http.MethodGet, "/users", nil)
		rw := httptest.NewRecorder()
		router.ServeHTTP(rw, req)
	})

	t.Run("overwrite metadata key", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			Metadata("key", "first").
			Metadata("key", "second")

		val, err := route.GetMetadataValue("key")
		require.NoError(t, err)
		assert.Equal(t, "second", val)
	})

	t.Run("MetadataMap sets multiple keys", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			MetadataMap(map[any]any{"role": "admin", "limit": 100})

		md := route.GetMetadata()
		require.Len(t, md, 2)
		assert.Equal(t, "admin", md["role"])
		assert.Equal(t, 100, md["limit"])
	})

	t.Run("MetadataMap merges with existing", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			Metadata("existing", "value").
			MetadataMap(map[any]any{"new": "entry"})

		md := route.GetMetadata()
		require.Len(t, md, 2)
		assert.Equal(t, "value", md["existing"])
		assert.Equal(t, "entry", md["new"])
	})

	t.Run("MetadataMap overwrites existing keys", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			Metadata("key", "first").
			MetadataMap(map[any]any{"key": "second"})

		val, err := route.GetMetadataValue("key")
		require.NoError(t, err)
		assert.Equal(t, "second", val)
	})

	t.Run("MetadataMap with nil map is no-op", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			MetadataMap(nil)

		assert.Nil(t, route.GetMetadata())
	})

	t.Run("MetadataMap is chainable", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			MetadataMap(map[any]any{"a": 1}).
			MetadataMap(map[any]any{"b": 2})

		md := route.GetMetadata()
		require.Len(t, md, 2)
		assert.Equal(t, 1, md["a"])
		assert.Equal(t, 2, md["b"])
	})

	t.Run("MetadataFunc returns values based on request headers", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/users", func(_ http.ResponseWriter, r *http.Request) {
			md := RequestMetadata(r)
			require.NotNil(t, md)
			assert.Equal(t, "en", md["lang"])
		}).MetadataFunc(func(r *http.Request) map[any]any {
			return map[any]any{"lang": r.Header.Get("Accept-Language")}
		})

		req := httptest.NewRequest(http.MethodGet, "/users", nil)
		req.Header.Set("Accept-Language", "en")
		rw := httptest.NewRecorder()
		router.ServeHTTP(rw, req)
	})

	t.Run("MetadataFunc merged with static Metadata", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/users", func(_ http.ResponseWriter, r *http.Request) {
			md := RequestMetadata(r)
			require.NotNil(t, md)
			assert.Equal(t, "admin", md["role"])
			assert.Equal(t, "dynamic-value", md["dynamic"])
		}).Metadata("role", "admin").
			MetadataFunc(func(_ *http.Request) map[any]any {
				return map[any]any{"dynamic": "dynamic-value"}
			})

		req := httptest.NewRequest(http.MethodGet, "/users", nil)
		rw := httptest.NewRecorder()
		router.ServeHTTP(rw, req)
	})

	t.Run("MetadataFunc overrides static keys", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/users", func(_ http.ResponseWriter, r *http.Request) {
			md := RequestMetadata(r)
			require.NotNil(t, md)
			assert.Equal(t, "overridden", md["role"])
		}).Metadata("role", "admin").
			MetadataFunc(func(_ *http.Request) map[any]any {
				return map[any]any{"role": "overridden"}
			})

		req := httptest.NewRequest(http.MethodGet, "/users", nil)
		rw := httptest.NewRecorder()
		router.ServeHTTP(rw, req)
	})

	t.Run("RequestMetadata returns static metadata when no func set", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/users", func(_ http.ResponseWriter, r *http.Request) {
			md := RequestMetadata(r)
			require.NotNil(t, md)
			assert.Equal(t, "admin", md["role"])
		}).Metadata("role", "admin")

		req := httptest.NewRequest(http.MethodGet, "/users", nil)
		rw := httptest.NewRecorder()
		router.ServeHTTP(rw, req)
	})

	t.Run("RequestMetadata returns nil when no metadata at all", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/users", func(_ http.ResponseWriter, r *http.Request) {
			md := RequestMetadata(r)
			assert.Nil(t, md)
		})

		req := httptest.NewRequest(http.MethodGet, "/users", nil)
		rw := httptest.NewRecorder()
		router.ServeHTTP(rw, req)
	})
}

func TestRouteMethodMatcher(t *testing.T) {
	tests := []struct {
		name      string
		methods   []string
		reqMethod string
		expected  bool
	}{
		{
			name:      "matches correct method",
			methods:   []string{http.MethodGet, http.MethodPost},
			reqMethod: http.MethodGet,
			expected:  true,
		},
		{
			name:      "does not match wrong method",
			methods:   []string{http.MethodGet},
			reqMethod: http.MethodPost,
			expected:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := methodMatcher(tt.methods)
			req := httptest.NewRequest(tt.reqMethod, "/", nil)
			assert.Equal(t, tt.expected, m.Match(req, &RouteMatch{}))
		})
	}
}

func TestRouteHeaderMatcher(t *testing.T) {
	tests := []struct {
		name     string
		matcher  headerMatcher
		header   string
		value    string
		expected bool
	}{
		{
			name:     "matches header",
			matcher:  headerMatcher{"Content-Type": "application/json"},
			header:   "Content-Type",
			value:    "application/json",
			expected: true,
		},
		{
			name:     "matches header presence only",
			matcher:  headerMatcher{"X-Custom": ""},
			header:   "X-Custom",
			value:    "anything",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set(tt.header, tt.value)
			assert.Equal(t, tt.expected, tt.matcher.Match(req, &RouteMatch{}))
		})
	}
}

func TestRouteSkipClean(t *testing.T) {
	tests := []struct {
		name      string
		skipClean bool
		expected  bool
	}{
		{
			name:      "returns false by default",
			skipClean: false,
			expected:  false,
		},
		{
			name:      "returns true when router has SkipClean enabled",
			skipClean: true,
			expected:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter()
			if tt.skipClean {
				router.SkipClean(true)
			}
			route := router.HandleFunc("/test", func(_ http.ResponseWriter, _ *http.Request) {})
			assert.Equal(t, tt.expected, route.SkipClean())
		})
	}
}

func TestRouteBuildVarsFunc(t *testing.T) {
	t.Run("applies build vars function", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users/{id}", func(_ http.ResponseWriter, _ *http.Request) {}).
			Name("user").
			BuildVarsFunc(func(m map[string]string) map[string]string {
				m["id"] = fmt.Sprintf("prefix-%s", m["id"])
				return m
			})

		u, err := route.URL("id", "42")
		require.NoError(t, err)
		assert.Equal(t, "/users/prefix-42", u.Path)
	})

	t.Run("chains multiple build vars functions", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users/{id}", func(_ http.ResponseWriter, _ *http.Request) {}).
			Name("user").
			BuildVarsFunc(func(m map[string]string) map[string]string {
				m["id"] = fmt.Sprintf("a-%s", m["id"])
				return m
			}).
			BuildVarsFunc(func(m map[string]string) map[string]string {
				m["id"] = fmt.Sprintf("b-%s", m["id"])
				return m
			})

		u, err := route.URL("id", "42")
		require.NoError(t, err)
		assert.Equal(t, "/users/b-a-42", u.Path)
	})
}

func TestRouteMatchWithBuildVarsFunc(t *testing.T) {
	t.Run("applies buildVarsFunc on match", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/users/{id}", func(_ http.ResponseWriter, _ *http.Request) {}).
			BuildVarsFunc(func(m map[string]string) map[string]string {
				m["id"] = fmt.Sprintf("modified-%s", m["id"])
				return m
			})

		req := httptest.NewRequest(http.MethodGet, "/users/42", nil)
		match := &RouteMatch{}
		assert.True(t, router.Match(req, match))
		assert.Equal(t, "modified-42", match.Vars["id"])
	})
}

func TestRouteErrorPropagation(t *testing.T) {
	t.Run("Headers skipped when route has error", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/api", func(_ http.ResponseWriter, _ *http.Request) {}).
			Queries("q"). // odd pairs -> error
			Headers("Content-Type", "application/json")
		assert.Error(t, route.GetError())
	})

	t.Run("HeadersRegexp skipped when route has error", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/api", func(_ http.ResponseWriter, _ *http.Request) {}).
			Queries("q"). // odd pairs -> error
			HeadersRegexp("Content-Type", "application/.*")
		assert.Error(t, route.GetError())
	})

	t.Run("HeadersRegexp with invalid regex", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/api", func(_ http.ResponseWriter, _ *http.Request) {}).
			HeadersRegexp("Content-Type", "[invalid")
		assert.Error(t, route.GetError())
	})

	t.Run("Queries skipped when route has error", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/search", func(_ http.ResponseWriter, _ *http.Request) {}).
			Headers("odd"). // odd pairs -> error
			Queries("q", "{query}")
		assert.Error(t, route.GetError())
	})
}

func TestRouteInspectionWithErrors(t *testing.T) {
	tests := []struct {
		name string
		fn   func(*Route) (any, error)
	}{
		{
			name: "GetPathTemplate with route error",
			fn:   func(r *Route) (any, error) { return r.GetPathTemplate() },
		},
		{
			name: "GetPathRegexp with route error",
			fn:   func(r *Route) (any, error) { return r.GetPathRegexp() },
		},
		{
			name: "GetHostTemplate with route error",
			fn:   func(r *Route) (any, error) { return r.GetHostTemplate() },
		},
		{
			name: "GetHostRegexp with route error",
			fn:   func(r *Route) (any, error) { return r.GetHostRegexp() },
		},
		{
			name: "GetMethods with route error",
			fn:   func(r *Route) (any, error) { return r.GetMethods() },
		},
		{
			name: "GetHeaders with route error",
			fn:   func(r *Route) (any, error) { return r.GetHeaders() },
		},
		{
			name: "GetHeadersRegexp with route error",
			fn:   func(r *Route) (any, error) { return r.GetHeadersRegexp() },
		},
		{
			name: "GetQueriesTemplates with route error",
			fn:   func(r *Route) (any, error) { return r.GetQueriesTemplates() },
		},
		{
			name: "GetQueriesRegexp with route error",
			fn:   func(r *Route) (any, error) { return r.GetQueriesRegexp() },
		},
		{
			name: "GetSchemes with route error",
			fn:   func(r *Route) (any, error) { return r.GetSchemes() },
		},
		{
			name: "GetVarNames with route error",
			fn:   func(r *Route) (any, error) { return r.GetVarNames() },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter()
			errRoute := router.HandleFunc("/test", func(_ http.ResponseWriter, _ *http.Request) {}).
				Queries("odd") // odd pairs -> error
			_, err := tt.fn(errRoute)
			assert.Error(t, err)
		})
	}
}

func TestRouteURLWithErrors(t *testing.T) {
	errRoute := func() *Route {
		router := NewRouter()
		return router.HandleFunc("/test", func(_ http.ResponseWriter, _ *http.Request) {}).
			Queries("odd") // odd pairs -> error
	}

	t.Run("URL with route error", func(t *testing.T) {
		_, err := errRoute().URL()
		assert.Error(t, err)
	})

	t.Run("URLHost with route error", func(t *testing.T) {
		_, err := errRoute().URLHost()
		assert.Error(t, err)
	})

	t.Run("URLPath with route error", func(t *testing.T) {
		_, err := errRoute().URLPath()
		assert.Error(t, err)
	})

	t.Run("URL with odd pairs", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users/{id}", func(_ http.ResponseWriter, _ *http.Request) {}).
			Name("user")
		_, err := route.URL("id")
		assert.Error(t, err)
	})

	t.Run("URLHost with odd pairs", func(t *testing.T) {
		router := NewRouter()
		route := router.Host("{sub}.example.com").Name("host")
		_, err := route.URLHost("sub")
		assert.Error(t, err)
	})

	t.Run("URLPath with odd pairs", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users/{id}", func(_ http.ResponseWriter, _ *http.Request) {}).
			Name("user")
		_, err := route.URLPath("id")
		assert.Error(t, err)
	})
}

func TestRouteURLWithScheme(t *testing.T) {
	t.Run("URL uses buildScheme from Schemes", func(t *testing.T) {
		router := NewRouter()
		route := router.Host("{sub}.example.com").
			Path("/users/{id}").
			Schemes("https").
			Name("user")

		u, err := route.URL("sub", "api", "id", "42")
		require.NoError(t, err)
		assert.Equal(t, "https", u.Scheme)
	})

	t.Run("URLHost uses buildScheme from Schemes", func(t *testing.T) {
		router := NewRouter()
		route := router.Host("{sub}.example.com").
			Schemes("https").
			Name("host")

		u, err := route.URLHost("sub", "api")
		require.NoError(t, err)
		assert.Equal(t, "https", u.Scheme)
	})
}

func TestRouteGetNamedRoutes(t *testing.T) {
	t.Run("returns named routes map", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).Name("users")
		route := router.routes[0]
		named := route.getNamedRoutes()
		assert.NotNil(t, named)
		assert.Contains(t, named, "users")
	})
}

func TestRouteBuildVarsDirect(t *testing.T) {
	t.Run("returns vars when no buildVarsFunc and no parent", func(t *testing.T) {
		route := &Route{}
		vars := map[string]string{"id": "42"}
		result := route.buildVars(vars)
		assert.Equal(t, "42", result["id"])
	})

	t.Run("applies buildVarsFunc in buildVars", func(t *testing.T) {
		route := &Route{
			buildVarsFunc: func(m map[string]string) map[string]string {
				m["id"] = fmt.Sprintf("modified-%s", m["id"])
				return m
			},
		}
		vars := map[string]string{"id": "42"}
		result := route.buildVars(vars)
		assert.Equal(t, "modified-42", result["id"])
	})
}

func TestRouteMatchMethodNotAllowed(t *testing.T) {
	t.Run("sets MatchErr on method mismatch", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			Methods(http.MethodGet)

		req := httptest.NewRequest(http.MethodPost, "/users", nil)
		match := &RouteMatch{}
		assert.False(t, router.routes[0].Match(req, match))
		assert.Equal(t, ErrMethodMismatch, match.MatchErr)
	})

	t.Run("does not set MatchErr when path does not match", func(t *testing.T) {
		router := NewRouter()
		router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			Methods(http.MethodGet)

		req := httptest.NewRequest(http.MethodPost, "/posts", nil)
		match := &RouteMatch{}
		assert.False(t, router.routes[0].Match(req, match))
		assert.Nil(t, match.MatchErr)
	})

	t.Run("returns false when route has error", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/test", func(_ http.ResponseWriter, _ *http.Request) {}).
			Queries("odd") // odd pairs -> error

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		match := &RouteMatch{}
		assert.False(t, route.Match(req, match))
	})

	t.Run("returns false when host does not match", func(t *testing.T) {
		router := NewRouter()
		router.Host("example.com").Path("/test").HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})

		req := httptest.NewRequest(http.MethodGet, "http://other.com/test", nil)
		req.Host = "other.com"
		match := &RouteMatch{}
		assert.False(t, router.routes[0].Match(req, match))
	})
}

func TestRouteAddRegexpMatcherHostParent(t *testing.T) {
	t.Run("appends parent host template", func(t *testing.T) {
		router := NewRouter()
		parentRoute := router.Host("example.com")
		sub := parentRoute.Subrouter()
		childRoute := sub.Host("api")
		// Child host "api" should be appended with parent ".example.com"
		tpl, err := childRoute.GetHostTemplate()
		require.NoError(t, err)
		assert.Equal(t, "api.example.com", tpl)
	})
}

func TestRouteHostWithPort(t *testing.T) {
	t.Run("host:port template captures both variables", func(t *testing.T) {
		router := NewRouter()
		router.Host("{host:[^:]+}:{port}").
			Path("/test").
			HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Host = "example.com:8080"
		match := &RouteMatch{}
		require.True(t, router.Match(req, match))
		assert.Equal(t, "example.com", match.Vars["host"])
		assert.Equal(t, "8080", match.Vars["port"])
	})

	t.Run("host template without port matches request with port", func(t *testing.T) {
		router := NewRouter()
		router.Host("{sub}.example.com").
			Path("/test").
			HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Host = "api.example.com:443"
		match := &RouteMatch{}
		require.True(t, router.Match(req, match))
		assert.Equal(t, "api", match.Vars["sub"])
	})
}

func TestRoutePathSlashValidation(t *testing.T) {
	t.Run("path without leading slash returns error", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("users/{id}", func(_ http.ResponseWriter, _ *http.Request) {})
		assert.Error(t, route.GetError())
		assert.Contains(t, route.GetError().Error(), "must start with a slash")
	})

	t.Run("path prefix without leading slash returns error", func(t *testing.T) {
		router := NewRouter()
		route := router.NewRoute().PathPrefix("api")
		assert.Error(t, route.GetError())
		assert.Contains(t, route.GetError().Error(), "must start with a slash")
	})

	t.Run("path with leading slash works", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users/{id}", func(_ http.ResponseWriter, _ *http.Request) {})
		assert.NoError(t, route.GetError())
	})

	t.Run("path prefix with leading slash works", func(t *testing.T) {
		router := NewRouter()
		route := router.NewRoute().PathPrefix("/api")
		assert.NoError(t, route.GetError())
	})
}

func TestRouteInspectionMissingTemplate(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*Router) *Route
		fn    func(*Route) (any, error)
	}{
		{
			name:  "GetPathTemplate without path",
			setup: func(r *Router) *Route { return r.Host("example.com") },
			fn:    func(r *Route) (any, error) { return r.GetPathTemplate() },
		},
		{
			name:  "GetPathRegexp without path",
			setup: func(r *Router) *Route { return r.Host("example.com") },
			fn:    func(r *Route) (any, error) { return r.GetPathRegexp() },
		},
		{
			name: "GetHostTemplate without host",
			setup: func(r *Router) *Route {
				return r.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {})
			},
			fn: func(r *Route) (any, error) { return r.GetHostTemplate() },
		},
		{
			name: "GetHostRegexp without host",
			setup: func(r *Router) *Route {
				return r.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {})
			},
			fn: func(r *Route) (any, error) { return r.GetHostRegexp() },
		},
		{
			name: "GetQueriesTemplates without queries",
			setup: func(r *Router) *Route {
				return r.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {})
			},
			fn: func(r *Route) (any, error) { return r.GetQueriesTemplates() },
		},
		{
			name: "GetQueriesRegexp without queries",
			setup: func(r *Router) *Route {
				return r.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {})
			},
			fn: func(r *Route) (any, error) { return r.GetQueriesRegexp() },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter()
			route := tt.setup(router)
			_, err := tt.fn(route)
			assert.Error(t, err)
		})
	}
}

func TestRouteURLBuildErrors(t *testing.T) {
	t.Run("URL returns error for invalid host variable", func(t *testing.T) {
		router := NewRouter()
		route := router.Host("{sub:[a-z]+}.example.com").
			Path("/users/{id}").
			Name("user")

		_, err := route.URL("sub", "123", "id", "42")
		assert.Error(t, err)
	})

	t.Run("URLHost returns error for invalid host variable", func(t *testing.T) {
		router := NewRouter()
		route := router.Host("{sub:[a-z]+}.example.com").Name("host")

		_, err := route.URLHost("sub", "123")
		assert.Error(t, err)
	})

	t.Run("URLPath returns error for invalid path variable", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users/{id:[0-9]+}", func(_ http.ResponseWriter, _ *http.Request) {}).
			Name("user")

		_, err := route.URLPath("id", "abc")
		assert.Error(t, err)
	})
}

func TestRouteAddRegexpMatcherUniqueness(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*Router) *Route
	}{
		{
			name: "duplicate vars between host and path",
			setup: func(r *Router) *Route {
				return r.Host("{id}.example.com").Path("/users/{id}")
			},
		},
		{
			name: "duplicate vars between path and host",
			setup: func(r *Router) *Route {
				return r.NewRoute().Path("/users/{id}").Host("{id}.example.com")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter()
			route := tt.setup(router)
			assert.Error(t, route.GetError())
		})
	}
}

func TestRouteSchemeMatcher(t *testing.T) {
	tests := []struct {
		name        string
		scheme      string
		url         string
		clearScheme bool
		tls         bool
		expected    bool
	}{
		{
			name:     "matches https via URL scheme",
			scheme:   "https",
			url:      "https://example.com/",
			expected: true,
		},
		{
			name:     "matches http scheme",
			scheme:   "http",
			url:      "http://example.com/",
			expected: true,
		},
		{
			name:     "does not match wrong scheme",
			scheme:   "https",
			url:      "http://example.com/",
			expected: false,
		},
		{
			name:        "falls back to https when TLS is set",
			scheme:      "https",
			url:         "/",
			clearScheme: true,
			tls:         true,
			expected:    true,
		},
		{
			name:        "falls back to http when no TLS",
			scheme:      "http",
			url:         "/",
			clearScheme: true,
			tls:         false,
			expected:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := schemeMatcher{tt.scheme}
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			if tt.clearScheme {
				req.URL.Scheme = ""
			}
			if tt.tls {
				req.TLS = &tls.ConnectionState{}
			}
			assert.Equal(t, tt.expected, m.Match(req, &RouteMatch{}))
		})
	}
}

func TestRouteSourceIP(t *testing.T) {
	allowed := []string{"10.0.0.0/8", "192.0.2.7", "fc00::/7"}

	tests := []struct {
		name       string
		remoteAddr string
		expected   bool
	}{
		{name: "ipv4 in cidr with port", remoteAddr: "10.1.2.3:1234", expected: true},
		{name: "ipv4 exact address", remoteAddr: "192.0.2.7:80", expected: true},
		{name: "bare ipv4 without port", remoteAddr: "10.9.9.9", expected: true},
		{name: "ipv6 in cidr", remoteAddr: "[fd00::1]:443", expected: true},
		{name: "ipv4-mapped ipv6 in ipv4 cidr", remoteAddr: "[::ffff:10.0.0.1]:80", expected: true},
		{name: "ipv4 outside", remoteAddr: "203.0.113.1:1234", expected: false},
		{name: "neighbour of exact address", remoteAddr: "192.0.2.8:80", expected: false},
		{name: "ipv6 outside", remoteAddr: "[2001:db8::1]:443", expected: false},
		{name: "unparseable remote addr", remoteAddr: "garbage", expected: false},
		{name: "empty remote addr", remoteAddr: "", expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter()
			router.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}).SourceIP(allowed)

			req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
			req.RemoteAddr = tt.remoteAddr
			assert.Equal(t, tt.expected, router.Match(req, &RouteMatch{}))
		})
	}

	t.Run("does not mutate caller slice", func(t *testing.T) {
		in := []string{"10.0.0.0/8"}
		NewRouter().NewRoute().SourceIP(in)
		assert.Equal(t, []string{"10.0.0.0/8"}, in)
	})

	t.Run("empty list matches nothing", func(t *testing.T) {
		route := NewRouter().NewRoute().SourceIP(nil)
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		require.NoError(t, route.GetError())
		assert.False(t, route.Match(req, &RouteMatch{}))
	})

	t.Run("invalid entries set route error", func(t *testing.T) {
		for _, entry := range []string{"not-an-ip", "10.0.0.0/33", "10.0.0.1/"} {
			route := NewRouter().NewRoute().SourceIP([]string{entry})
			assert.ErrorContains(t, route.GetError(), entry)
		}
	})
}

func BenchmarkRouteSourceIP(b *testing.B) {
	route := NewRouter().NewRoute().SourceIP([]string{"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"})
	m := route.matchers[0]
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "192.168.1.1:5555"

	b.ReportAllocs()
	for b.Loop() {
		m.Match(req, nil)
	}
}

func FuzzRouteSourceIP(f *testing.F) {
	f.Add("10.0.0.0/8", "10.1.1.1:80")
	f.Add("::1", "[::1]:443")
	f.Fuzz(func(_ *testing.T, entry, remoteAddr string) {
		route := NewRouter().NewRoute().SourceIP([]string{entry})
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = remoteAddr
		route.Match(req, &RouteMatch{})
	})
}

func TestRouteDuplicateMethods(t *testing.T) {
	t.Run("second Methods call replaces first", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}).Methods(http.MethodGet).Methods(http.MethodPost)

		req := httptest.NewRequest(http.MethodPost, "/users", nil)
		match := &RouteMatch{}
		assert.True(t, route.Match(req, match), "POST should match after Methods(POST) replaces Methods(GET)")

		req = httptest.NewRequest(http.MethodGet, "/users", nil)
		match = &RouteMatch{}
		assert.False(t, route.Match(req, match), "GET should not match after Methods(POST) replaces Methods(GET)")
	})

	t.Run("second Methods call with multiple methods", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}).Methods(http.MethodGet, http.MethodPost).Methods(http.MethodPut, http.MethodPatch)

		req := httptest.NewRequest(http.MethodPut, "/users", nil)
		match := &RouteMatch{}
		assert.True(t, route.Match(req, match), "PUT should match")

		req = httptest.NewRequest(http.MethodPatch, "/users", nil)
		match = &RouteMatch{}
		assert.True(t, route.Match(req, match), "PATCH should match")

		req = httptest.NewRequest(http.MethodGet, "/users", nil)
		match = &RouteMatch{}
		assert.False(t, route.Match(req, match), "GET should not match after replacement")
	})

	t.Run("GetMethods returns methods from last call", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
			Methods(http.MethodGet).Methods(http.MethodPost, http.MethodPut)

		methods, err := route.GetMethods()
		require.NoError(t, err)
		assert.Equal(t, []string{http.MethodPost, http.MethodPut}, methods)
	})
}

func TestRouteUse(t *testing.T) {
	t.Run("applies route middleware", func(t *testing.T) {
		router := NewRouter()
		var order []string
		route := router.HandleFunc("/test", func(_ http.ResponseWriter, _ *http.Request) {
			order = append(order, "handler")
		})
		route.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, "route-mw")
				next.ServeHTTP(w, r)
			})
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		router.ServeHTTP(w, req)
		assert.Equal(t, []string{"route-mw", "handler"}, order)
	})

	t.Run("route middleware runs inside router middleware", func(t *testing.T) {
		router := NewRouter()
		var order []string
		router.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, "router-mw")
				next.ServeHTTP(w, r)
			})
		})
		route := router.HandleFunc("/test", func(_ http.ResponseWriter, _ *http.Request) {
			order = append(order, "handler")
		})
		route.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, "route-mw")
				next.ServeHTTP(w, r)
			})
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		router.ServeHTTP(w, req)
		assert.Equal(t, []string{"router-mw", "route-mw", "handler"}, order)
	})

	t.Run("is chainable", func(t *testing.T) {
		router := NewRouter()
		var count int
		mw := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				count++
				next.ServeHTTP(w, r)
			})
		}
		router.HandleFunc("/test", func(_ http.ResponseWriter, _ *http.Request) {}).
			Use(mw).Use(mw)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		router.ServeHTTP(w, req)
		assert.Equal(t, 2, count)
	})
}

func TestRouteGetHandlerWithMiddlewares(t *testing.T) {
	t.Run("returns nil when no handler", func(t *testing.T) {
		router := NewRouter()
		route := router.NewRoute().Path("/test")
		assert.Nil(t, route.GetHandlerWithMiddlewares())
	})

	t.Run("returns handler without middleware", func(t *testing.T) {
		router := NewRouter()
		h := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})
		route := router.Handle("/test", h)
		assert.NotNil(t, route.GetHandlerWithMiddlewares())
	})

	t.Run("wraps handler with route middleware only", func(t *testing.T) {
		router := NewRouter()
		var order []string
		router.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, "router-mw")
				next.ServeHTTP(w, r)
			})
		})
		route := router.HandleFunc("/test", func(_ http.ResponseWriter, _ *http.Request) {
			order = append(order, "handler")
		})
		route.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, "route-mw")
				next.ServeHTTP(w, r)
			})
		})

		h := route.GetHandlerWithMiddlewares()
		require.NotNil(t, h)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		h.ServeHTTP(w, req)
		// Should only include route middleware, not router middleware
		assert.Equal(t, []string{"route-mw", "handler"}, order)
	})
}

func TestRouteURLWithQueries(t *testing.T) {
	t.Run("builds URL with query variables", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/search", func(_ http.ResponseWriter, _ *http.Request) {}).
			Queries("q", "{query}", "page", "{page:[0-9]+}").
			Name("search")

		u, err := route.URL("query", "golang", "page", "1")
		require.NoError(t, err)
		assert.Equal(t, "/search", u.Path)
		assert.Equal(t, "q=golang&page=1", u.RawQuery)
	})

	t.Run("builds URL with path and query", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/users/{id}", func(_ http.ResponseWriter, _ *http.Request) {}).
			Queries("tab", "{tab}").
			Name("user")

		u, err := route.URL("id", "42", "tab", "settings")
		require.NoError(t, err)
		assert.Equal(t, "/users/42", u.Path)
		assert.Equal(t, "tab=settings", u.RawQuery)
	})

	t.Run("returns error for missing query variable", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/search", func(_ http.ResponseWriter, _ *http.Request) {}).
			Queries("q", "{query}").
			Name("search")

		_, err := route.URL()
		assert.Error(t, err)
	})

	t.Run("escapes query variable values", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/search", func(_ http.ResponseWriter, _ *http.Request) {}).
			Queries("q", "{query}").
			Name("search")

		u, err := route.URL("query", "hello world&foo=bar")
		require.NoError(t, err)
		assert.Equal(t, "q=hello+world%26foo%3Dbar", u.RawQuery)
	})
}

func TestRouteGetVarNamesWithQueries(t *testing.T) {
	t.Run("includes query variable names", func(t *testing.T) {
		router := NewRouter()
		route := router.HandleFunc("/search", func(_ http.ResponseWriter, _ *http.Request) {}).
			Queries("q", "{query}", "page", "{page:[0-9]+}")

		names, err := route.GetVarNames()
		require.NoError(t, err)
		assert.Contains(t, names, "query")
		assert.Contains(t, names, "page")
	})

	t.Run("includes host path and query vars", func(t *testing.T) {
		router := NewRouter()
		route := router.Host("{sub}.example.com").
			Path("/users/{id}").
			Queries("tab", "{tab}")

		names, err := route.GetVarNames()
		require.NoError(t, err)
		assert.Contains(t, names, "sub")
		assert.Contains(t, names, "id")
		assert.Contains(t, names, "tab")
	})
}

// --- Benchmarks ---

func BenchmarkRouteMatchSimple(b *testing.B) {
	router := NewRouter()
	router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {})
	route := router.routes[0]
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	b.ResetTimer()
	for b.Loop() {
		route.Match(req, &RouteMatch{})
	}
}

func BenchmarkRouteMatchWithVars(b *testing.B) {
	router := NewRouter()
	router.HandleFunc("/users/{id:[0-9]+}/posts/{pid}", func(_ http.ResponseWriter, _ *http.Request) {})
	route := router.routes[0]
	req := httptest.NewRequest(http.MethodGet, "/users/42/posts/123", nil)
	b.ResetTimer()
	for b.Loop() {
		route.Match(req, &RouteMatch{})
	}
}

func BenchmarkRouteMatchWithMethod(b *testing.B) {
	router := NewRouter()
	router.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {}).
		Methods(http.MethodGet, http.MethodPost)
	route := router.routes[0]
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	b.ResetTimer()
	for b.Loop() {
		route.Match(req, &RouteMatch{})
	}
}

func BenchmarkRouteMatchWithHost(b *testing.B) {
	router := NewRouter()
	router.Host("{sub}.example.com").Path("/users/{id}").
		HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})
	route := router.routes[0]
	req := httptest.NewRequest(http.MethodGet, "http://api.example.com/users/42", nil)
	req.Host = "api.example.com"
	b.ResetTimer()
	for b.Loop() {
		route.Match(req, &RouteMatch{})
	}
}

func BenchmarkRouteURLBuilding(b *testing.B) {
	router := NewRouter()
	route := router.Host("{sub}.example.com").
		Path("/users/{id}/posts/{pid}").
		Name("user-post")
	b.ResetTimer()
	for b.Loop() {
		route.URL("sub", "api", "id", "42", "pid", "123") //nolint:errcheck
	}
}

func BenchmarkRouteURLPath(b *testing.B) {
	router := NewRouter()
	route := router.HandleFunc("/users/{id:[0-9]+}/posts/{pid}", func(_ http.ResponseWriter, _ *http.Request) {}).
		Name("user-post")
	b.ResetTimer()
	for b.Loop() {
		route.URLPath("id", "42", "pid", "123") //nolint:errcheck
	}
}

func TestRouteSubrouter(t *testing.T) {
	t.Run("creates subrouter", func(t *testing.T) {
		router := NewRouter()
		sub := router.PathPrefix("/api").Subrouter()
		require.NotNil(t, sub)

		sub.HandleFunc("/users", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
		match := &RouteMatch{}
		assert.True(t, router.Match(req, match))
	})

	t.Run("subrouter does not match outside prefix", func(t *testing.T) {
		router := NewRouter()
		sub := router.PathPrefix("/api").Subrouter()
		sub.HandleFunc("/users", func(_ http.ResponseWriter, _ *http.Request) {})

		req := httptest.NewRequest(http.MethodGet, "/web/users", nil)
		match := &RouteMatch{}
		assert.False(t, router.Match(req, match))
	})

	t.Run("subrouter extracts variables", func(t *testing.T) {
		router := NewRouter()
		sub := router.PathPrefix("/api").Subrouter()
		sub.HandleFunc("/users/{id}", func(_ http.ResponseWriter, _ *http.Request) {})

		req := httptest.NewRequest(http.MethodGet, "/api/users/42", nil)
		match := &RouteMatch{}
		assert.True(t, router.Match(req, match))
		assert.Equal(t, "42", match.Vars["id"])
	})

	t.Run("subrouter shares named routes", func(t *testing.T) {
		router := NewRouter()
		sub := router.PathPrefix("/api").Subrouter()
		sub.HandleFunc("/users/{id}", func(_ http.ResponseWriter, _ *http.Request) {}).
			Name("api-user")

		route := router.Get("api-user")
		require.NotNil(t, route)
		assert.Equal(t, "api-user", route.GetName())
	})

	t.Run("subrouter inherits strictSlash", func(t *testing.T) {
		router := NewRouter()
		router.StrictSlash(true)
		sub := router.PathPrefix("/api").Subrouter()
		assert.True(t, sub.strictSlash)
	})

	t.Run("subrouter inherits skipClean", func(t *testing.T) {
		router := NewRouter()
		router.SkipClean(true)
		sub := router.PathPrefix("/api").Subrouter()
		assert.True(t, sub.skipClean)
	})

	t.Run("subrouter inherits useEncodedPath", func(t *testing.T) {
		router := NewRouter()
		router.UseEncodedPath()
		sub := router.PathPrefix("/api").Subrouter()
		assert.True(t, sub.useEncodedPath)
	})

	t.Run("subrouter strictSlash redirect works", func(t *testing.T) {
		router := NewRouter()
		router.StrictSlash(true)
		sub := router.PathPrefix("/api").Subrouter()
		sub.HandleFunc("/users/", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusPermanentRedirect, w.Code)
	})

	t.Run("subrouter MethodNotAllowedHandler is used on method mismatch", func(t *testing.T) {
		router := NewRouter()
		sub := router.PathPrefix("/api").Subrouter()
		sub.MethodNotAllowedHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusMethodNotAllowed)
			w.Write([]byte("custom 405"))
		})
		sub.HandleFunc("/data", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}).Methods(http.MethodPost)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/api/data", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
		assert.Equal(t, "custom 405", w.Body.String())
		assert.Contains(t, w.Header().Get("Allow"), http.MethodPost)
	})

	t.Run("subrouter middleware runs on MethodNotAllowedHandler", func(t *testing.T) {
		router := NewRouter()
		sub := router.PathPrefix("/api").Subrouter()

		var middlewareRan bool
		sub.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				middlewareRan = true
				next.ServeHTTP(w, r)
			})
		})
		sub.MethodNotAllowedHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusMethodNotAllowed)
		})
		sub.HandleFunc("/data", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}).Methods(http.MethodPost)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/api/data", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
		assert.True(t, middlewareRan, "subrouter middleware should run for MethodNotAllowedHandler")
	})

	t.Run("subrouter without MethodNotAllowedHandler falls back to parent", func(t *testing.T) {
		router := NewRouter()
		router.MethodNotAllowedHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusMethodNotAllowed)
			w.Write([]byte("parent 405"))
		})
		sub := router.PathPrefix("/api").Subrouter()
		sub.HandleFunc("/data", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}).Methods(http.MethodPost)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/api/data", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
		assert.Equal(t, "parent 405", w.Body.String())
	})
}
