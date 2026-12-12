package mux

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"sync"
)

// Route inspection errors, returned by the Get* and URL* methods when the
// requested component was never defined on the route.
var (
	ErrRouteNoHost          = errors.New("mux: route doesn't have a host")
	ErrRouteNoPath          = errors.New("mux: route doesn't have a path")
	ErrRouteNoMethods       = errors.New("mux: route doesn't have methods")
	ErrRouteNoQueries       = errors.New("mux: route doesn't have queries")
	ErrRouteNoHeaders       = errors.New("mux: route doesn't have headers")
	ErrRouteNoHeaderRegexps = errors.New("mux: route doesn't have header regexps")
	ErrRouteNoSchemes       = errors.New("mux: route doesn't have schemes")
)

// matcher is the interface implemented by route matchers.
type matcher interface {
	Match(*http.Request, *RouteMatch) bool
}

// parentRoute is the interface implemented by types that can serve as
// a route's parent (Router or Route via subrouter).
type parentRoute interface {
	getNamedRoutes() map[string]*Route
	getRegexpGroup() *routeRegexpGroup
	buildVars(map[string]string) map[string]string
}

// Route stores information to match a request and build URLs.
type Route struct {
	parent       parentRoute
	handler      http.Handler
	matchers     []matcher
	middlewares  []MiddlewareFunc
	regexp       routeRegexpGroup
	name         string
	err          error
	metadata     map[any]any
	metadataFunc func(*http.Request) map[any]any
	namedRoutes  map[string]*Route
	buildOnly    bool

	strictSlash    bool
	skipClean      bool
	useEncodedPath bool
	buildVarsFunc  BuildVarsFunc
	buildScheme    string

	// staticCtx caches the routeContext for routes with no variables,
	// avoiding a heap allocation per request after the first dispatch.
	staticCtx     *routeContext
	staticCtxOnce sync.Once
}

// Match matches this route against the request.
func (r *Route) Match(req *http.Request, match *RouteMatch) bool {
	if r.err != nil {
		return false
	}

	var methodMismatch bool

	for _, m := range r.matchers {
		if !m.Match(req, match) {
			if _, ok := m.(methodMatcher); ok {
				methodMismatch = true
				continue
			}
			if match.MatchErr == ErrMethodMismatch {
				methodMismatch = true
				continue
			}
			return false
		}
	}

	if r.regexp.host != nil {
		if !r.regexp.host.Match(req, match) {
			return false
		}
	}

	if r.regexp.path != nil {
		if !r.regexp.path.Match(req, match) {
			return false
		}
	}

	for _, q := range r.regexp.queries {
		if !q.Match(req, match) {
			return false
		}
	}

	// If method didn't match but everything else did, record the mismatch.
	if methodMismatch {
		match.MatchErr = ErrMethodMismatch
		return false
	}

	// If the handler is a Router (subrouter), delegate to it.
	// If the subrouter has a MethodNotAllowedHandler and the prefix matched
	// but the method did not match, use the subrouter's handler so that
	// subrouter-level middleware (e.g. CORS) can intercept the 405.
	// Similarly, if the subrouter has a NotFoundHandler and the prefix
	// matched but no sub-route matched (and it's not a method mismatch),
	// use the subrouter's NotFoundHandler instead of propagating to the parent.
	if r.handler != nil {
		if router, ok := r.handler.(*Router); ok {
			if router.Match(req, match) {
				return true
			}
			if match.MatchErr == ErrMethodMismatch && router.MethodNotAllowedHandler != nil {
				allowed := allowedMethods(router, req)
				match.Route = r
				mnaHandler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					w.Header().Set("Allow", strings.Join(allowed, ", "))
					router.MethodNotAllowedHandler.ServeHTTP(w, req)
				})
				match.Handler = router.applyMiddleware(mnaHandler)
				match.MatchErr = nil
				match.methodNotAllowed = false
				r.regexp.setMatch(req, match, r)
				return true
			}
			if router.NotFoundHandler != nil && match.MatchErr != ErrMethodMismatch {
				match.Route = r
				match.Handler = router.applyMiddleware(router.NotFoundHandler)
				match.MatchErr = nil
				r.regexp.setMatch(req, match, r)
				return true
			}
			return false
		}
	}

	match.Route = r
	match.Handler = r.handler
	r.regexp.setMatch(req, match, r)

	if r.buildVarsFunc != nil {
		match.Vars = r.buildVarsFunc(match.Vars)
	}
	if r.parent != nil {
		match.Vars = r.parent.buildVars(match.Vars)
	}

	return true
}

