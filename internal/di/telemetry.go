package di

import (
	"context"

	"github.com/juju/errors"
	"github.com/spf13/viper"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	stdout "go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/exporters/zipkin"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.25.0"
	oteltrace "go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

func ProvideTracerProvider(v *viper.Viper) (oteltrace.TracerProvider, error) {
	v.SetDefault("tracing.enabled", true)
	v.SetDefault("tracing.exporter", "stdout")
	v.SetDefault("tracing.sampler.type", "always")

	serviceName := v.GetString("service_name")
	tracingEnabled := v.GetBool("tracing.enabled")
	exporterStr := v.GetString("tracing.exporter")
	collectorEndpoint := v.GetString("tracing.collector_endpoint")
	samplerType := v.GetString("tracing.sampler.type")
	fraction := v.GetFloat64("tracing.sampler.fraction")

	if !tracingEnabled {
		return noop.NewTracerProvider(), nil
	}

	var exporter sdktrace.SpanExporter
	var err error

	switch exporterStr {
	case "zipkin":
		exporter, err = zipkin.New(collectorEndpoint)
	case "otlp":
		client := otlptracegrpc.NewClient(otlptracegrpc.WithInsecure(), otlptracegrpc.WithEndpoint(collectorEndpoint))
		exporter, err = otlptrace.New(context.TODO(), client)
	case "otlphttp":
		client := otlptracehttp.NewClient(otlptracehttp.WithInsecure(), otlptracehttp.WithEndpoint(collectorEndpoint))
		exporter, err = otlptrace.New(context.TODO(), client)
	case "stdout":
		exporter, err = stdout.New(stdout.WithPrettyPrint())
	default:
		exporter, err = stdout.New(stdout.WithPrettyPrint())
	}

	if err != nil {
		return nil, errors.Trace(err)
	}

	var sampler sdktrace.Sampler
	switch samplerType {
	case "always":
		sampler = sdktrace.AlwaysSample()
	case "never":
		sampler = sdktrace.NeverSample()
	case "ratio":
		sampler = sdktrace.TraceIDRatioBased(fraction)
	default:
		return nil, errors.NotSupportedf("sampler %s", samplerType)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sampler),
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(
			resource.NewWithAttributes(
				semconv.SchemaURL,
				semconv.ServiceNameKey.String(serviceName),
			),
		),
	)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.Baggage{}, propagation.TraceContext{}))
	return tp, nil
}

func ProvideTracer() oteltrace.Tracer {
	return otel.GetTracerProvider().Tracer("webhooks-service", oteltrace.WithInstrumentationVersion("0.1"))
}

func shutdown(lc fx.Lifecycle, logger *zap.Logger, tp oteltrace.TracerProvider) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return nil
		},
		OnStop: func(ctx context.Context) error {
			tp, ok := tp.(*sdktrace.TracerProvider)
			if !ok {
				return nil
			}

			return tp.Shutdown(context.Background())
		},
	})
}

var TelemetryModule = fx.Options(
	fx.Provide(
		ProvideTracerProvider,
		ProvideTracer,
	),

	fx.Invoke(shutdown),
)
