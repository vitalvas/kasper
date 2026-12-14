package openapi

import (
	"net/http"
	"slices"
	"strconv"
	"strings"

	"go.vitalvas.com/kasper/mux"
)

// operationMeta stores metadata collected via the fluent builder
// before the final spec is built. Fields correspond to the Operation Object.
//
// See: https://spec.openapis.org/oas/v3.1.0#operation-object
type operationMeta struct {
	operationID  string
	summary      string
	description  string
	tags         []string
	deprecated   bool
	parameters   []*Parameter
	security     []SecurityRequirement
	externalDocs *ExternalDocs
	callbacks    map[string]*Callback
	servers      []Server

	requestContents      map[string]any                // contentType -> body
	requestDescription   string                        // request body description
	requestRequired      *bool                         // nil = default (true), non-nil = explicit
	responseContents     map[string]map[string]any     // statusKey -> contentType -> body
	responseDescriptions map[string]string             // statusKey -> custom description
	responseHeaders      map[string]map[string]*Header // statusKey -> headerName -> header
	responseLinks        map[string]map[string]*Link   // statusKey -> linkName -> link
}

// OperationBuilder provides a fluent API for attaching OpenAPI metadata
// to a named route. It assembles an Operation Object.
//
// See: https://spec.openapis.org/oas/v3.1.0#operation-object
type OperationBuilder struct {
	meta *operationMeta
}

func newOperationBuilder() *OperationBuilder {
	return &OperationBuilder{
		meta: &operationMeta{
			requestContents:  make(map[string]any),
			responseContents: make(map[string]map[string]any),
		},
	}
}

// OperationID sets a custom operation ID, overriding the auto-detected route
// name. This is useful with Route() where the mux route may not have a name.
//
// See: https://spec.openapis.org/oas/v3.1.0#operation-object (operationId)
func (b *OperationBuilder) OperationID(id string) *OperationBuilder {
	b.meta.operationID = id
	return b
}

// Summary sets the operation summary.
//
// See: https://spec.openapis.org/oas/v3.1.0#operation-object (summary)
func (b *OperationBuilder) Summary(s string) *OperationBuilder {
	b.meta.summary = s
	return b
}

// Description sets the operation description.
//
// See: https://spec.openapis.org/oas/v3.1.0#operation-object (description)
func (b *OperationBuilder) Description(d string) *OperationBuilder {
	b.meta.description = d
	return b
}

// Tags adds one or more tags to the operation.
//
// See: https://spec.openapis.org/oas/v3.1.0#operation-object (tags)
func (b *OperationBuilder) Tags(tags ...string) *OperationBuilder {
	b.meta.tags = append(b.meta.tags, tags...)
	return b
}

// Deprecated marks the operation as deprecated.
//
// See: https://spec.openapis.org/oas/v3.1.0#operation-object (deprecated)
func (b *OperationBuilder) Deprecated() *OperationBuilder {
	b.meta.deprecated = true
	return b
}

// Request registers an application/json request body type for the operation.
// This is a shortcut for RequestContent("application/json", body).
//
// See: https://spec.openapis.org/oas/v3.1.0#request-body-object
func (b *OperationBuilder) Request(body any) *OperationBuilder {
	b.meta.requestContents[mux.ContentTypeApplicationJSON] = body
	return b
}

// RequestContent registers a request body with the given content type.
// The body can be a Go type (schema generated via reflection), a *Schema
// for explicit schema control, or nil for a content type with no schema.
//
// See: https://spec.openapis.org/oas/v3.1.0#request-body-object
func (b *OperationBuilder) RequestContent(contentType string, body any) *OperationBuilder {
	b.meta.requestContents[contentType] = body
	return b
}

// RequestDescription sets the description for the request body.
//
// See: https://spec.openapis.org/oas/v3.1.0#request-body-object (description)
func (b *OperationBuilder) RequestDescription(desc string) *OperationBuilder {
	b.meta.requestDescription = desc
	return b
}

// RequestRequired sets whether the request body is required.
// By default, request bodies are required (true).
//
// See: https://spec.openapis.org/oas/v3.1.0#request-body-object (required)
func (b *OperationBuilder) RequestRequired(required bool) *OperationBuilder {
	b.meta.requestRequired = &required
	return b
}

