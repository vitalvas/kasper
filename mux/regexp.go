package mux

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// regexpType represents the type of template being compiled.
type regexpType int

const (
	regexpTypePath   regexpType = 0
	regexpTypeHost   regexpType = 1
	regexpTypePrefix regexpType = 2
	regexpTypeQuery  regexpType = 3
)

// routeRegexp stores a compiled regexp and metadata about the template.
type routeRegexp struct {
	// template is the original template string.
	template string
	// matchHost indicates matching against the host.
	matchHost bool
	// matchQuery indicates matching against query strings.
	matchQuery bool
	// strictSlash indicates optional trailing slash matching.
	strictSlash bool
	// useEncodedPath indicates using encoded path for matching.
	useEncodedPath bool
	// regexp is the compiled regular expression.
	regexp *regexp.Regexp
	// reverse is the template with %s placeholders for Sprintf.
	reverse string
	// varsN are the variable names in order.
	varsN []string
	// varsR are the compiled matchers for validating each variable value.
	varsR []varMatcher
	// needsVarValidation is true when any varsR entry enforces constraints
	// beyond regex (e.g. length limits), requiring per-variable validation
	// during route matching.
	needsVarValidation bool
	// wildcardHostPort indicates that the host template has no port
	// pattern, so the port should be stripped before matching.
	wildcardHostPort bool
	// wildcard indicates a prefix match (no $ anchor).
	wildcard bool
	// optionals is the number of trailing optional variables in varsN.
	optionals int
	// queryKey is the query parameter key (only for query type).
	queryKey string
}

// routeRegexpOptions holds options for regexp compilation.
type routeRegexpOptions struct {
	strictSlash    bool
	useEncodedPath bool
}

