// Copyright 2025 SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

package otlpgrpc

import (
	"github.com/go-logr/logr"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"google.golang.org/grpc/credentials"

	"github.com/gardener/logging/v1/pkg/config"
)

// ConfigBuilder builds OTLP gRPC exporter options from configuration
type ConfigBuilder struct {
	cfg    config.Config
	logger logr.Logger
}

// NewConfigBuilder creates a new OTLP gRPC configuration builder
func NewConfigBuilder(cfg config.Config, logger logr.Logger) *ConfigBuilder {
	return &ConfigBuilder{cfg: cfg, logger: logger}
}

// Build constructs the exporter options
func (b *ConfigBuilder) Build() ([]otlploggrpc.Option, error) {
	opts := []otlploggrpc.Option{
		otlploggrpc.WithEndpoint(b.cfg.OTLPConfig.Endpoint),
	}

	if err := b.configureTLS(&opts); err != nil {
		return nil, err
	}
	if err := b.configureHeaders(&opts); err != nil {
		return nil, err
	}
	b.configureTimeout(&opts)
	b.configureCompression(&opts)
	if err := b.configureRetry(&opts); err != nil {
		return nil, err
	}

	return opts, nil
}

func (b *ConfigBuilder) configureTLS(opts *[]otlploggrpc.Option) error {
	if b.cfg.OTLPConfig.Insecure {
		*opts = append(*opts, otlploggrpc.WithInsecure())
		b.logger.Info("OTLP gRPC client configured with insecure connection")

		return nil
	}

	tlsConfig, err := b.cfg.OTLPConfig.BuildTLSConfig()
	if err != nil {
		return err
	}
	*opts = append(*opts, otlploggrpc.WithTLSCredentials(
		credentials.NewTLS(tlsConfig)))

	return nil
}

func (b *ConfigBuilder) configureHeaders(opts *[]otlploggrpc.Option) error {
	headers, err := b.cfg.OTLPConfig.ParseHeaders()
	if err != nil {
		return err
	}
	if len(headers) > 0 {
		*opts = append(*opts, otlploggrpc.WithHeaders(headers))
	}

	return nil
}

func (b *ConfigBuilder) configureTimeout(opts *[]otlploggrpc.Option) {
	if b.cfg.OTLPConfig.Timeout > 0 {
		*opts = append(*opts, otlploggrpc.WithTimeout(b.cfg.OTLPConfig.Timeout))
	}
}

func (b *ConfigBuilder) configureCompression(opts *[]otlploggrpc.Option) {
	if b.cfg.OTLPConfig.Compression > 0 {
		*opts = append(*opts, otlploggrpc.WithCompressor(compressionToString(b.cfg.OTLPConfig.Compression)))
	}
}

func (b *ConfigBuilder) configureRetry(opts *[]otlploggrpc.Option) error {
	retryConfig, err := b.cfg.OTLPConfig.BuildRetryConfig()
	if err != nil {
		return err
	}
	if retryConfig != nil {
		*opts = append(*opts, otlploggrpc.WithRetry(otlploggrpc.RetryConfig{
			Enabled:         retryConfig.Enabled,
			InitialInterval: retryConfig.InitialInterval,
			MaxInterval:     retryConfig.MaxInterval,
			MaxElapsedTime:  retryConfig.MaxElapsedTime,
		}))
	}

	return nil
}

// compressionToString maps compression integer to string
func compressionToString(compression int) string {
	switch compression {
	case 1:
		return "gzip"
	default:
		return "none"
	}
}