// --- Matchers ---

// addMatcher adds a matcher to the route.
func (r *Route) addMatcher(m matcher) *Route {
	if r.err == nil {
		r.matchers = append(r.matchers, m)
	}
	return r
}

// addRegexpMatcher adds a regexp-based matcher for path, host, or query.
func (r *Route) addRegexpMatcher(tpl string, typ regexpType) error {
	if r.err != nil {
		return r.err
	}

	// Path and prefix templates must start with a slash.
	if typ == regexpTypePath || typ == regexpTypePrefix {
		if len(tpl) > 0 && tpl[0] != '/' {
			return fmt.Errorf("mux: path must start with a slash, got %q", tpl)
		}
	}

	// For path/prefix, prepend parent's path template if exists.
	if typ == regexpTypePath || typ == regexpTypePrefix {
		if r.parent != nil {
			if g := r.parent.getRegexpGroup(); g != nil && g.path != nil {
				tpl = strings.TrimRight(g.path.template, "/") + tpl
			}
		}
	}

	// For host, append parent's host template if exists.
	if typ == regexpTypeHost {
		if r.parent != nil {
			if g := r.parent.getRegexpGroup(); g != nil && g.host != nil {
				tpl = fmt.Sprintf("%s.%s", tpl, g.host.template)
			}
		}
	}

	rr, err := newRouteRegexp(tpl, typ, routeRegexpOptions{
		strictSlash:    r.strictSlash,
		useEncodedPath: r.useEncodedPath,
	})
	if err != nil {
		return err
	}

	switch typ {
	case regexpTypePath, regexpTypePrefix:
		// Check for unique vars between host and path.
		if r.regexp.host != nil {
			if err := uniqueVars(rr.varsN, r.regexp.host.varsN); err != nil {
				return err
			}
		}
		r.regexp.path = rr
	case regexpTypeHost:
		// Check for unique vars between host and path.
		if r.regexp.path != nil {
			if err := uniqueVars(rr.varsN, r.regexp.path.varsN); err != nil {
				return err
			}
		}
		r.regexp.host = rr
	case regexpTypeQuery:
		r.regexp.queries = append(r.regexp.queries, rr)
	}
	return nil
}

// Handler sets a handler for the route.
func (r *Route) Handler(handler http.Handler) *Route {
	if r.err == nil {
		r.handler = handler
	}
	return r
}

// HandlerFunc sets a handler function for the route.
func (r *Route) HandlerFunc(f func(http.ResponseWriter, *http.Request)) *Route {
	return r.Handler(http.HandlerFunc(f))
}

// GetHandler returns the handler for the route, if any.
func (r *Route) GetHandler() http.Handler {
	return r.handler
}

// Name sets the name for the route, used to build URLs.
// Returns an error if the name was already used.
func (r *Route) Name(name string) *Route {
	if r.name != "" {
		r.err = fmt.Errorf("mux: route already has name %q, can't set %q", r.name, name)
		return r
	}
	if r.err == nil {
		r.name = name
		if r.namedRoutes != nil {
			r.namedRoutes[name] = r
		}
	}
	return r
}

// GetName returns the name for the route, if any.
func (r *Route) GetName() string {
	return r.name
}