// newRouteRegexp parses a route template and returns a compiled routeRegexp.
func newRouteRegexp(tpl string, typ regexpType, options routeRegexpOptions) (*routeRegexp, error) {
	var queryKey string

	// For query templates, extract the key (before =) and use the value as template.
	if typ == regexpTypeQuery {
		parts := strings.SplitN(tpl, "=", 2)
		queryKey = parts[0]
		if len(parts) == 2 {
			tpl = parts[1]
		} else {
			tpl = ""
		}
	}

	idxs, err := braceIndices(tpl)
	if err != nil {
		return nil, err
	}

	defaultPattern := "[^/]+"
	if typ == regexpTypeHost {
		defaultPattern = "[^.]+"
	}
	if typ == regexpTypeQuery {
		defaultPattern = ".*"
	}

	template := tpl
	if typ == regexpTypeHost {
		template = strings.ToLower(tpl)
	}

	var (
		pattern   strings.Builder
		reverse   strings.Builder
		varsN     []string
		varsR     []varMatcher
		end       int
		wildcard  bool
		optionals int
	)

	pattern.WriteByte('^')

	for i := 0; i < len(idxs); i += 2 {
		// Write the raw text between variables.
		raw := tpl[end:idxs[i]]
		end = idxs[i+1]

		// Extract variable name and optional pattern.
		parts := strings.SplitN(tpl[idxs[i]+1:end-1], ":", 2)
		name, optional := strings.CutSuffix(parts[0], "?")
		patt := defaultPattern
		var compiledVarR varMatcher
		if len(parts) == 2 {
			patt, compiledVarR = expandMacro(parts[1])
		}

		if name == "" {
			return nil, fmt.Errorf("mux: missing name in %q from %q", tpl[idxs[i]:end], tpl)
		}

		if optional && typ != regexpTypePath {
			return nil, fmt.Errorf("mux: optional variable %q is only allowed in Path templates, got %q", name, tpl)
		}

		if optionals > 0 && (!optional || raw != "/") {
			return nil, fmt.Errorf("mux: optional variables must be trailing in %q", tpl)
		}

		// Build pattern and reverse template. An optional variable owns the
		// slash before it, so "/archive/{year?}" also matches "/archive".
		// At the template root the slash stays required, so "/{page?}"
		// matches "/" rather than the empty path.
		if optional {
			prefix, ok := strings.CutSuffix(raw, "/")
			if !ok {
				return nil, fmt.Errorf("mux: optional variable %q must be a whole path segment in %q", name, tpl)
			}
			if i == 0 && prefix == "" {
				fmt.Fprintf(&pattern, "/(?:(%s)", patt)
			} else {
				fmt.Fprintf(&pattern, "%s(?:/(%s)", regexp.QuoteMeta(prefix), patt)
			}
			// The reverse template covers only the required part; url()
			// appends present optional segments itself.
			reverse.WriteString(strings.ReplaceAll(prefix, "%", "%%"))
			optionals++
		} else {
			fmt.Fprintf(&pattern, "%s(%s)", regexp.QuoteMeta(raw), patt)
			reverse.WriteString(strings.ReplaceAll(raw, "%", "%%"))
			reverse.WriteString("%s")
		}

		varsN = append(varsN, name)
		if compiledVarR == nil {
			var err error
			compiledVarR, err = compileRegexp(fmt.Sprintf("^%s$", patt))
			if err != nil {
				return nil, fmt.Errorf("mux: invalid pattern %q in variable %q: %w", patt, name, err)
			}
		}
		varsR = append(varsR, compiledVarR)
	}

	// Write the remaining literal text after the last variable.
	raw := tpl[end:]
	if optionals > 0 && raw != "" {
		return nil, fmt.Errorf("mux: optional variables must be trailing in %q", tpl)
	}

	// For strictSlash, strip the trailing slash from the pattern so it can
	// be replaced with an optional [/]? group. The reverse template keeps
	// the original template for URL building.
	rawForPattern := raw
	if options.strictSlash && typ == regexpTypePath && strings.HasSuffix(rawForPattern, "/") {
		rawForPattern = strings.TrimSuffix(rawForPattern, "/")
	}

	pattern.WriteString(regexp.QuoteMeta(rawForPattern))
	pattern.WriteString(strings.Repeat(")?", optionals))
	reverse.WriteString(strings.ReplaceAll(raw, "%", "%%"))

	if typ == regexpTypePrefix {
		wildcard = true
	} else if options.strictSlash && typ == regexpTypePath {
		pattern.WriteString("[/]?")
	}

	if !wildcard {
		pattern.WriteByte('$')
	}

	reg, err := compileRegexp(pattern.String())
	if err != nil {
		return nil, err
	}

	if err := checkDuplicateVars(varsN); err != nil {
		return nil, err
	}

	// Reject capturing groups in variable patterns. They misalign
	// submatch indices with variable names. Non-capturing groups
	// (?:...) are fine.
	if reg.NumSubexp() != len(varsN) {
		return nil, fmt.Errorf(
			"mux: route %q contains capture groups in its regexp; use non-capturing groups instead: e.g. (?:pattern) instead of (pattern)",
			tpl,
		)
	}

	// Check if any variable matcher requires validation beyond regex
	// (e.g. length constraints).
	needsValidation := false
	for _, v := range varsR {
		if _, isRegexp := v.(*regexp.Regexp); !isRegexp {
			needsValidation = true
			break
		}
	}

	// Host templates without a colon literal have no port pattern,
	// so the port must be stripped from the request host before matching.
	isWildcardHostPort := typ == regexpTypeHost && !strings.Contains(pattern.String(), ":")

	return &routeRegexp{
		template:           template,
		matchHost:          typ == regexpTypeHost,
		matchQuery:         typ == regexpTypeQuery,
		strictSlash:        options.strictSlash,
		useEncodedPath:     options.useEncodedPath,
		regexp:             reg,
		reverse:            reverse.String(),
		varsN:              varsN,
		varsR:              varsR,
		needsVarValidation: needsValidation,
		wildcardHostPort:   isWildcardHostPort,
		wildcard:           wildcard,
		optionals:          optionals,
		queryKey:           queryKey,
	}, nil
}

