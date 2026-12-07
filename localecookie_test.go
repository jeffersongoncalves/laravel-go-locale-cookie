package localecookie_test

import (
	"net/http/httptest"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	lc "github.com/jeffersongoncalves/laravel-go-locale-cookie"
)

func newApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{lc.New()},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/", func(r *web.Request) *web.Response {
				return web.Text(lc.Locale(r) + "|" + lc.Short(lc.Locale(r)))
			})
		}},
	}, laraveltest.Env(map[string]string{
		"LOCALE_COOKIE_SUPPORTED": "en, pt_BR",
		"LOCALE_COOKIE_FALLBACK":  "en",
		"APP_URL":                 "http://example.com",
	}))
}

func TestResolvesTheCookieLocale(t *testing.T) {
	newApp(t).Get("/").AssertSee("en|en")
	newApp(t).WithCookie("locale", "pt_BR").Get("/").AssertSee("pt_BR|pt")
	newApp(t).WithCookie("locale", "de").Get("/").AssertSee("en|en")
}

func TestReadsAPlainCookieThroughEncryptCookies(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Cookie", "locale=pt_BR")
	if res := newApp(t).Do(req); res.Body != "pt_BR|pt" {
		t.Errorf("plain cookie read as %q", res.Body)
	}
}

func TestSwitchStoresTheLocaleAndRedirectsSafely(t *testing.T) {
	client := newApp(t)
	client.WithHeader("Referer", "http://example.com/docs?x=1").Get("/locale/pt_BR").
		AssertRedirect("http://example.com/docs?x=1").AssertCookie("locale", "pt_BR")
	client.WithHeader("Referer", "https://evil.test/").Get("/locale/xx").
		AssertRedirect("/").AssertCookie("locale", "en")
}

func TestHelpers(t *testing.T) {
	for in, want := range map[string]string{"pt_BR": "pt", "pt-BR": "pt", "EN": "en", "": "en"} {
		if got := lc.Short(in); got != want {
			t.Errorf("Short(%q) = %q", in, got)
		}
	}
	for _, c := range []struct{ referer, host, want string }{
		{"", "example.com", "/"},
		{"https://example.com/a", "example.com:8000", "https://example.com/a"},
		{"https://user@example.com/a", "EXAMPLE.com", "https://user@example.com/a"},
		{"https://example.com.evil.test/", "example.com", "/"},
		{"/relative", "example.com", "/"},
	} {
		if got := lc.SafeReferer(c.referer, c.host); got != c.want {
			t.Errorf("SafeReferer(%q, %q) = %q", c.referer, c.host, got)
		}
	}
}
