// Package wordpress is a WordPress REST API v2 client for Laravel for Go: posts, pages, media
// uploads, categories, tags, comments and users, authenticated with an application password.
package wordpress

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from WORDPRESS_* env vars.
type Config struct {
	// BaseURL (WORDPRESS_BASE_URL) is the site URL: https://blog.example.com.
	BaseURL string
	// Username (WORDPRESS_USERNAME).
	Username string
	// ApplicationPassword (WORDPRESS_APPLICATION_PASSWORD): Users > Profile > Application Passwords.
	ApplicationPassword string
	// Namespace (WORDPRESS_NAMESPACE), default wp-json/wp/v2.
	Namespace string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{Namespace: "wp-json/wp/v2"} }

// APIError is a call WordPress refused: its message and code (like rest_post_invalid_id), the
// HTTP status and the whole body.
type APIError struct {
	Status  int
	Code    string
	Message string
	Body    any
}

func (e *APIError) Error() string { return e.Message }

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads WORDPRESS_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.BaseURL = env.String("WORDPRESS_BASE_URL", "")
	cfg.Username = env.String("WORDPRESS_USERNAME", "")
	cfg.ApplicationPassword = env.String("WORDPRESS_APPLICATION_PASSWORD", "")
	if ns := env.String("WORDPRESS_NAMESPACE", ""); ns != "" {
		cfg.Namespace = ns
	}
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

func (c *Client) request(query url.Values) *httpclient.Client {
	base := strings.TrimRight(c.config.BaseURL, "/") + "/" + strings.Trim(c.config.Namespace, "/")
	req := httpclient.BaseURL(base).BasicAuth(c.config.Username, c.config.ApplicationPassword).AcceptJSON()
	if len(query) > 0 {
		req = req.Query(query)
	}
	return req
}

func send(ctx context.Context, req *httpclient.Client, method, path string) (any, error) {
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[any]()
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("WordPress API error (HTTP %d).", res.Status), Body: data}
		if m, ok := data.(map[string]any); ok {
			e.Code, _ = m["code"].(string)
			if msg, ok := m["message"].(string); ok {
				e.Message = msg
			}
		}
		return nil, e
	}
	return data, nil
}

// Get sends GET path (relative to the namespace) with query filters (per_page, page, search,
// status, context, _embed, ...).
func (c *Client) Get(ctx context.Context, path string, filters url.Values) (any, error) {
	return send(ctx, c.request(filters), http.MethodGet, path)
}

func (c *Client) Post(ctx context.Context, path string, body any) (any, error) {
	return send(ctx, c.request(nil).JSON(body), http.MethodPost, path)
}

func (c *Client) Put(ctx context.Context, path string, body any) (any, error) {
	return send(ctx, c.request(nil).JSON(body), http.MethodPut, path)
}

func (c *Client) Delete(ctx context.Context, path string, params url.Values) (any, error) {
	return send(ctx, c.request(params), http.MethodDelete, path)
}

func object(data any, err error) (map[string]any, error) {
	m, _ := data.(map[string]any)
	return m, err
}

func list(data any, err error) ([]map[string]any, error) {
	if err != nil {
		return nil, err
	}
	items, _ := data.([]any)
	rows := []map[string]any{}
	for _, item := range items {
		if row, ok := item.(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

// Resource is one collection (/posts, /media, ...).
type Resource struct {
	client *Client
	path   string
}

func (c *Client) Posts() Resource      { return Resource{c, "/posts"} }
func (c *Client) Pages() Resource      { return Resource{c, "/pages"} }
func (c *Client) Media() Resource      { return Resource{c, "/media"} }
func (c *Client) Categories() Resource { return Resource{c, "/categories"} }
func (c *Client) Tags() Resource       { return Resource{c, "/tags"} }
func (c *Client) Comments() Resource   { return Resource{c, "/comments"} }
func (c *Client) Users() Resource      { return Resource{c, "/users"} }

func (r Resource) List(ctx context.Context, filters url.Values) ([]map[string]any, error) {
	return list(r.client.Get(ctx, r.path, filters))
}

func (r Resource) Get(ctx context.Context, id int, filters url.Values) (map[string]any, error) {
	return object(r.client.Get(ctx, fmt.Sprintf("%s/%d", r.path, id), filters))
}

func (r Resource) Create(ctx context.Context, attributes map[string]any) (map[string]any, error) {
	return object(r.client.Post(ctx, r.path, attributes))
}

func (r Resource) Update(ctx context.Context, id int, attributes map[string]any) (map[string]any, error) {
	return object(r.client.Put(ctx, fmt.Sprintf("%s/%d", r.path, id), attributes))
}

// Delete removes an item; force deletes it for good instead of trashing it (required by media,
// categories, tags).
func (r Resource) Delete(ctx context.Context, id int, force bool) (map[string]any, error) {
	return object(r.client.Delete(ctx, fmt.Sprintf("%s/%d", r.path, id), url.Values{"force": {strconv.FormatBool(force)}}))
}

// CurrentUser returns the authenticated user.
func (c *Client) CurrentUser(ctx context.Context, filters url.Values) (map[string]any, error) {
	return object(c.Get(ctx, "/users/me", filters))
}

// UploadMedia uploads contents as the raw body; attributes (title, alt_text, caption, post) go
// in the query string.
func (c *Client) UploadMedia(ctx context.Context, filename string, contents []byte, mimeType string, attributes url.Values) (map[string]any, error) {
	req := c.request(attributes).
		Header("Content-Disposition", `attachment; filename="`+strings.ReplaceAll(filename, `"`, "")+`"`).
		Body(contents, mimeType)
	return object(send(ctx, req, http.MethodPost, "/media"))
}

// CreateCategory creates a category; slug may be empty, attributes may hold parent, description.
func (c *Client) CreateCategory(ctx context.Context, name, slug string, attributes map[string]any) (map[string]any, error) {
	return c.Categories().Create(ctx, term(name, slug, attributes))
}

// CreateTag creates a tag; slug may be empty.
func (c *Client) CreateTag(ctx context.Context, name, slug string, attributes map[string]any) (map[string]any, error) {
	return c.Tags().Create(ctx, term(name, slug, attributes))
}

func term(name, slug string, attributes map[string]any) map[string]any {
	body := map[string]any{"name": name}
	if slug != "" {
		body["slug"] = slug
	}
	for k, v := range attributes {
		body[k] = v
	}
	return body
}
