package httpapi

import (
	"github.com/primandproper/beeline/version"

	"github.com/primandproper/primitives-go/v3/observability/logging"
	"github.com/primandproper/primitives-go/v3/observability/metrics"
	"github.com/primandproper/primitives-go/v3/observability/tracing"
	"github.com/primandproper/primitives-go/v3/routing"
	chibackend "github.com/primandproper/primitives-go/v3/routing/backends/chi"
)

// maxRequestBodyBytes fits a submit at its cap of 10,000 results and a detailed area
// polygon, both of which outgrow the router's 1 MiB default.
const maxRequestBodyBytes = 8 << 20

// NewRouter builds beeline's router: the chi backend under the typed OpenAPI
// router, encoding through wireEncoder and enveloping disabled so response
// bodies stay this API's bare JSON. Callers register routes, then must check
// router.Err() before serving.
func NewRouter(
	logger logging.Logger,
	tracerProvider tracing.Provider,
	metricsProvider metrics.Provider,
	cfg *chibackend.Config,
	opts ...routing.RouterOption,
) *routing.Router {
	backend := chibackend.NewBackend(cfg,
		chibackend.WithLogger(logger),
		chibackend.WithTracerProvider(tracerProvider),
		chibackend.WithMetricsProvider(metricsProvider),
	)
	router := routing.New(backend, newWireEncoder(logger),
		append([]routing.RouterOption{
			routing.WithLogger(logger),
			routing.WithTracerProvider(tracerProvider),
			routing.WithTitle("Beeline"),
			routing.WithVersion(version.CommitHash),
			routing.WithDefaultEnvelope(false),
			routing.WithErrorEncoder(encodeError),
			routing.WithDefaultMaxRequestBody(maxRequestBodyBytes),
		}, opts...)...)

	// The escape hatch every typed handler's error path depends on; must precede
	// route registration.
	router.Use(wireMiddleware())

	return router
}