// Path adds a path matcher to the route per RFC 3986 Section 3.3.
func (r *Route) Path(tpl string) *Route {
	r.err = r.addRegexpMatcher(tpl, regexpTypePath)
	return r
}

// PathPrefix adds a path prefix matcher to the route per RFC 3986 Section 3.3.
func (r *Route) PathPrefix(tpl string) *Route {
	r.err = r.addRegexpMatcher(tpl, regexpTypePrefix)
	return r
}

// Host adds a host matcher to the route per RFC 9110 Section 7.2.
func (r *Route) Host(tpl string) *Route {
	r.err = r.addRegexpMatcher(tpl, regexpTypeHost)
	return r
}

// Methods adds a method matcher to the route. Methods are matched against
// the request method token defined in RFC 9110 Section 9. Per RFC 9110
// Section 9.3.2, declaring GET also implicitly accepts HEAD on the route.
// Calling Methods multiple times replaces the previous method matcher.
func (r *Route) Methods(methods ...string) *Route {
	for i, m := range methods {
		methods[i] = strings.ToUpper(m)
	}
	// Remove existing method matchers to allow replacing via chained calls.
	filtered := r.matchers[:0]
	for _, m := range r.matchers {
		if _, ok := m.(methodMatcher); !ok {
			filtered = append(filtered, m)
		}
	}
	r.matchers = filtered
	return r.addMatcher(methodMatcher(methods))
}

// Headers adds a matcher for request header values per RFC 9110 Section 5.1.
// It accepts pairs of header names and values. The value can be empty,
// in which case the matcher will only check for the header presence.
// Header keys are canonicalized at registration time so that matching
// against http.Header (which uses canonical keys) requires no per-request
// allocation.
func (r *Route) Headers(pairs ...string) *Route {
	if r.err == nil {
		m, err := mapFromPairsToString(pairs...)
		if err != nil {
			r.err = err
			return r
		}
		canonical := make(map[string]string, len(m))
		for k, v := range m {
			canonical[http.CanonicalHeaderKey(k)] = v
		}
		return r.addMatcher(headerMatcher(canonical))
	}
	return r
}

// HeadersRegexp adds a matcher for request header values using regexps.
// Header names are case-insensitive per RFC 9110 Section 5.1.
// Header keys are canonicalized at registration time so that matching
// against http.Header requires no per-request allocation.
func (r *Route) HeadersRegexp(pairs ...string) *Route {
	if r.err == nil {
		m, err := mapFromPairsToRegex(pairs...)
		if err != nil {
			r.err = err
			return r
		}
		canonical := make(map[string]*regexp.Regexp, len(m))
		for k, v := range m {
			canonical[http.CanonicalHeaderKey(k)] = v
		}
		return r.addMatcher(headerRegexMatcher(canonical))
	}
	return r
}

// Queries adds matchers for URL query values per RFC 3986 Section 3.4.
func (r *Route) Queries(pairs ...string) *Route {
	length, err := checkPairs(pairs...)
	if err != nil {
		r.err = err
		return r
	}
	for i := 0; i < length; i++ {
		if r.err = r.addRegexpMatcher(fmt.Sprintf("%s=%s", pairs[i*2], pairs[i*2+1]), regexpTypeQuery); r.err != nil {
			return r
		}
	}
	return r
}

// Schemes adds a matcher for URL schemes per RFC 9110 Section 4.2.
func (r *Route) Schemes(schemes ...string) *Route {
	for i, s := range schemes {
		schemes[i] = strings.ToLower(s)
	}
	if len(schemes) > 0 {
		r.buildScheme = schemes[0]
	}
	return r.addMatcher(schemeMatcher(schemes))
}

