// Copyright 2026 SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

package app

import (
	"reflect"
	"sync"
	"time"

	"github.com/fluent/fluent-bit-go/output"
	"github.com/go-logr/logr"
	"github.com/prometheus/client_golang/prometheus"
	"k8s.io/component-base/version"

	"github.com/gardener/logging/v1/pkg/client/otlp"
	"github.com/gardener/logging/v1/pkg/config"
	"github.com/gardener/logging/v1/pkg/log"
	"github.com/gardener/logging/v1/pkg/metrics"
	"github.com/gardener/logging/v1/pkg/plugin"
)

var (
	appInstance *App
	appOnce     sync.Once
)

// App holds the shared singleton state for the fluent-bit gardener output plugin,
// including the plugin registry, logger, and metrics setup.
type App struct {
	PluginsRegistry    *plugin.Registry
	Logger             logr.Logger
	PprofOnce          sync.Once
	PrometheusRegistry *prometheus.Registry
	OTLPMetricsSetup   *otlp.MetricsSetup
	PluginMetrics      *metrics.FluentBitGardenerMetrics
	ConfigSchema       []output.ConfigMap
}

// Init initializes the app singleton exactly once, setting up the logger,
// plugin registry, and Prometheus/OTLP metrics.
func Init() {
	appOnce.Do(func() {
		logger := log.New("info")
		logger.Info("Starting fluent-bit-gardener-output-plugin",
			"version", version.Get().GitVersion,
			"revision", version.Get().GitCommit,
			"gitTreeState", version.Get().GitTreeState,
		)

		pluginsRegistry := plugin.NewRegistry(logger)

		reg := metrics.NewRegistry()
		pluginMetrics := metrics.RegisterFluentBitGardenerMetrics(reg)
		otlpMetricsSetup, _ := otlp.RegisterMetricsSetup(reg)

		configSchema := buildPluginConfigSchema(reflect.TypeFor[config.Config]())

		appInstance = &App{
			PluginsRegistry:    pluginsRegistry,
			Logger:             logger,
			PrometheusRegistry: reg,
			PluginMetrics:      pluginMetrics,
			OTLPMetricsSetup:   otlpMetricsSetup,
			ConfigSchema:       configSchema,
		}
	})
}

// Inst returns the initialized app singleton. Init must be called before Inst.
func Inst() *App {
	return appInstance
}

// Helper function that builds the Fluent Bit output plugin schema, which the
// Fluent Bit engine uses to validate the configuration before passing it to
// the plugin. It does this by recursively traversing all configuration fields
// and looking for struct tags such as flbname, flbdefaultvalue, and flbdescription.
func buildPluginConfigSchema(t reflect.Type) []output.ConfigMap {
	var schema []output.ConfigMap
	for field := range t.Fields() {
		// Recurse into nested structs (but not time.Duration, a struct-free named int64
		// we treat as a scalar leaf).
		if field.Type.Kind() == reflect.Struct && field.Type != reflect.TypeFor[time.Duration]() {
			schema = append(schema, buildPluginConfigSchema(field.Type)...)

			continue
		}

		name, ok := field.Tag.Lookup("flbname")
		if !ok {
			continue
		}

		var fieldType int
		switch {
		case field.Type == reflect.TypeFor[time.Duration]():
			fieldType = output.FLB_CONFIG_MAP_STR
		case field.Type.Kind() == reflect.Bool:
			fieldType = output.FLB_CONFIG_MAP_BOOL
		case field.Type.Kind() >= reflect.Int && field.Type.Kind() <= reflect.Uint64:
			fieldType = output.FLB_CONFIG_MAP_INT
		default:
			fieldType = output.FLB_CONFIG_MAP_STR
		}

		schema = append(schema, output.ConfigMap{
			Type:     fieldType,
			Name:     name,
			DefValue: field.Tag.Get("flbdefaultvalue"),
			Desc:     field.Tag.Get("flbdescription"),
		})
	}

	return schema
}
