package mux

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBraceIndices(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  []int
		expectErr bool
	}{
		{name: "no braces", input: "/foo/bar", expected: nil},
		{name: "single variable", input: "/foo/{id}", expected: []int{5, 9}},
		{name: "two variables", input: "/{a}/{b}", expected: []int{1, 4, 5, 8}},
		{name: "variable with pattern", input: "/{id:[0-9]+}", expected: []int{1, 12}},
		{name: "nested braces", input: "/{id:{nested}}", expected: []int{1, 14}},
		{name: "unbalanced open", input: "/{id", expectErr: true},
		{name: "unbalanced close", input: "/id}", expectErr: true},
		{name: "empty string", input: "", expected: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			idxs, err := braceIndices(tt.input)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expected, idxs)
			}
		})
	}
}

func TestCheckDuplicateVars(t *testing.T) {
	tests := []struct {
		name      string
		input     []string
		expectErr bool
	}{
		{name: "no duplicates", input: []string{"a", "b", "c"}, expectErr: false},
		{name: "with duplicates", input: []string{"a", "b", "a"}, expectErr: true},
		{name: "empty", input: nil, expectErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkDuplicateVars(tt.input)
			if tt.expectErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "duplicated route variable")
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGetHost(t *testing.T) {
	tests := []struct {
		name     string
		host     string
		expected string
	}{
		{name: "simple host", host: "example.com", expected: "example.com"},
		{name: "host with port", host: "example.com:8080", expected: "example.com:8080"},
		{name: "uppercase host", host: "Example.COM", expected: "example.com"},
		{name: "host with port uppercase", host: "Example.COM:443", expected: "example.com:443"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Host = tt.host
			assert.Equal(t, tt.expected, getHost(r))
		})
	}
}

func TestGetHostAbsoluteURL(t *testing.T) {
	t.Run("uses URL host for absolute URL", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "http://url-host.example.com/path", nil)
		r.Host = "header-host.example.com"
		assert.Equal(t, "url-host.example.com", getHost(r))
	})

	t.Run("uses URL host with port for absolute URL", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "http://url-host.example.com:8080/path", nil)
		r.Host = "header-host.example.com:9090"
		assert.Equal(t, "url-host.example.com:8080", getHost(r))
	})

	t.Run("uses Host header for relative URL", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/path", nil)
		r.Host = "header-host.example.com"
		assert.Equal(t, "header-host.example.com", getHost(r))
	})
}

func TestStripPort(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "host with port", input: "example.com:8080", expected: "example.com"},
		{name: "host without port", input: "example.com", expected: "example.com"},
		{name: "empty string", input: "", expected: ""},
		{name: "IPv6 style host with port", input: "::1:8080", expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, stripPort(tt.input))
		})
	}
}

func TestWildcardHostPort(t *testing.T) {
	t.Run("host template without port strips port before matching", func(t *testing.T) {
		rr, err := newRouteRegexp("{sub}.example.com", regexpTypeHost, routeRegexpOptions{})
		require.NoError(t, err)
		assert.True(t, rr.wildcardHostPort)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host = "api.example.com:8080"
		assert.True(t, rr.Match(req, &RouteMatch{}))
	})

	t.Run("host template with port captures port variable", func(t *testing.T) {
		rr, err := newRouteRegexp("{host:[^:]+}:{port}", regexpTypeHost, routeRegexpOptions{})
		require.NoError(t, err)
		assert.False(t, rr.wildcardHostPort)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host = "example.com:8080"
		assert.True(t, rr.Match(req, &RouteMatch{}))

		vars := rr.getURLVars("example.com:8080")
		assert.Equal(t, "example.com", vars["host"])
		assert.Equal(t, "8080", vars["port"])
	})

	t.Run("host template without port extracts vars correctly", func(t *testing.T) {
		hostRe, err := newRouteRegexp("{sub}.example.com", regexpTypeHost, routeRegexpOptions{})
		require.NoError(t, err)
		group := &routeRegexpGroup{host: hostRe}
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host = "api.example.com:9090"
		match := &RouteMatch{}
		group.setMatch(req, match, &Route{})
		assert.Equal(t, "api", match.Vars["sub"])
	})
}

