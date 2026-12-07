// Package localecookie is a cookie-based locale for Laravel for Go: a web middleware that
// resolves each request's locale (cookie, then fallback; only supported values) into the
// request context, a switch route that stores the visitor's choice and redirects back safely,
// and Locale / Short helpers.
//
// Laravel for Go has no translator, so the locale lives in the request context for your own
// views and formatting.
package localecookie

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Config holds the package settings.
type Config struct {
	Cookie    string        // cookie name, default "locale"
	Supported []string      // LOCALE_COOKIE_SUPPORTED (comma-separated), default ["en"]
	Fallback  string        // LOCALE_COOKIE_FALLBACK, default "en"
	Lifetime  time.Duration // cookie lifetime, default 365 days
	// SwitchPath is the switch route, default "locale/{locale}" (named "locale.switch");
	// "" = no route.
	SwitchPath string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{
		Cookie:     "locale",
		Supported:  []string{"en"},
		Fallback:   "en",
		Lifetime:   365 * 24 * time.Hour,
		SwitchPath: "locale/{locale}",
	}
}

// Resolve returns candidate when it is supported, else the fallback.
func (c Config) Resolve(candidate string) string {
	if slices.Contains(c.Supported, candidate) {
		return candidate
	}
	return c.Fallback
}

// Package is the registered locale cookie.
type Package struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Package {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Package{configure: configure, config: cfg}
}

// Config returns the resolved settings.
func (p *Package) Config() Config { return p.config }

// Register reads LOCALE_COOKIE_*, appends SetLocale to the web stack, excludes the cookie
// from EncryptCookies (so values set by JavaScript stay readable) and adds the switch route.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	if list := env.List("LOCALE_COOKIE_SUPPORTED"); len(list) > 0 {
		cfg.Supported = list
	}
	cfg.Fallback = env.String("LOCALE_COOKIE_FALLBACK", cfg.Fallback)
	for _, c := range p.configure {
		c(&cfg)
	}
	p.config = cfg
	app.Services(p)
	app.Middleware(func(m *laravel.Middleware) {
		for i, mw := range m.Web {
			switch e := mw.(type) {
			case middleware.EncryptCookies:
				if !slices.Contains(e.Except, cfg.Cookie) {
					e.Except = append(slices.Clip(e.Except), cfg.Cookie)
				}
				m.Web[i] = e
			case *middleware.EncryptCookies:
				if !slices.Contains(e.Except, cfg.Cookie) {
					e.Except = append(slices.Clip(e.Except), cfg.Cookie)
				}
			}
		}
		m.Web.Append(SetLocale{Package: p})
	})
	if cfg.SwitchPath != "" {
		app.Web(func(route *routing.Router, _ *config.Config) {
			route.Get("/"+strings.Trim(cfg.SwitchPath, "/"), p.Switch).Name("locale.switch")
		})
	}
	return nil
}

// From resolves the registered package.
func From(ctx context.Context) *Package { return laravel.ServicesOf[*Package](ctx) }

type localeKey struct{}

// SetLocale resolves the locale from the cookie and stores it in the request context.
type SetLocale struct{ Package *Package }

// Handle implements web.Middleware.
func (m SetLocale) Handle(r *web.Request, next web.Next) *web.Response {
	cfg := m.Package.config
	locale := cfg.Resolve(r.CookieValue(cfg.Cookie))
	return next(r.WithContext(WithLocale(r.Context(), locale)))
}

// WithLocale returns ctx carrying locale.
func WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeKey{}, locale)
}

// Locale returns the locale SetLocale resolved for this request, or "" when it didn't run.
func Locale(ctx context.Context) string {
	locale, _ := ctx.Value(localeKey{}).(string)
	return locale
}

// Short is the language part of a locale: pt_BR / pt-BR → pt; empty → en.
func Short(locale string) string {
	base, _, _ := strings.Cut(strings.ReplaceAll(locale, "_", "-"), "-")
	if base = strings.ToLower(base); base == "" {
		return "en"
	}
	return base
}

// Switch handles GET /locale/{locale}: stores the (supported or fallback) locale in the cookie
// and redirects to the same-host referer, else /.
func (p *Package) Switch(r *web.Request) *web.Response {
	cfg := p.config
	locale := cfg.Resolve(r.PathValue("locale"))
	return web.Redirect(SafeReferer(r.Header.Get("Referer"), r.Hostname())).WithCookie(&http.Cookie{
		Name:     cfg.Cookie,
		Value:    locale,
		MaxAge:   int(cfg.Lifetime / time.Second),
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
	})
}

// SafeReferer returns referer when it points at host, else "/" (no open redirect).
func SafeReferer(referer, host string) string {
	if referer == "" {
		return "/"
	}
	u, err := url.Parse(referer)
	if err != nil || u.Hostname() == "" {
		return "/"
	}
	if h, _, ok := strings.Cut(host, ":"); ok {
		host = h
	}
	if strings.EqualFold(u.Hostname(), host) {
		return referer
	}
	return "/"
}