// Response registers an application/json response type for the given HTTP
// status code. Pass nil body for responses with no content (e.g., 204).
// This is a shortcut for ResponseContent(statusCode, "application/json", body)
// when body is non-nil.
//
// See: https://spec.openapis.org/oas/v3.1.0#responses-object
// See: https://spec.openapis.org/oas/v3.1.0#response-object
func (b *OperationBuilder) Response(statusCode int, body any) *OperationBuilder {
	key := strconv.Itoa(statusCode)
	if body != nil {
		if b.meta.responseContents[key] == nil {
			b.meta.responseContents[key] = make(map[string]any)
		}
		b.meta.responseContents[key][mux.ContentTypeApplicationJSON] = body
	} else {
		b.meta.responseContents[key] = nil
	}
	return b
}

// ResponseContent registers a response with the given status code and content
// type. The body can be a Go type (schema generated via reflection), a *Schema
// for explicit schema control, or nil for a content type with no schema.
//
// See: https://spec.openapis.org/oas/v3.1.0#response-object
func (b *OperationBuilder) ResponseContent(statusCode int, contentType string, body any) *OperationBuilder {
	key := strconv.Itoa(statusCode)
	if b.meta.responseContents[key] == nil {
		b.meta.responseContents[key] = make(map[string]any)
	}
	b.meta.responseContents[key][contentType] = body
	return b
}

// DefaultResponse registers an application/json response for the "default"
// status key. The default response catches any status code not covered by
// specific responses. Pass nil body for a default response with no content.
//
// See: https://spec.openapis.org/oas/v3.1.0#responses-object (default)
func (b *OperationBuilder) DefaultResponse(body any) *OperationBuilder {
	if body != nil {
		if b.meta.responseContents[ResponseDefault] == nil {
			b.meta.responseContents[ResponseDefault] = make(map[string]any)
		}
		b.meta.responseContents[ResponseDefault][mux.ContentTypeApplicationJSON] = body
	} else {
		b.meta.responseContents[ResponseDefault] = nil
	}
	return b
}

// DefaultResponseContent registers a response with the given content type
// for the "default" status key.
//
// See: https://spec.openapis.org/oas/v3.1.0#responses-object (default)
// See: https://spec.openapis.org/oas/v3.1.0#media-type-object
func (b *OperationBuilder) DefaultResponseContent(contentType string, body any) *OperationBuilder {
	if b.meta.responseContents[ResponseDefault] == nil {
		b.meta.responseContents[ResponseDefault] = make(map[string]any)
	}
	b.meta.responseContents[ResponseDefault][contentType] = body
	return b
}

// ResponseHeader adds a header to the response for the given HTTP status code.
//
// See: https://spec.openapis.org/oas/v3.1.0#response-object (headers)
func (b *OperationBuilder) ResponseHeader(statusCode int, name string, h *Header) *OperationBuilder {
	key := strconv.Itoa(statusCode)
	if b.meta.responseHeaders == nil {
		b.meta.responseHeaders = make(map[string]map[string]*Header)
	}
	if b.meta.responseHeaders[key] == nil {
		b.meta.responseHeaders[key] = make(map[string]*Header)
	}
	b.meta.responseHeaders[key][name] = h
	return b
}

// ResponseHeaderOnStatuses adds the same header to multiple declared
// response status codes. Use this for headers emitted by middleware on
// every response (e.g., RFC 9331 RateLimit, request-correlation IDs),
// which OpenAPI 3.1 cannot express as a single declaration.
//
// The header is only attached to responses the operation actually
// declares (via Response or ResponseContent); statuses not declared by
// the operation are silently ignored. This matches the per-status
// semantics of ResponseHeader.
//
// See: https://spec.openapis.org/oas/v3.1.0#response-object (headers)
func (b *OperationBuilder) ResponseHeaderOnStatuses(name string, h *Header, statuses ...int) *OperationBuilder {
	for _, status := range statuses {
		b = b.ResponseHeader(status, name, h)
	}
	return b
}

// ResponseLink adds a link to the response for the given HTTP status code.
//
// See: https://spec.openapis.org/oas/v3.1.0#response-object (links)
// See: https://spec.openapis.org/oas/v3.1.0#link-object
func (b *OperationBuilder) ResponseLink(statusCode int, name string, l *Link) *OperationBuilder {
	key := strconv.Itoa(statusCode)
	if b.meta.responseLinks == nil {
		b.meta.responseLinks = make(map[string]map[string]*Link)
	}
	if b.meta.responseLinks[key] == nil {
		b.meta.responseLinks[key] = make(map[string]*Link)
	}
	b.meta.responseLinks[key][name] = l
	return b
}