func TestNewRouteRegexp(t *testing.T) {
	t.Run("simple path", func(t *testing.T) {
		rr, err := newRouteRegexp("/foo/bar", regexpTypePath, routeRegexpOptions{})
		require.NoError(t, err)
		assert.Equal(t, "/foo/bar", rr.template)
		assert.True(t, rr.regexp.MatchString("/foo/bar"))
		assert.False(t, rr.regexp.MatchString("/foo/baz"))
		assert.Empty(t, rr.varsN)
	})

	t.Run("path with variable", func(t *testing.T) {
		rr, err := newRouteRegexp("/users/{id}", regexpTypePath, routeRegexpOptions{})
		require.NoError(t, err)
		assert.Equal(t, "/users/{id}", rr.template)
		assert.True(t, rr.regexp.MatchString("/users/42"))
		assert.True(t, rr.regexp.MatchString("/users/abc"))
		assert.False(t, rr.regexp.MatchString("/users/"))
		assert.Equal(t, []string{"id"}, rr.varsN)
	})

	t.Run("path with pattern variable", func(t *testing.T) {
		rr, err := newRouteRegexp("/users/{id:[0-9]+}", regexpTypePath, routeRegexpOptions{})
		require.NoError(t, err)
		assert.True(t, rr.regexp.MatchString("/users/42"))
		assert.False(t, rr.regexp.MatchString("/users/abc"))
		assert.Equal(t, []string{"id"}, rr.varsN)
	})

	t.Run("multiple variables", func(t *testing.T) {
		rr, err := newRouteRegexp("/users/{id}/posts/{pid}", regexpTypePath, routeRegexpOptions{})
		require.NoError(t, err)
		assert.True(t, rr.regexp.MatchString("/users/42/posts/123"))
		assert.Equal(t, []string{"id", "pid"}, rr.varsN)
	})

	t.Run("host type", func(t *testing.T) {
		rr, err := newRouteRegexp("{subdomain}.example.com", regexpTypeHost, routeRegexpOptions{})
		require.NoError(t, err)
		assert.True(t, rr.matchHost)
		assert.True(t, rr.regexp.MatchString("api.example.com"))
		assert.Equal(t, []string{"subdomain"}, rr.varsN)
	})

	t.Run("prefix type", func(t *testing.T) {
		rr, err := newRouteRegexp("/api/v1", regexpTypePrefix, routeRegexpOptions{})
		require.NoError(t, err)
		assert.True(t, rr.wildcard)
		assert.True(t, rr.regexp.MatchString("/api/v1/users"))
		assert.True(t, rr.regexp.MatchString("/api/v1"))
		assert.False(t, rr.regexp.MatchString("/api/v2"))
	})

	t.Run("strict slash", func(t *testing.T) {
		rr, err := newRouteRegexp("/users", regexpTypePath, routeRegexpOptions{strictSlash: true})
		require.NoError(t, err)
		assert.True(t, rr.regexp.MatchString("/users"))
		assert.True(t, rr.regexp.MatchString("/users/"))
	})

	t.Run("strict slash with trailing slash template", func(t *testing.T) {
		rr, err := newRouteRegexp("/users/", regexpTypePath, routeRegexpOptions{strictSlash: true})
		require.NoError(t, err)
		assert.True(t, rr.regexp.MatchString("/users"))
		assert.True(t, rr.regexp.MatchString("/users/"))
	})

	t.Run("duplicate variables error", func(t *testing.T) {
		_, err := newRouteRegexp("/{id}/{id}", regexpTypePath, routeRegexpOptions{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "duplicated route variable")
	})

	t.Run("empty variable name error", func(t *testing.T) {
		_, err := newRouteRegexp("/{}", regexpTypePath, routeRegexpOptions{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "missing name")
	})

	t.Run("unbalanced braces error", func(t *testing.T) {
		_, err := newRouteRegexp("/{id", regexpTypePath, routeRegexpOptions{})
		assert.Error(t, err)
	})

	t.Run("invalid regex in variable pattern", func(t *testing.T) {
		_, err := newRouteRegexp("/{id:(}", regexpTypePath, routeRegexpOptions{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid pattern")
	})

	t.Run("capturing group in pattern returns error", func(t *testing.T) {
		_, err := newRouteRegexp("/{id:([0-9]+)}", regexpTypePath, routeRegexpOptions{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "capture groups")
	})

	t.Run("non-capturing group in pattern is allowed", func(t *testing.T) {
		rr, err := newRouteRegexp("/{id:(?:[0-9]+)}", regexpTypePath, routeRegexpOptions{})
		require.NoError(t, err)
		assert.True(t, rr.regexp.MatchString("/42"))
		assert.Equal(t, []string{"id"}, rr.varsN)
	})
}

func TestNewRouteRegexpOptional(t *testing.T) {
	tests := []struct {
		name     string
		template string
		strict   bool
		path     string
		vars     map[string]string
	}{
		{name: "both absent", template: "/archive/{year?}/{month?}", path: "/archive", vars: map[string]string{}},
		{name: "first present", template: "/archive/{year?}/{month?}", path: "/archive/2026", vars: map[string]string{"year": "2026"}},
		{name: "both present", template: "/archive/{year?}/{month?}", path: "/archive/2026/10", vars: map[string]string{"year": "2026", "month": "10"}},
		{name: "empty segment", template: "/archive/{year?}/{month?}", path: "/archive/"},
		{name: "too many segments", template: "/archive/{year?}/{month?}", path: "/archive/2026/10/1"},
		{name: "required before optional", template: "/users/{id}/{tab?}", path: "/users/42", vars: map[string]string{"id": "42"}},
		{name: "required missing", template: "/users/{id}/{tab?}", path: "/users"},
		{name: "pattern accepts", template: "/archive/{year?:[0-9]+}", path: "/archive/2026", vars: map[string]string{"year": "2026"}},
		{name: "pattern rejects", template: "/archive/{year?:[0-9]+}", path: "/archive/abc"},
		{name: "pattern skipped when absent", template: "/archive/{year?:[0-9]+}", path: "/archive", vars: map[string]string{}},
		{name: "macro accepts", template: "/archive/{year?:int}", path: "/archive/2026", vars: map[string]string{"year": "2026"}},
		{name: "length macro skipped when absent", template: "/hosts/{name?:domain}", path: "/hosts", vars: map[string]string{}},
		{name: "length macro rejects", template: "/hosts/{name?:domain}", path: fmt.Sprintf("/hosts/%s.com", strings.Repeat("a.", 130))},
		{name: "root absent", template: "/{page?}", path: "/", vars: map[string]string{}},
		{name: "root present", template: "/{page?}", path: "/about", vars: map[string]string{"page": "about"}},
		{name: "root empty path", template: "/{page?}", path: ""},
		{name: "strict slash absent", template: "/archive/{year?}", strict: true, path: "/archive/", vars: map[string]string{}},
		{name: "strict slash present", template: "/archive/{year?}", strict: true, path: "/archive/2026/", vars: map[string]string{"year": "2026"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr, err := newRouteRegexp(tt.template, regexpTypePath, routeRegexpOptions{strictSlash: tt.strict})
			require.NoError(t, err)
			assert.Equal(t, tt.template, rr.template)
			assert.Equal(t, tt.vars != nil, rr.matchAndValidate(tt.path))
			if tt.vars != nil {
				assert.Equal(t, tt.vars, rr.getURLVars(tt.path))
			}
		})
	}

	t.Run("compiled pattern", func(t *testing.T) {
		rr, err := newRouteRegexp("/archive/{year?}/{month?}", regexpTypePath, routeRegexpOptions{})
		require.NoError(t, err)
		assert.Equal(t, "^/archive(?:/([^/]+)(?:/([^/]+))?)?$", rr.regexp.String())
		assert.Equal(t, []string{"year", "month"}, rr.varsN)
	})

	errTests := []struct {
		name     string
		template string
		typ      regexpType
		errMsg   string
	}{
		{name: "required after optional", template: "/{a?}/{b}", typ: regexpTypePath, errMsg: "must be trailing"},
		{name: "literal after optional", template: "/{a?}/edit", typ: regexpTypePath, errMsg: "must be trailing"},
		{name: "suffix after optional", template: "/{a?}.json", typ: regexpTypePath, errMsg: "must be trailing"},
		{name: "literal between optionals", template: "/{a?}/x/{b?}", typ: regexpTypePath, errMsg: "must be trailing"},
		{name: "not a whole segment", template: "/file-{a?}", typ: regexpTypePath, errMsg: "whole path segment"},
		{name: "trailing slash after optional", template: "/archive/{year?}/", typ: regexpTypePath, errMsg: "must be trailing"},
		{name: "empty optional name", template: "/{?}", typ: regexpTypePath, errMsg: "missing name"},
		{name: "host", template: "{sub?}.example.com", typ: regexpTypeHost, errMsg: "only allowed in Path"},
		{name: "prefix", template: "/api/{v?}", typ: regexpTypePrefix, errMsg: "only allowed in Path"},
		{name: "query", template: "page={page?}", typ: regexpTypeQuery, errMsg: "only allowed in Path"},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newRouteRegexp(tt.template, tt.typ, routeRegexpOptions{})
			assert.ErrorContains(t, err, tt.errMsg)
		})
	}
}

func TestRouteRegexpMatch(t *testing.T) {
	tests := []struct {
		name       string
		template   string
		regexpType regexpType
		requestURL string
		host       string
		expected   bool
	}{
		{name: "path match", template: "/users/{id}", regexpType: regexpTypePath, requestURL: "/users/42", expected: true},
		{name: "path no match", template: "/users/{id:[0-9]+}", regexpType: regexpTypePath, requestURL: "/users/abc", expected: false},
		{
			name:       "host match",
			template:   "{sub}.example.com",
			regexpType: regexpTypeHost,
			requestURL: "http://api.example.com/",
			host:       "api.example.com",
			expected:   true,
		},
		{name: "query match", template: "page={page:[0-9]+}", regexpType: regexpTypeQuery, requestURL: "/search?page=42", expected: true},
		{name: "query no match", template: "page={page:[0-9]+}", regexpType: regexpTypeQuery, requestURL: "/search?page=abc", expected: false},
		{name: "query missing key", template: "page={page:[0-9]+}", regexpType: regexpTypeQuery, requestURL: "/search", expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr, err := newRouteRegexp(tt.template, tt.regexpType, routeRegexpOptions{})
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodGet, tt.requestURL, nil)
			if tt.host != "" {
				req.Host = tt.host
			}
			assert.Equal(t, tt.expected, rr.Match(req, &RouteMatch{}))
		})
	}
}

func TestRouteRegexpURL(t *testing.T) {
	tests := []struct {
		name      string
		template  string
		vars      map[string]string
		expected  string
		expectErr bool
		errMsg    string
	}{
		{name: "builds URL from variables", template: "/users/{id}/posts/{pid}", vars: map[string]string{"id": "42", "pid": "123"}, expected: "/users/42/posts/123"},
		{name: "missing variable", template: "/users/{id}", vars: map[string]string{}, expectErr: true, errMsg: "missing route variable"},
		{name: "variable does not match pattern", template: "/users/{id:[0-9]+}", vars: map[string]string{"id": "abc"}, expectErr: true, errMsg: "doesn't match"},
		{name: "no variables", template: "/static/path", vars: map[string]string{}, expected: "/static/path"},
		{name: "optional both absent", template: "/archive/{year?}/{month?}", vars: map[string]string{}, expected: "/archive"},
		{name: "optional first present", template: "/archive/{year?}/{month?}", vars: map[string]string{"year": "2026"}, expected: "/archive/2026"},
		{name: "optional both present", template: "/archive/{year?}/{month?}", vars: map[string]string{"year": "2026", "month": "10"}, expected: "/archive/2026/10"},
		{name: "optional later without earlier", template: "/archive/{year?}/{month?}", vars: map[string]string{"month": "10"}, expectErr: true, errMsg: `"month" requires "year"`},
		{name: "optional invalid value", template: "/archive/{year?:int}", vars: map[string]string{"year": "abc"}, expectErr: true, errMsg: "doesn't match"},
		{name: "optional empty value", template: "/archive/{year?}", vars: map[string]string{"year": ""}, expectErr: true, errMsg: "doesn't match"},
		{name: "required with optional absent", template: "/users/{id}/{tab?}", vars: map[string]string{"id": "42"}, expected: "/users/42"},
		{name: "required missing with optional", template: "/users/{id}/{tab?}", vars: map[string]string{"tab": "x"}, expectErr: true, errMsg: "missing route variable"},
		{name: "optional percent in prefix", template: "/100%/{x?}", vars: map[string]string{"x": "y"}, expected: "/100%/y"},
		{name: "root optional absent", template: "/{page?}", vars: map[string]string{}, expected: "/"},
		{name: "root optional present", template: "/{page?}", vars: map[string]string{"page": "about"}, expected: "/about"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr, err := newRouteRegexp(tt.template, regexpTypePath, routeRegexpOptions{})
			require.NoError(t, err)
			result, err := rr.url(tt.vars)
			if tt.expectErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestRouteRegexpGetURLVars(t *testing.T) {
	tests := []struct {
		name     string
		template string
		path     string
		expected map[string]string
	}{
		{name: "extracts variables", template: "/users/{id}/posts/{pid}", path: "/users/42/posts/123", expected: map[string]string{"id": "42", "pid": "123"}},
		{name: "no match returns nil", template: "/users/{id:[0-9]+}", path: "/posts/abc", expected: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr, err := newRouteRegexp(tt.template, regexpTypePath, routeRegexpOptions{})
			require.NoError(t, err)
			vars := rr.getURLVars(tt.path)
			if tt.expected == nil {
				assert.Nil(t, vars)
			} else {
				assert.Equal(t, tt.expected, vars)
			}
		})
	}
}

func TestNewRouteRegexpQueryNoEquals(t *testing.T) {
	t.Run("query template without equals sign", func(t *testing.T) {
		rr, err := newRouteRegexp("key", regexpTypeQuery, routeRegexpOptions{})
		require.NoError(t, err)
		assert.Equal(t, "key", rr.queryKey)
		assert.Empty(t, rr.varsN)
	})
}

func TestMatchQueryStringPresenceCheck(t *testing.T) {
	tests := []struct {
		name       string
		template   string
		requestURL string
		expected   bool
	}{
		{name: "empty template with missing key returns false", template: "key", requestURL: "/test", expected: false},
		{name: "empty template with key and empty value matches", template: "key", requestURL: "/test?key=", expected: true},
		{name: "query with vars missing key returns false", template: "page={page:[0-9]+}", requestURL: "/test", expected: false},
		{name: "query value not matching regexp returns false", template: "page={page:[0-9]+}", requestURL: "/test?page=abc", expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr, err := newRouteRegexp(tt.template, regexpTypeQuery, routeRegexpOptions{})
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodGet, tt.requestURL, nil)
			assert.Equal(t, tt.expected, rr.matchQueryString(req.URL.Query()))
		})
	}
}

func TestRouteRegexpMatchEncodedPath(t *testing.T) {
	t.Run("uses encoded path when useEncodedPath is true", func(t *testing.T) {
		// With useEncodedPath, Match() uses RawPath which preserves %2F as literal
		rr, err := newRouteRegexp("/users/{id}", regexpTypePath, routeRegexpOptions{useEncodedPath: true})
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodGet, "/users/hello%2Fworld", nil)
		// RawPath=/users/hello%2Fworld, [^/]+ matches "hello%2Fworld"
		assert.True(t, rr.Match(req, &RouteMatch{}))
	})
}

