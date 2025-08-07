package api

import (
	"net/http"

	_ "github.com/orenvadi/affarm-test-task/docs"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func NewRouter(h *Handlers) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /currency/add", h.AddCurrency)
	mux.HandleFunc("POST /currency/remove", h.RemoveCurrency)
	mux.HandleFunc("POST /currency/price", h.GetPrice)

	mux.HandleFunc("/swagger/", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"), // url to the API definition
	))

	return mux
}