// DefaultResponseHeader adds a header to the default response.
//
// See: https://spec.openapis.org/oas/v3.1.0#response-object (headers)
// See: https://spec.openapis.org/oas/v3.1.0#header-object
func (b *OperationBuilder) DefaultResponseHeader(name string, h *Header) *OperationBuilder {
	if b.meta.responseHeaders == nil {
		b.meta.responseHeaders = make(map[string]map[string]*Header)
	}
	if b.meta.responseHeaders[ResponseDefault] == nil {
		b.meta.responseHeaders[ResponseDefault] = make(map[string]*Header)
	}
	b.meta.responseHeaders[ResponseDefault][name] = h
	return b
}

// DefaultResponseLink adds a link to the default response.
//
// See: https://spec.openapis.org/oas/v3.1.0#response-object (links)
// See: https://spec.openapis.org/oas/v3.1.0#link-object
func (b *OperationBuilder) DefaultResponseLink(name string, l *Link) *OperationBuilder {
	if b.meta.responseLinks == nil {
		b.meta.responseLinks = make(map[string]map[string]*Link)
	}
	if b.meta.responseLinks[ResponseDefault] == nil {
		b.meta.responseLinks[ResponseDefault] = make(map[string]*Link)
	}
	b.meta.responseLinks[ResponseDefault][name] = l
	return b
}

// ResponseDescription overrides the auto-generated description for a response.
// By default, descriptions are derived from HTTP status text (e.g., "OK", "Not Found").
//
// See: https://spec.openapis.org/oas/v3.1.0#response-object (description)
func (b *OperationBuilder) ResponseDescription(statusCode int, desc string) *OperationBuilder {
	key := strconv.Itoa(statusCode)
	if b.meta.responseDescriptions == nil {
		b.meta.responseDescriptions = make(map[string]string)
	}
	b.meta.responseDescriptions[key] = desc
	return b
}

// DefaultResponseDescription overrides the auto-generated description for the
// default response.
//
// See: https://spec.openapis.org/oas/v3.1.0#response-object (description)
func (b *OperationBuilder) DefaultResponseDescription(desc string) *OperationBuilder {
	if b.meta.responseDescriptions == nil {
		b.meta.responseDescriptions = make(map[string]string)
	}
	b.meta.responseDescriptions[ResponseDefault] = desc
	return b
}

// Parameter adds a custom parameter to the operation.
//
// See: https://spec.openapis.org/oas/v3.1.0#parameter-object
func (b *OperationBuilder) Parameter(param *Parameter) *OperationBuilder {
	b.meta.parameters = append(b.meta.parameters, param)
	return b
}

// Parameters adds multiple custom parameters to the operation in one call.
// It pairs naturally with QueryParamsFromStruct to register every field of
// a query struct at once.
//
// See: https://spec.openapis.org/oas/v3.1.0#parameter-object
func (b *OperationBuilder) Parameters(params ...*Parameter) *OperationBuilder {
	b.meta.parameters = append(b.meta.parameters, params...)
	return b
}

// Query adds one query parameter per field of v, the same struct passed to
// mux.BindQuery, so the documented parameters stay in sync with what the
// binder accepts. It is a shortcut for
// Parameters(QueryParamsFromStruct(v)...).
//
// See: https://spec.openapis.org/oas/v3.1.0#parameter-object
func (b *OperationBuilder) Query(v any) *OperationBuilder {
	return b.Parameters(QueryParamsFromStruct(v)...)
}

// Security sets operation-level security requirements.
// Call with no arguments to explicitly mark the operation as unauthenticated
// (overrides document-level security).
//
// See: https://spec.openapis.org/oas/v3.1.0#operation-object (security)
// See: https://spec.openapis.org/oas/v3.1.0#security-requirement-object
func (b *OperationBuilder) Security(reqs ...SecurityRequirement) *OperationBuilder {
	if reqs == nil {
		reqs = []SecurityRequirement{}
	}
	b.meta.security = reqs
	return b
}

