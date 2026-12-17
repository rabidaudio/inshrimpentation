package server

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/go-chi/httplog/v3"

	"github.com/go-chi/chi/v5"
	"github.com/rabidaudio/api"
	"github.com/rabidaudio/api/env"
	"github.com/rabidaudio/inshrimpentation/database"
	"github.com/rabidaudio/inshrimpentation/logger"
)

type RouteBuilder func(r chi.Router)

type MeasureFn func(ctx context.Context) ([]*database.Measurement, error)

type ServerArgs struct {
	DB        *database.DB
	AssetSrc  AssetHost
	MeasureFn MeasureFn
}

func NewServer(args *ServerArgs) http.Handler {
	r := chi.NewRouter()

	l := logger.Logger()

	// attach to context
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			ctx = database.WithDB(ctx, args.DB)
			ctx = logger.WithLogger(ctx, l)
			ctx = context.WithValue(ctx, "MeasureFn", args.MeasureFn)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})

	// health check
	r.Get("/", HealthCheck)
	// other routes
	apiBuilder(r)

	s := chi.NewRouter()

	// Logging middleware
	s.Use(httplog.RequestLogger(l, nil))

	// reverse-proxy requests at /live/* to mediamtx
	livestream(s, "/live", "https://localhost:8892/cam")

	// api
	s.Mount("/api", r)

	// serve static files from dist outside of /api path
	s.Mount("/", args.AssetSrc)

	return s
}

type healthResponseBody struct {
	Environment env.Environment `json:"environment"`
	CurrentTime time.Time       `json:"current_time"`
}

// HealthCheck implements a simple endpoint for checking if the server is running.
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	api.Respond(w, &healthResponseBody{
		Environment: env.Env(),
		CurrentTime: time.Now(),
	}, "OK")
}

func livestream(mux *chi.Mux, path, upstreamurl string) {
	upstream, err := url.Parse(upstreamurl)
	if err != nil {
		panic(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(upstream)
	proxy.Transport = &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // allow self-signed cert
		},
	}
	mux.Handle(path, http.RedirectHandler(path+"/", http.StatusTemporaryRedirect))
	mux.Handle(path+"/*", http.StripPrefix(path, proxy))
}
