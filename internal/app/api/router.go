package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/hollyhox-21/bank_system/internal/middlewares"
)

func (a *Api) Router(metrics http.Handler, common ...func(http.Handler) http.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middlewares.Tracing())
	for _, mw := range common {
		r.Use(mw)
	}
	r.Get("/healthz", traceHandler("health", a.health))
	if metrics != nil {
		r.Handle("/metrics", metrics)
	}
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, frontendFile("index.html"))
	})
	r.Get("/app.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, frontendFile("app.js"))
	})
	r.Get("/styles.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, frontendFile("styles.css"))
	})
	r.Get("/front", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusMovedPermanently)
	})
	r.Get("/front/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusMovedPermanently)
	})
	r.Handle("/front/*", http.StripPrefix("/front/", http.FileServer(http.Dir(frontendDir()))))
	r.Get("/cbr/key-rate", traceHandler("keyRate", a.keyRate))
	r.Post("/register", traceHandler("register", a.register))
	r.Post("/login", traceHandler("login", a.login))
	r.Group(func(r chi.Router) {
		r.Use(middlewares.Auth(a.sec))
		r.Post("/accounts", traceHandler("createAccount", a.createAccount))
		r.Get("/accounts", traceHandler("accounts", a.accounts))
		r.Post("/accounts/{accountId}/deposit", traceHandler("deposit", a.deposit))
		r.Get("/accounts/{accountId}/predict", traceHandler("predict", a.predict))
		r.Post("/cards", traceHandler("issueCard", a.issueCard))
		r.Get("/cards", traceHandler("cards", a.cards))
		r.Post("/cards/{cardId}/pay", traceHandler("payByCard", a.payByCard))
		r.Post("/transfer", traceHandler("transfer", a.transfer))
		r.Post("/credits", traceHandler("createCredit", a.createCredit))
		r.Post("/credits/{creditId}/payments", traceHandler("repayCreditPayment", a.repayCreditPayment))
		r.Get("/credits/{creditId}/schedule", traceHandler("schedule", a.schedule))
		r.Get("/analytics", traceHandler("analytics", a.analytics))
	})
	return r
}