// ExternalDocs sets external documentation for the operation.
//
// See: https://spec.openapis.org/oas/v3.1.0#external-documentation-object
func (b *OperationBuilder) ExternalDocs(url, description string) *OperationBuilder {
	b.meta.externalDocs = &ExternalDocs{
		URL:         url,
		Description: description,
	}
	return b
}

// Callback adds a callback to the operation.
//
// See: https://spec.openapis.org/oas/v3.1.0#callback-object
func (b *OperationBuilder) Callback(name string, cb *Callback) *OperationBuilder {
	if b.meta.callbacks == nil {
		b.meta.callbacks = make(map[string]*Callback)
	}
	b.meta.callbacks[name] = cb
	return b
}

// Server adds a server override for the operation.
//
// See: https://spec.openapis.org/oas/v3.1.0#operation-object (servers)
func (b *OperationBuilder) Server(server Server) *OperationBuilder {
	b.meta.servers = append(b.meta.servers, server)
	return b
}

// paramKey returns a normalized key for parameter deduplication.
// Header names are case-insensitive per RFC 7230 Section 3.2, so they
// are canonicalized before comparison. Other parameter locations use
// the name as-is.
//
// See: https://spec.openapis.org/oas/v3.1.0#operation-object (parameters)
func paramKey(p *Parameter) [2]string {
	name := p.Name
	if p.In == ParameterInHeader {
		name = http.CanonicalHeaderKey(name)
	}
	return [2]string{name, p.In}
}

// forPathVariant selects custom parameters before merging them with the
// concrete path. The same builder is reused for every variant and Build call.
func (b *OperationBuilder) forPathVariant(pathParams []*Parameter) *OperationBuilder {
	if len(b.meta.parameters) == 0 {
		return b
	}

	schemas := make(map[string]*Schema, len(pathParams))
	for _, param := range pathParams {
		schemas[param.Name] = param.Schema
	}

	// Group defaults precede operation overrides, so the last definition wins.
	meta := *b.meta
	meta.parameters = make([]*Parameter, 0, len(b.meta.parameters))
	for _, param := range slices.Backward(b.meta.parameters) {
		if param.In == ParameterInPath {
			schema, present := schemas[param.Name]
			if !present {
				continue
			}
			delete(schemas, param.Name)
			clone := *param
			clone.Required = true
			if clone.Schema == nil && len(clone.Content) == 0 {
				clone.Schema = schema
			}
			param = &clone
		}
		meta.parameters = append(meta.parameters, param)
	}
	slices.Reverse(meta.parameters)
	return &OperationBuilder{meta: &meta}
}

// mergeParameters combines auto-generated path parameters with custom
// parameters. Custom parameters with the same name+in override the
// auto-generated ones. Parameters not present in custom are kept from auto.
// Per the spec, parameter uniqueness is determined by name and location (in).
// Header names are compared case-insensitively per RFC 7230 Section 3.2.
//
// See: https://spec.openapis.org/oas/v3.1.0#operation-object (parameters)
func mergeParameters(auto, custom []*Parameter) []*Parameter {
	if len(auto) == 0 && len(custom) == 0 {
		return nil
	}

	// Index custom parameters by normalized name+in for O(1) lookup.
	overrides := make(map[[2]string]struct{}, len(custom))
	for _, p := range custom {
		overrides[paramKey(p)] = struct{}{}
	}

	// Keep auto parameters that are not overridden by custom.
	var merged []*Parameter
	for _, p := range auto {
		if _, ok := overrides[paramKey(p)]; !ok {
			merged = append(merged, p)
		}
	}

	merged = append(merged, custom...)
	return merged
}

// isFormContentType reports whether the content type is a form encoding
// that uses "form" struct tags for field names.
func isFormContentType(ct string) bool {
	return strings.HasPrefix(ct, mux.ContentTypeMultipartFormData) ||
		strings.HasPrefix(ct, mux.ContentTypeApplicationFormURLEncoded)
}

// isXMLContentType reports whether the content type is an XML encoding that
// uses "xml" struct tags for element names. It matches both the canonical
// XML media types and the "+xml" structured-syntax suffix.
func isXMLContentType(ct string) bool {
	return strings.HasPrefix(ct, mux.ContentTypeApplicationXML) ||
		strings.HasPrefix(ct, mux.ContentTypeTextXML) ||
		strings.Contains(ct, "+xml")
}

