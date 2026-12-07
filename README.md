![Laravel Go Locale Cookie](banners/laravel-go-locale-cookie.png)

# Laravel Go Locale Cookie

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-locale-cookie?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-locale-cookie/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-locale-cookie/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-locale-cookie/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-locale-cookie?style=flat-square)](LICENSE.md)

Cookie-based locale for [Laravel for Go](https://go.laravel.com):

- a web middleware that resolves each request's locale (cookie, then fallback; only supported values) into the request context;
- a switch route that stores the visitor's choice and redirects back safely;
- `Locale` and `Short` helpers.

Go port of [jeffersongoncalves/laravel-locale-cookie](https://github.com/jeffersongoncalves/laravel-locale-cookie). Laravel for Go has no translator, so the locale is kept in the request context for your views and formatting. The PHP package's URL-prefix mode isn't ported.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-locale-cookie
```

```go
import localecookie "github.com/jeffersongoncalves/laravel-go-locale-cookie"

laravel.Options{
	Packages: []laravel.Package{localecookie.New()},
}
```

Registering appends `SetLocale` to the web stack, adds the cookie to `EncryptCookies.Except` (so a value set by JavaScript stays readable) and adds `GET /locale/{locale}` (named `locale.switch`).

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `LOCALE_COOKIE_SUPPORTED` | `en` | Comma-separated allowed locales |
| `LOCALE_COOKIE_FALLBACK` | `en` | Used when the cookie is missing or unsupported |

In code: `Cookie` (default `locale`), `Lifetime` (365 days), `SwitchPath` (`locale/{locale}`, `""` = no route).

```go
localecookie.New(func(cfg *localecookie.Config) { cfg.Cookie = "lang" })
```

## Usage

```go
func home(r *web.Request) *web.Response {
	locale := localecookie.Locale(r)              // "pt_BR"
	return web.Text("lang=" + localecookie.Short(locale)) // "pt"
}
```

```html
<a href="/locale/pt_BR">Português</a> · <a href="/locale/en">English</a>
```

The switch route sets the cookie to the requested locale, or the fallback when it isn't supported. It then redirects to the `Referer` only when that points at the same host, else to `/`, so it can't be used as an open redirect.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