// --- Benchmarks ---

func BenchmarkBraceIndices(b *testing.B) {
	inputs := []string{
		"/foo/bar",
		"/{id}",
		"/{a}/{b}",
		"/{id:[0-9]+}",
		"/{sub}.example.com/{path}/{id:[0-9]+}",
	}
	b.ResetTimer()
	for b.Loop() {
		for _, s := range inputs {
			braceIndices(s) //nolint:errcheck
		}
	}
}

func BenchmarkNewRouteRegexp(b *testing.B) {
	b.ResetTimer()
	for b.Loop() {
		newRouteRegexp("/users/{id:[0-9]+}/posts/{pid}", regexpTypePath, routeRegexpOptions{}) //nolint:errcheck
	}
}

func BenchmarkRouteRegexpMatch(b *testing.B) {
	rr, _ := newRouteRegexp("/users/{id:[0-9]+}/posts/{pid}", regexpTypePath, routeRegexpOptions{})
	req := httptest.NewRequest(http.MethodGet, "/users/42/posts/123", nil)
	match := &RouteMatch{}
	b.ResetTimer()
	for b.Loop() {
		rr.Match(req, match)
	}
}

func BenchmarkRouteRegexpMatchOptional(b *testing.B) {
	rr, _ := newRouteRegexp("/archive/{year?:int}/{month?:int}", regexpTypePath, routeRegexpOptions{})
	req := httptest.NewRequest(http.MethodGet, "/archive/2026", nil)
	match := &RouteMatch{}
	b.ResetTimer()
	for b.Loop() {
		rr.Match(req, match)
	}
}