// Match checks whether the compiled regexp matches the request.
// Matches against the query (RFC 3986 Section 3.4), host
// (RFC 9110 Section 7.2), or path (RFC 3986 Section 3.3) component
// depending on the regexp type.
func (r *routeRegexp) Match(req *http.Request, m *RouteMatch) bool {
	if r.matchQuery {
		return r.matchQueryString(m.getQuery(req))
	}
	if r.matchHost {
		host := getHost(req)
		if r.wildcardHostPort {
			host = stripPort(host)
		}
		return r.matchAndValidate(host)
	}

	p := req.URL.Path
	// Use percent-encoded path per RFC 3986 Section 2.1 when configured.
	if r.useEncodedPath {
		p = requestURIPath(req.URL)
	}
	return r.matchAndValidate(p)
}

// matchAndValidate checks the full regexp and then validates each
// captured variable against its varMatcher (which may enforce
// constraints beyond regex, such as maximum length).
func (r *routeRegexp) matchAndValidate(input string) bool {
	if !r.needsVarValidation {
		return r.regexp.MatchString(input)
	}

	indices := r.regexp.FindStringSubmatchIndex(input)
	if indices == nil {
		return false
	}

	for i := range r.varsN {
		start, end := indices[(i+1)*2], indices[(i+1)*2+1]
		if start >= 0 && !r.varsR[i].MatchString(input[start:end]) {
			return false
		}
	}

	return true
}

// url builds a URL part from the template and the given variable values.
// For query-type regexps, variable values are percent-encoded per
// RFC 3986 Section 3.4.
func (r *routeRegexp) url(values map[string]string) (string, error) {
	required := len(r.varsN) - r.optionals
	urlValues := make([]any, required)
	var (
		optionalPart strings.Builder
		missing      string
	)
	for i, name := range r.varsN {
		v, ok := values[name]
		if !ok {
			if i < required {
				return "", fmt.Errorf("mux: missing route variable %q", name)
			}
			if missing == "" {
				missing = name
			}
			continue
		}
		if missing != "" {
			return "", fmt.Errorf("mux: route variable %q requires %q", name, missing)
		}
		if !r.varsR[i].MatchString(v) {
			return "", fmt.Errorf("mux: variable %q doesn't match, expected %q", name, r.varsR[i].String())
		}
		if r.matchQuery {
			v = url.QueryEscape(v)
		}
		if i < required {
			urlValues[i] = v
		} else {
			optionalPart.WriteByte('/')
			optionalPart.WriteString(v)
		}
	}
	if r.optionals == 0 {
		return fmt.Sprintf(r.reverse, urlValues...), nil
	}
	result := fmt.Sprintf("%s%s", fmt.Sprintf(r.reverse, urlValues...), optionalPart.String())
	// Only "/{page?}" has an empty required part.
	if result == "" {
		return "/", nil
	}
	return result, nil
}

// getURLVars extracts route variables from the given input string.
func (r *routeRegexp) getURLVars(input string) map[string]string {
	indices := r.regexp.FindStringSubmatchIndex(input)
	if indices == nil {
		return nil
	}
	vars := make(map[string]string, len(r.varsN))
	for i, name := range r.varsN {
		start, end := indices[(i+1)*2], indices[(i+1)*2+1]
		if start >= 0 {
			vars[name] = input[start:end]
		}
	}
	return vars
}

// matchQueryString matches the route against query parameter values
// per RFC 3986 Section 3.4.
func (r *routeRegexp) matchQueryString(values url.Values) bool {
	vals, ok := values[r.queryKey]
	if !ok || len(vals) == 0 {
		// If the template has no variables and no required value, it's a
		// presence check.
		if len(r.varsN) == 0 && r.template == "" {
			return ok
		}
		return false
	}
	for _, v := range vals {
		if r.regexp.MatchString(v) {
			return true
		}
	}
	return false
}