// SourceIP adds a matcher on the peer address in r.RemoteAddr. Entries are IP
// addresses or CIDR ranges. Matching happens before route middleware runs, so
// ProxyHeaders registered via Use does not affect it. An empty list matches
// nothing.
func (r *Route) SourceIP(entries []string) *Route {
	if r.err != nil {
		return r
	}
	prefixes := make(sourceIPMatcher, 0, len(entries))
	for _, entry := range entries {
		var prefix netip.Prefix
		var err error
		if strings.Contains(entry, "/") {
			prefix, err = netip.ParsePrefix(entry)
		} else {
			var addr netip.Addr
			addr, err = netip.ParseAddr(entry)
			prefix = netip.PrefixFrom(addr, addr.BitLen())
		}
		if err != nil {
			r.err = fmt.Errorf("mux: invalid source IP %q: %w", entry, err)
			return r
		}
		prefixes = append(prefixes, prefix)
	}
	return r.addMatcher(prefixes)
}

// BuildOnly sets the route to be used only for URL building,
// not for request matching.
func (r *Route) BuildOnly() *Route {
	r.buildOnly = true
	return r
}

// IsBuildOnly reports whether the route is used only for URL building
// and not for request matching.
func (r *Route) IsBuildOnly() bool {
	return r.buildOnly
}

// Metadata sets a key-value pair on the route's metadata map.
func (r *Route) Metadata(key any, value any) *Route {
	if r.metadata == nil {
		r.metadata = make(map[any]any)
	}
	r.metadata[key] = value
	return r
}

// MetadataMap merges all entries from m into the route's metadata map.
// Existing keys are overwritten.
func (r *Route) MetadataMap(m map[any]any) *Route {
	if len(m) == 0 {
		return r
	}
	if r.metadata == nil {
		r.metadata = make(map[any]any, len(m))
	}
	maps.Copy(r.metadata, m)
	return r
}

// MetadataFunc sets a function that produces dynamic metadata from the
// current request. The returned map is merged on top of the route's
// static metadata at request time and stored in the request context.
func (r *Route) MetadataFunc(fn func(*http.Request) map[any]any) *Route {
	r.metadataFunc = fn
	return r
}

// GetMetadata returns the metadata map for the route.
func (r *Route) GetMetadata() map[any]any {
	return r.metadata
}

// MetadataContains reports whether the key is present in the metadata map.
func (r *Route) MetadataContains(key any) bool {
	_, ok := r.metadata[key]
	return ok
}

// GetMetadataValue returns the value of a specific key in the metadata map.
// If the key is not present, ErrMetadataKeyNotFound is returned.
func (r *Route) GetMetadataValue(key any) (any, error) {
	value, ok := r.metadata[key]
	if !ok {
		return nil, ErrMetadataKeyNotFound
	}
	return value, nil
}

// GetMetadataValueOr returns the value of a specific key in the metadata map.
// If the key is not present, the fallback value is returned.
func (r *Route) GetMetadataValueOr(key any, fallback any) any {
	value, ok := r.metadata[key]
	if !ok {
		return fallback
	}
	return value
}

// Subrouter creates a new Router for the route.
func (r *Route) Subrouter() *Router {
	router := &Router{
		parent:         r,
		namedRoutes:    r.namedRoutes,
		strictSlash:    r.strictSlash,
		skipClean:      r.skipClean,
		useEncodedPath: r.useEncodedPath,
	}
	r.handler = router
	return router
}

// SkipClean reports whether the path cleaning is disabled for this route.
func (r *Route) SkipClean() bool {
	return r.skipClean
}

// MatcherFunc adds a custom matcher function to the route.
func (r *Route) MatcherFunc(f MatcherFunc) *Route {
	return r.addMatcher(f)
}

// BuildVarsFunc adds a custom variable builder function to the route.
func (r *Route) BuildVarsFunc(f BuildVarsFunc) *Route {
	if r.buildVarsFunc != nil {
		old := r.buildVarsFunc
		r.buildVarsFunc = func(m map[string]string) map[string]string {
			return f(old(m))
		}
	} else {
		r.buildVarsFunc = f
	}
	return r
}

