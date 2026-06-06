package admin

import (
	"context"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"net/http/pprof"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/hollyhox-21/bank_system/api/docs"
	"github.com/hollyhox-21/bank_system/pkg/closer"
)

type IndexData struct {
	Links Links
}

type Links struct {
	GrafanaURL    string
	MailpitURL    string
	PrometheusURL string
	JaegerURL     string
}

// NewServer builds the admin HTTP server and registers its graceful shutdown
// with the closer.
func NewServer(addr string, links Links, apiAddr string) *http.Server {
	srv := &http.Server{
		Addr:              addr,
		Handler:           router(links, apiAddr),
		ReadHeaderTimeout: 5 * time.Second,
	}
	closer.Add(func() error {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	})
	return srv
}

func router(links Links, apiAddr string) http.Handler {
	docs.SwaggerInfo.Host = swaggerHost(apiAddr)
	r := chi.NewRouter()
	r.Get("/", index(links))
	r.Get("/docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/index.html", http.StatusMovedPermanently)
	})
	r.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/docs/doc.json")))

	r.Get("/pprof", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/pprof/", http.StatusMovedPermanently)
	})
	r.Get("/pprof/", pprofIndex)
	r.Get("/pprof/cmdline", pprof.Cmdline)
	r.Get("/pprof/profile", download("cpu.pprof", pprof.Profile))
	r.Get("/pprof/symbol", pprof.Symbol)
	r.Post("/pprof/symbol", pprof.Symbol)
	r.Get("/pprof/trace", download("trace.out", pprof.Trace))
	for _, name := range []string{"allocs", "block", "goroutine", "heap", "mutex", "threadcreate"} {
		name := name
		r.Get("/pprof/"+name, download(fmt.Sprintf("%s.pprof", name), pprof.Handler(name).ServeHTTP))
	}
	return r
}

func swaggerHost(apiAddr string) string {
	host, port, err := net.SplitHostPort(apiAddr)
	if err != nil {
		return strings.TrimPrefix(strings.TrimPrefix(apiAddr, "http://"), "https://")
	}
	if host == "" || host == "0.0.0.0" || host == "::" || host == "[::]" {
		host = "localhost"
	}
	return net.JoinHostPort(host, port)
}

func index(links Links) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeHTML(w, indexTemplate, IndexData{Links: links})
	}
}

func pprofIndex(w http.ResponseWriter, _ *http.Request) {
	writeHTML(w, pprofTemplate, nil)
}

func download(filename string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
		h(w, r)
	}
}

func writeHTML(w http.ResponseWriter, text string, data interface{}) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tpl := template.Must(template.New("admin").Parse(text))
	_ = tpl.Execute(w, data)
}

const indexTemplate = `<!doctype html>
<html lang="ru">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Bank System Admin</title>
  <style>
    body { font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; max-width: 760px; margin: 48px auto; padding: 0 20px; color: #1f2933; background: #f6f7f4; }
    main { background: #fff; border: 1px solid #d9dee5; border-radius: 8px; padding: 24px; }
    h1 { margin-top: 0; }
    ul { display: grid; gap: 12px; padding-left: 20px; }
    a { color: #0f766e; font-weight: 700; }
    p { color: #667085; }
  </style>
</head>
<body>
  <main>
    <h1>Bank System Admin</h1>
    <p>Административные инструменты сервиса.</p>
    <ul>
      <li><a href="/docs">/docs</a> — Swagger-документация по API сервиса</li>
      <li><a href="/pprof">/pprof</a> — профилировщик приложения</li>
      <li><a href="{{ .Links.MailpitURL }}" target="_blank" rel="noopener noreferrer">Mailpit</a> — локальные email-уведомления</li>
      <li><a href="{{ .Links.GrafanaURL }}" target="_blank" rel="noopener noreferrer">Grafana</a> — дашборды метрик</li>
      <li><a href="{{ .Links.PrometheusURL }}" target="_blank" rel="noopener noreferrer">Prometheus</a> — сбор и просмотр метрик</li>
      <li><a href="{{ .Links.JaegerURL }}" target="_blank" rel="noopener noreferrer">Jaeger</a> — просмотр trace</li>
    </ul>
  </main>
</body>
</html>`

const pprofTemplate = `<!doctype html>
<html lang="ru">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Bank System pprof</title>
  <style>
    body { font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; max-width: 860px; margin: 48px auto; padding: 0 20px; color: #1f2933; background: #f6f7f4; }
    main { background: #fff; border: 1px solid #d9dee5; border-radius: 8px; padding: 24px; }
    h1 { margin-top: 0; }
    form, .profiles { display: grid; gap: 12px; margin-top: 18px; }
    label { display: grid; gap: 6px; color: #667085; }
    input { max-width: 180px; min-height: 36px; border: 1px solid #d9dee5; border-radius: 6px; padding: 6px 10px; }
    button { width: fit-content; min-height: 38px; border: 1px solid #0f766e; border-radius: 6px; background: #0f766e; color: #fff; padding: 8px 14px; font-weight: 700; cursor: pointer; }
    a { color: #0f766e; }
    .profiles { grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); }
    .profile { border: 1px solid #d9dee5; border-radius: 8px; padding: 14px; background: #fff; }
    .profile h3 { margin: 0 0 6px; }
    .profile p { margin: 0 0 12px; color: #667085; min-height: 42px; }
  </style>
</head>
<body>
  <main>
    <p><a href="/">← admin</a></p>
    <h1>Профилировщик</h1>
    <form action="/pprof/profile" method="get">
      <label>
        Длительность CPU-профиля, секунд
        <input name="seconds" type="number" min="1" max="120" value="30">
      </label>
      <button type="submit">Начать запись и скачать CPU профиль</button>
    </form>
    <form action="/pprof/trace" method="get">
      <label>
        Длительность trace, секунд
        <input name="seconds" type="number" min="1" max="120" value="5">
      </label>
      <button type="submit">Начать запись и скачать trace</button>
    </form>
    <h2>Профили</h2>
    <div class="profiles">
      <section class="profile">
        <h3>heap</h3>
        <p>Снимок памяти, выделенной живыми объектами.</p>
        <form action="/pprof/heap" method="get"><button type="submit">Снять и скачать heap</button></form>
      </section>
      <section class="profile">
        <h3>goroutine</h3>
        <p>Текущие goroutine и их stack trace.</p>
        <form action="/pprof/goroutine" method="get"><button type="submit">Снять и скачать goroutine</button></form>
      </section>
      <section class="profile">
        <h3>allocs</h3>
        <p>История всех выделений памяти.</p>
        <form action="/pprof/allocs" method="get"><button type="submit">Снять и скачать allocs</button></form>
      </section>
      <section class="profile">
        <h3>mutex</h3>
        <p>Задержки на mutex-блокировках.</p>
        <form action="/pprof/mutex" method="get"><button type="submit">Снять и скачать mutex</button></form>
      </section>
      <section class="profile">
        <h3>block</h3>
        <p>Блокировки goroutine на синхронизации.</p>
        <form action="/pprof/block" method="get"><button type="submit">Снять и скачать block</button></form>
      </section>
      <section class="profile">
        <h3>threadcreate</h3>
        <p>Создание системных потоков приложением.</p>
        <form action="/pprof/threadcreate" method="get"><button type="submit">Снять и скачать threadcreate</button></form>
      </section>
    </div>
  </main>
</body>
</html>`