// fieldTagForContentType returns the struct tag the schema generator should
// read property names from for the given content type. Form and XML payloads
// use their own tags so the documented schema matches what mux.BindForm and
// mux.BindXML accept; everything else defaults to the "json" tag.
func fieldTagForContentType(ct string) string {
	switch {
	case isFormContentType(ct):
		return "form"
	case isXMLContentType(ct):
		return "xml"
	default:
		return ""
	}
}

// schemaForContent resolves a schema for a body under the given content type,
// applying the content-type-specific field tag for the duration of the call.
func schemaForContent(gen *SchemaGenerator, ct string, body any) *Schema {
	gen.fieldTag = fieldTagForContentType(ct)
	defer func() { gen.fieldTag = "" }()
	return resolveSchema(gen, body)
}

// resolveSchema returns a Schema for the given body value. If body is a
// *Schema it is used directly; otherwise the schema generator produces one
// via reflection.
//
// See: https://spec.openapis.org/oas/v3.1.0#schema-object
func resolveSchema(gen *SchemaGenerator, body any) *Schema {
	if body == nil {
		return nil
	}
	if s, ok := body.(*Schema); ok {
		return s
	}
	return gen.Generate(body)
}

// responseDescription returns a human-readable description for a response key.
//
// See: https://spec.openapis.org/oas/v3.1.0#response-object (description)
func responseDescription(key string) string {
	if key == ResponseDefault {
		return "Default response"
	}
	code, err := strconv.Atoi(key)
	if err == nil {
		if text := http.StatusText(code); text != "" {
			return text
		}
	}
	return key
}

// buildOperation converts the collected metadata into an Operation Object
// using the given schema generator.
//
// See: https://spec.openapis.org/oas/v3.1.0#operation-object
func (b *OperationBuilder) buildOperation(gen *SchemaGenerator, operationID string, pathParams []*Parameter) *Operation {
	if b.meta.operationID != "" {
		operationID = b.meta.operationID
	}
	op := &Operation{
		OperationID:  operationID,
		Summary:      b.meta.summary,
		Description:  b.meta.description,
		Tags:         b.meta.tags,
		Deprecated:   b.meta.deprecated,
		Security:     b.meta.security,
		ExternalDocs: b.meta.externalDocs,
		Callbacks:    b.meta.callbacks,
		Servers:      b.meta.servers,
	}

	// Merge path parameters with custom parameters. Custom parameters
	// with the same name+in override auto-generated path parameters
	// to avoid duplicates (OpenAPI requires unique name+in).
	op.Parameters = mergeParameters(pathParams, b.meta.parameters)

	// Build request body.
	if len(b.meta.requestContents) > 0 {
		required := true
		if b.meta.requestRequired != nil {
			required = *b.meta.requestRequired
		}
		op.RequestBody = &RequestBody{
			Description: b.meta.requestDescription,
			Required:    required,
			Content:     make(map[string]*MediaType, len(b.meta.requestContents)),
		}
		for ct, body := range b.meta.requestContents {
			mt := &MediaType{}
			if schema := schemaForContent(gen, ct, body); schema != nil {
				mt.Schema = schema
			}
			op.RequestBody.Content[ct] = mt
		}
	}

	// Build responses.
	if len(b.meta.responseContents) > 0 {
		op.Responses = make(map[string]*Response, len(b.meta.responseContents))
		for key, contents := range b.meta.responseContents {
			desc := responseDescription(key)
			if custom, ok := b.meta.responseDescriptions[key]; ok {
				desc = custom
			}
			resp := &Response{
				Description: desc,
			}
			if len(contents) > 0 {
				resp.Content = make(map[string]*MediaType, len(contents))
				for ct, body := range contents {
					mt := &MediaType{}
					if schema := schemaForContent(gen, ct, body); schema != nil {
						mt.Schema = schema
					}
					resp.Content[ct] = mt
				}
			}
			if headers, ok := b.meta.responseHeaders[key]; ok && len(headers) > 0 {
				resp.Headers = headers
			}
			if links, ok := b.meta.responseLinks[key]; ok && len(links) > 0 {
				resp.Links = links
			}
			op.Responses[key] = resp
		}
	}

	return op
}