// braceIndices returns the start and end+1 indices of each top-level
// {...} pair in s. Returns an error if braces are unbalanced.
func braceIndices(s string) ([]int, error) {
	var (
		idxs  []int
		level int
	)
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '{':
			if level++; level == 1 {
				idxs = append(idxs, i)
			}
		case '}':
			if level--; level == 0 {
				idxs = append(idxs, i+1)
			} else if level < 0 {
				return nil, fmt.Errorf("mux: unbalanced braces in %q", s)
			}
		}
	}
	if level != 0 {
		return nil, fmt.Errorf("mux: unbalanced braces in %q", s)
	}
	return idxs, nil
}

// checkDuplicateVars returns an error if any variable name is repeated.
func checkDuplicateVars(vars []string) error {
	seen := make(map[string]bool, len(vars))
	for _, v := range vars {
		if seen[v] {
			return fmt.Errorf("mux: duplicated route variable %q", v)
		}
		seen[v] = true
	}
	return nil
}

// getHost returns the lowercased host (including port if present) per
// RFC 9110 Section 7.2 (Host header field, host:port format).
// For absolute-form requests (RFC 9112 Section 3.2.2), the host
// is read from the request URL instead of the Host header.
func getHost(r *http.Request) string {
	host := r.Host
	if r.URL.IsAbs() {
		host = r.URL.Host
	}
	return strings.ToLower(host)
}

// stripPort removes the port portion from a host:port string.
func stripPort(host string) string {
	if i := strings.Index(host, ":"); i != -1 {
		return host[:i]
	}
	return host
}

// routeRegexpGroup groups host, path, and query regexps for a route.
type routeRegexpGroup struct {
	host    *routeRegexp
	path    *routeRegexp
	queries []*routeRegexp
}

// varCount returns the total number of named variables across all regexps.
func (v *routeRegexpGroup) varCount() int {
	n := 0
	if v.host != nil {
		n += len(v.host.varsN)
	}
	if v.path != nil {
		n += len(v.path.varsN)
	}
	for _, q := range v.queries {
		n += len(q.varsN)
	}
	return n
}

// setMatch extracts variables from the request and stores them in the match.
func (v *routeRegexpGroup) setMatch(req *http.Request, m *RouteMatch, _ *Route) {
	if vc := v.varCount(); m.Vars == nil && vc > 0 {
		m.Vars = make(map[string]string, vc)
	}

	if v.host != nil && len(v.host.varsN) > 0 {
		host := getHost(req)
		if v.host.wildcardHostPort {
			host = stripPort(host)
		}
		v.host.setVars(host, m.Vars)
	}

	if v.path != nil && len(v.path.varsN) > 0 {
		p := req.URL.Path
		if v.path.useEncodedPath {
			p = requestURIPath(req.URL)
		}
		v.path.setVars(p, m.Vars)
		if v.path.useEncodedPath {
			for _, name := range v.path.varsN {
				if val, ok := m.Vars[name]; ok {
					if unescaped, err := url.PathUnescape(val); err == nil {
						m.Vars[name] = unescaped
					}
				}
			}
		}
	}

	if len(v.queries) > 0 {
		values := m.getQuery(req)
		for _, q := range v.queries {
			if len(q.varsN) == 0 {
				continue
			}
			if vals, ok := values[q.queryKey]; ok {
				for _, val := range vals {
					if q.setVars(val, m.Vars) {
						break
					}
				}
			}
		}
	}
}

// setVars extracts variables from input and writes them directly into dst.
// Returns true if the input matched the regexp.
func (r *routeRegexp) setVars(input string, dst map[string]string) bool {
	indices := r.regexp.FindStringSubmatchIndex(input)
	if indices == nil {
		return false
	}
	for i, name := range r.varsN {
		start, end := indices[(i+1)*2], indices[(i+1)*2+1]
		if start >= 0 {
			dst[name] = input[start:end]
		}
	}
	return true
}