// Use appends MiddlewareFuncs to the route's middleware chain.
// Route middleware wraps the handler before router middleware (innermost).
// Unlike Router.Use, this method returns the route for chaining.
func (r *Route) Use(mwf ...MiddlewareFunc) *Route {
	r.middlewares = append(r.middlewares, mwf...)
	return r
}

// applyMiddleware wraps the handler with all route-level middleware.
func (r *Route) applyMiddleware(handler http.Handler) http.Handler {
	for i := len(r.middlewares) - 1; i >= 0; i-- {
		handler = r.middlewares[i].Middleware(handler)
	}
	return handler
}

// GetHandlerWithMiddlewares returns the handler wrapped with route-level
// middleware only (not router middleware). Returns nil if no handler is set.
func (r *Route) GetHandlerWithMiddlewares() http.Handler {
	if r.handler == nil {
		return nil
	}
	return r.applyMiddleware(r.handler)
}

// --- URL Building ---

// URL builds a URL for the route per RFC 3986 Section 5.3 (component
// recomposition). It accepts a sequence of key/value pairs for the route
// variables. Returns an error if the route has no path template or if a
// variable is missing/invalid.
func (r *Route) URL(pairs ...string) (*url.URL, error) {
	if r.err != nil {
		return nil, r.err
	}
	values, err := r.prepareVars(pairs...)
	if err != nil {
		return nil, err
	}
	var scheme, host, path string
	if r.regexp.host != nil {
		if host, err = r.regexp.host.url(values); err != nil {
			return nil, err
		}
		scheme = "http"
		if r.buildScheme != "" {
			scheme = r.buildScheme
		}
	}
	if r.regexp.path != nil {
		if path, err = r.regexp.path.url(values); err != nil {
			return nil, err
		}
	}
	var rawQuery string
	if len(r.regexp.queries) > 0 {
		queryParts := make([]string, 0, len(r.regexp.queries))
		for _, q := range r.regexp.queries {
			qv, qErr := q.url(values)
			if qErr != nil {
				return nil, qErr
			}
			queryParts = append(queryParts, fmt.Sprintf("%s=%s", q.queryKey, qv))
		}
		rawQuery = strings.Join(queryParts, "&")
	}
	return &url.URL{
		Scheme:   scheme,
		Host:     host,
		Path:     path,
		RawQuery: rawQuery,
	}, nil
}

// URLHost builds the host part of the URL per RFC 3986 Section 3.2.2.
func (r *Route) URLHost(pairs ...string) (*url.URL, error) {
	if r.err != nil {
		return nil, r.err
	}
	values, err := r.prepareVars(pairs...)
	if err != nil {
		return nil, err
	}
	if r.regexp.host == nil {
		return nil, ErrRouteNoHost
	}
	host, err := r.regexp.host.url(values)
	if err != nil {
		return nil, err
	}
	scheme := "http"
	if r.buildScheme != "" {
		scheme = r.buildScheme
	}
	return &url.URL{
		Scheme: scheme,
		Host:   host,
	}, nil
}

// URLPath builds the path part of the URL per RFC 3986 Section 3.3.
func (r *Route) URLPath(pairs ...string) (*url.URL, error) {
	if r.err != nil {
		return nil, r.err
	}
	values, err := r.prepareVars(pairs...)
	if err != nil {
		return nil, err
	}
	if r.regexp.path == nil {
		return nil, ErrRouteNoPath
	}
	path, err := r.regexp.path.url(values)
	if err != nil {
		return nil, err
	}
	return &url.URL{
		Path: path,
	}, nil
}

// prepareVars converts key/value pairs to a map and applies buildVarsFunc.
func (r *Route) prepareVars(pairs ...string) (map[string]string, error) {
	m, err := mapFromPairsToString(pairs...)
	if err != nil {
		return nil, err
	}
	return r.buildVarsFrom(m), nil
}

// buildVarsFrom applies the buildVarsFunc chain to the given vars.
func (r *Route) buildVarsFrom(m map[string]string) map[string]string {
	if r.buildVarsFunc != nil {
		m = r.buildVarsFunc(m)
	}
	if r.parent != nil {
		m = r.parent.buildVars(m)
	}
	return m
}