func BenchmarkRouteRegexpURL(b *testing.B) {
	rr, _ := newRouteRegexp("/users/{id:[0-9]+}/posts/{pid}", regexpTypePath, routeRegexpOptions{})
	values := map[string]string{"id": "42", "pid": "123"}
	b.ResetTimer()
	for b.Loop() {
		rr.url(values) //nolint:errcheck
	}
}

func BenchmarkRouteRegexpURLOptional(b *testing.B) {
	rr, _ := newRouteRegexp("/archive/{year?:int}/{month?:int}", regexpTypePath, routeRegexpOptions{})
	values := map[string]string{"year": "2026"}
	b.ResetTimer()
	for b.Loop() {
		rr.url(values) //nolint:errcheck
	}
}

func BenchmarkMatchQueryString(b *testing.B) {
	rr, _ := newRouteRegexp("page={page:[0-9]+}", regexpTypeQuery, routeRegexpOptions{})
	req := httptest.NewRequest(http.MethodGet, "/search?page=42&limit=10", nil)
	values := req.URL.Query()
	b.ResetTimer()
	for b.Loop() {
		rr.matchQueryString(values)
	}
}

func BenchmarkGetHost(b *testing.B) {
	req := httptest.NewRequest(http.MethodGet, "http://api.example.com:8080/", nil)
	req.Host = "api.example.com:8080"
	b.ResetTimer()
	for b.Loop() {
		getHost(req)
	}
}

