![Laravel Go WordPress](banners/laravel-go-wordpress.png)

# Laravel Go WordPress

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-wordpress?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-wordpress/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-wordpress/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-wordpress/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-wordpress?style=flat-square)](LICENSE.md)

[WordPress REST API v2](https://developer.wordpress.org/rest-api/) client for [Laravel for Go](https://go.laravel.com): posts, pages, media uploads, categories, tags, comments and users, authenticated with an application password.

Go port of [jeffersongoncalves/laravel-wordpress](https://github.com/jeffersongoncalves/laravel-wordpress).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-wordpress
```

```go
import wordpress "github.com/jeffersongoncalves/laravel-go-wordpress"

laravel.Options{
	Packages: []laravel.Package{wordpress.New()},
}
```

| Env | Default | |
|---|---|---|
| `WORDPRESS_BASE_URL` | | Site URL: `https://blog.example.com` |
| `WORDPRESS_USERNAME` | | WordPress user |
| `WORDPRESS_APPLICATION_PASSWORD` | | Users > Profile > Application Passwords |
| `WORDPRESS_NAMESPACE` | `wp-json/wp/v2` | REST namespace |

## Usage

```go
wp := wordpress.From(ctx)

posts, err := wp.Posts().List(ctx, url.Values{"status": {"draft"}, "per_page": {"5"}})
wp.Posts().Get(ctx, 5, url.Values{"_embed": {"1"}})
wp.Posts().Create(ctx, map[string]any{"title": "Hello", "status": "publish"})
wp.Pages().Update(ctx, 7, map[string]any{"title": "About"})
wp.Media().Delete(ctx, 9, true) // true: for good; false: to the trash

// Categories, Tags, Comments and Users are resources too.

wp.CurrentUser(ctx, nil)
wp.UploadMedia(ctx, "cat.png", png, "image/png", url.Values{"alt_text": {"A cat"}})
wp.CreateCategory(ctx, "News", "news", map[string]any{"parent": 2})
wp.CreateTag(ctx, "Go", "", nil)

wp.Get(ctx, "/settings", nil) // any other endpoint: Get, Post, Put, Delete
```

Errors come back as `error`: `*APIError` with WordPress's message, code (`rest_post_invalid_id`), status and body, or the HTTP error. `wordpress.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