// --- Inspection ---

// GetPathTemplate returns the template for the route path, if defined.
func (r *Route) GetPathTemplate() (string, error) {
	if r.err != nil {
		return "", r.err
	}
	if r.regexp.path == nil {
		return "", ErrRouteNoPath
	}
	return r.regexp.path.template, nil
}

// GetPathRegexp returns the compiled regexp for the route path, if defined.
func (r *Route) GetPathRegexp() (string, error) {
	if r.err != nil {
		return "", r.err
	}
	if r.regexp.path == nil {
		return "", ErrRouteNoPath
	}
	return r.regexp.path.regexp.String(), nil
}

// GetHostTemplate returns the template for the route host, if defined.
func (r *Route) GetHostTemplate() (string, error) {
	if r.err != nil {
		return "", r.err
	}
	if r.regexp.host == nil {
		return "", ErrRouteNoHost
	}
	return r.regexp.host.template, nil
}

// GetHostRegexp returns the compiled regexp for the route host, if defined.
func (r *Route) GetHostRegexp() (string, error) {
	if r.err != nil {
		return "", r.err
	}
	if r.regexp.host == nil {
		return "", ErrRouteNoHost
	}
	return r.regexp.host.regexp.String(), nil
}

// GetMethods returns the methods the route matches against.
func (r *Route) GetMethods() ([]string, error) {
	if r.err != nil {
		return nil, r.err
	}
	for _, m := range r.matchers {
		if methods, ok := m.(methodMatcher); ok {
			return []string(methods), nil
		}
	}
	return nil, ErrRouteNoMethods
}

// GetQueriesTemplates returns the query templates for the route.
func (r *Route) GetQueriesTemplates() ([]string, error) {
	if r.err != nil {
		return nil, r.err
	}
	if len(r.regexp.queries) == 0 {
		return nil, ErrRouteNoQueries
	}
	templates := make([]string, len(r.regexp.queries))
	for i, q := range r.regexp.queries {
		templates[i] = fmt.Sprintf("%s=%s", q.queryKey, q.template)
	}
	return templates, nil
}

// GetQueriesRegexp returns the compiled query regexps for the route.
func (r *Route) GetQueriesRegexp() ([]string, error) {
	if r.err != nil {
		return nil, r.err
	}
	if len(r.regexp.queries) == 0 {
		return nil, ErrRouteNoQueries
	}
	regexps := make([]string, len(r.regexp.queries))
	for i, q := range r.regexp.queries {
		regexps[i] = q.regexp.String()
	}
	return regexps, nil
}

// GetHeaders returns the header matchers for the route as a map of
// header names to expected values. Header names are in canonical form.
func (r *Route) GetHeaders() (map[string]string, error) {
	if r.err != nil {
		return nil, r.err
	}
	for _, m := range r.matchers {
		if headers, ok := m.(headerMatcher); ok {
			return map[string]string(headers), nil
		}
	}
	return nil, ErrRouteNoHeaders
}

// GetHeadersRegexp returns the header regex matchers for the route as a map
// of header names to compiled regular expressions. Header names are in
// canonical form.
func (r *Route) GetHeadersRegexp() (map[string]*regexp.Regexp, error) {
	if r.err != nil {
		return nil, r.err
	}
	for _, m := range r.matchers {
		if headers, ok := m.(headerRegexMatcher); ok {
			return map[string]*regexp.Regexp(headers), nil
		}
	}
	return nil, ErrRouteNoHeaderRegexps
}

// GetSchemes returns the schemes the route matches against.
func (r *Route) GetSchemes() ([]string, error) {
	if r.err != nil {
		return nil, r.err
	}
	for _, m := range r.matchers {
		if schemes, ok := m.(schemeMatcher); ok {
			return []string(schemes), nil
		}
	}
	return nil, ErrRouteNoSchemes
}