func BenchmarkRouteRegexpGroupSetMatch(b *testing.B) {
	hostRe, _ := newRouteRegexp("{sub}.example.com", regexpTypeHost, routeRegexpOptions{})
	pathRe, _ := newRouteRegexp("/users/{id:[0-9]+}", regexpTypePath, routeRegexpOptions{})
	queryRe, _ := newRouteRegexp("page={page:[0-9]+}", regexpTypeQuery, routeRegexpOptions{})
	group := &routeRegexpGroup{host: hostRe, path: pathRe, queries: []*routeRegexp{queryRe}}
	req := httptest.NewRequest(http.MethodGet, "http://api.example.com/users/42?page=5", nil)
	req.Host = "api.example.com"
	route := &Route{}
	b.ResetTimer()
	for b.Loop() {
		match := &RouteMatch{}
		group.setMatch(req, match, route)
	}
}

// --- Fuzz ---

func FuzzBraceIndices(f *testing.F) {
	f.Add("")
	f.Add("/foo/bar")
	f.Add("/{id}")
	f.Add("/{a}/{b}")
	f.Add("/{id:[0-9]+}")
	f.Add("/{id:{nested}}")
	f.Add("/{id")
	f.Add("/id}")

	f.Fuzz(func(_ *testing.T, s string) {
		braceIndices(s) //nolint:errcheck
	})
}