// GetVarNames returns the variable names for the route, including
// host, path, and query variable names.
func (r *Route) GetVarNames() ([]string, error) {
	if r.err != nil {
		return nil, r.err
	}
	var varNames []string
	if r.regexp.host != nil {
		varNames = append(varNames, r.regexp.host.varsN...)
	}
	if r.regexp.path != nil {
		varNames = append(varNames, r.regexp.path.varsN...)
	}
	for _, q := range r.regexp.queries {
		varNames = append(varNames, q.varsN...)
	}
	return varNames, nil
}

// GetError returns any error that was set on the route.
func (r *Route) GetError() error {
	return r.err
}

// --- parentRoute interface implementation ---

func (r *Route) getNamedRoutes() map[string]*Route {
	return r.namedRoutes
}

func (r *Route) getRegexpGroup() *routeRegexpGroup {
	return &r.regexp
}

func (r *Route) buildVars(m map[string]string) map[string]string {
	if r.buildVarsFunc != nil {
		m = r.buildVarsFunc(m)
	}
	if r.parent != nil {
		m = r.parent.buildVars(m)
	}
	return m
}

// --- Internal matchers ---

// methodMatcher matches the request method token (RFC 9110 Section 9)
// against a list of allowed methods. Per RFC 9110 Section 9.1 and 9.3.2,
// HEAD is treated as identical to GET for the purpose of routing: any
// route that allows GET also implicitly allows HEAD, unless HEAD is
// listed explicitly (in which case the literal list applies).
type methodMatcher []string

func (m methodMatcher) Match(r *http.Request, _ *RouteMatch) bool {
	if matchInArray([]string(m), r.Method) {
		return true
	}
	// RFC 9110 Section 9.3.2: the HEAD method is identical to GET except
	// that the server MUST NOT send content in the response. A resource
	// that supports GET MUST also support HEAD.
	if r.Method == http.MethodHead && matchInArray([]string(m), http.MethodGet) {
		return true
	}
	return false
}

// headerMatcher matches request headers against expected values.
// Header names are case-insensitive per RFC 9110 Section 5.1.
type headerMatcher map[string]string

func (m headerMatcher) Match(r *http.Request, _ *RouteMatch) bool {
	return matchMapWithString(map[string]string(m), map[string][]string(r.Header), false)
}

// headerRegexMatcher matches request headers against regexp patterns.
// Header names are case-insensitive per RFC 9110 Section 5.1.
type headerRegexMatcher map[string]*regexp.Regexp

func (m headerRegexMatcher) Match(r *http.Request, _ *RouteMatch) bool {
	return matchMapWithRegex(map[string]*regexp.Regexp(m), map[string][]string(r.Header), false)
}

// schemeMatcher matches the request URL scheme per RFC 9110 Section 4.2.
// Schemes are case-insensitive per RFC 3986 Section 3.1.
type schemeMatcher []string

func (m schemeMatcher) Match(r *http.Request, _ *RouteMatch) bool {
	scheme := r.URL.Scheme
	// Infer scheme from TLS state when not explicitly set,
	// per RFC 9110 Section 4.2.1 (http) and 2.7.2 (https).
	if scheme == "" {
		if r.TLS != nil {
			scheme = "https"
		} else {
			scheme = "http"
		}
	}
	return matchInArray([]string(m), scheme)
}

type sourceIPMatcher []netip.Prefix

func (m sourceIPMatcher) Match(r *http.Request, _ *RouteMatch) bool {
	var addr netip.Addr
	if ap, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		addr = ap.Addr()
	} else if a, err := netip.ParseAddr(r.RemoteAddr); err == nil {
		addr = a
	} else {
		return false
	}
	// IPv4 clients on a dual-stack listener arrive as ::ffff:a.b.c.d, which
	// an IPv4 prefix would not contain.
	addr = addr.Unmap()
	for _, prefix := range m {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}