func FuzzNewRouteRegexp(f *testing.F) {
	f.Add("/users/{id}")
	f.Add("/users/{id:[0-9]+}")
	f.Add("{sub}.example.com")
	f.Add("/api/v1")
	f.Add("page={page:[0-9]+}")
	f.Add("/{}")
	f.Add("/{a}/{b}/{c}")
	f.Add("/archive/{year?}/{month?}")
	f.Add("/{page?:int}")
	f.Add("/{a?}/{b}")

	f.Fuzz(func(_ *testing.T, tpl string) {
		newRouteRegexp(tpl, regexpTypePath, routeRegexpOptions{}) //nolint:errcheck
	})
}

func TestRouteRegexpGroupSetMatch(t *testing.T) {
	t.Run("extracts path variables", func(t *testing.T) {
		pathRe, err := newRouteRegexp("/users/{id}", regexpTypePath, routeRegexpOptions{})
		require.NoError(t, err)
		group := &routeRegexpGroup{path: pathRe}
		req := httptest.NewRequest(http.MethodGet, "/users/42", nil)
		match := &RouteMatch{}
		group.setMatch(req, match, &Route{})
		assert.Equal(t, "42", match.Vars["id"])
	})

	t.Run("extracts host variables", func(t *testing.T) {
		hostRe, err := newRouteRegexp("{sub}.example.com", regexpTypeHost, routeRegexpOptions{})
		require.NoError(t, err)
		group := &routeRegexpGroup{host: hostRe}
		req := httptest.NewRequest(http.MethodGet, "http://api.example.com/", nil)
		req.Host = "api.example.com"
		match := &RouteMatch{}
		group.setMatch(req, match, &Route{})
		assert.Equal(t, "api", match.Vars["sub"])
	})

	t.Run("extracts both host and path variables", func(t *testing.T) {
		hostRe, err := newRouteRegexp("{sub}.example.com", regexpTypeHost, routeRegexpOptions{})
		require.NoError(t, err)
		pathRe, err := newRouteRegexp("/users/{id}", regexpTypePath, routeRegexpOptions{})
		require.NoError(t, err)
		group := &routeRegexpGroup{host: hostRe, path: pathRe}
		req := httptest.NewRequest(http.MethodGet, "http://api.example.com/users/42", nil)
		req.Host = "api.example.com"
		match := &RouteMatch{}
		group.setMatch(req, match, &Route{})
		assert.Equal(t, "api", match.Vars["sub"])
		assert.Equal(t, "42", match.Vars["id"])
	})

	t.Run("extracts query variables", func(t *testing.T) {
		queryRe, err := newRouteRegexp("page={page:[0-9]+}", regexpTypeQuery, routeRegexpOptions{})
		require.NoError(t, err)
		group := &routeRegexpGroup{queries: []*routeRegexp{queryRe}}
		req := httptest.NewRequest(http.MethodGet, "/search?page=5", nil)
		match := &RouteMatch{}
		group.setMatch(req, match, &Route{})
		assert.Equal(t, "5", match.Vars["page"])
	})

	t.Run("extracts path variables with useEncodedPath", func(t *testing.T) {
		pathRe, err := newRouteRegexp("/users/{id}", regexpTypePath, routeRegexpOptions{useEncodedPath: true})
		require.NoError(t, err)
		group := &routeRegexpGroup{path: pathRe}
		req := httptest.NewRequest(http.MethodGet, "/users/hello%20world", nil)
		match := &RouteMatch{}
		group.setMatch(req, match, &Route{})
		assert.Equal(t, "hello world", match.Vars["id"])
	})

	t.Run("setVars returns false on no match", func(t *testing.T) {
		pathRe, err := newRouteRegexp("/users/{id:[0-9]+}", regexpTypePath, routeRegexpOptions{})
		require.NoError(t, err)
		dst := make(map[string]string)
		assert.False(t, pathRe.setVars("/posts/abc", dst))
		assert.Empty(t, dst)
	})

	t.Run("setVars writes directly into destination map", func(t *testing.T) {
		pathRe, err := newRouteRegexp("/users/{id}", regexpTypePath, routeRegexpOptions{})
		require.NoError(t, err)
		dst := make(map[string]string)
		assert.True(t, pathRe.setVars("/users/42", dst))
		assert.Equal(t, "42", dst["id"])
	})

	t.Run("query vars missing key skips extraction", func(t *testing.T) {
		queryRe, err := newRouteRegexp("page={page:[0-9]+}", regexpTypeQuery, routeRegexpOptions{})
		require.NoError(t, err)
		group := &routeRegexpGroup{queries: []*routeRegexp{queryRe}}
		req := httptest.NewRequest(http.MethodGet, "/search?other=5", nil)
		match := &RouteMatch{}
		group.setMatch(req, match, &Route{})
		assert.Empty(t, match.Vars["page"])
	})
}
