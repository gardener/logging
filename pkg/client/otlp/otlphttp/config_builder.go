// Copyright 2025 SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

package otlphttp

import (
	"net/http"
	"net/url"

	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"

	"github.com/gardener/logging/v1/pkg/config"
)

// ConfigBuilder builds OTLP HTTP exporter options from configuration
type ConfigBuilder struct {
	cfg config.Config
}

// NewConfigBuilder creates a new OTLP HTTP configuration builder
func NewConfigBuilder(cfg config.Config) *ConfigBuilder {
	return &ConfigBuilder{cfg: cfg}
}

// Build constructs the exporter options
func (b *ConfigBuilder) Build() ([]otlploghttp.Option, error) {
	opts := []otlploghttp.Option{}

	b.configureEndpoint(&opts)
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
	b.configureProxy(&opts)

	return opts, nil
}

func (b *ConfigBuilder) configureTLS(opts *[]otlploghttp.Option) error {
	if b.cfg.OTLPConfig.Insecure && b.cfg.OTLPConfig.EndpointURL == "" {
		*opts = append(*opts, otlploghttp.WithInsecure())

		return nil
	}

	tlsConfig, err := b.cfg.OTLPConfig.BuildTLSConfig()
	if err != nil {
		return err
	}
	if tlsConfig != nil {
		*opts = append(*opts, otlploghttp.WithTLSClientConfig(tlsConfig))
	}

	return nil
}

func (b *ConfigBuilder) configureHeaders(opts *[]otlploghttp.Option) error {
	headers, err := b.cfg.OTLPConfig.ParseHeaders()
	if err != nil {
		return err
	}
	if len(headers) > 0 {
		*opts = append(*opts, otlploghttp.WithHeaders(headers))
	}

	return nil
}

func (b *ConfigBuilder) configureTimeout(opts *[]otlploghttp.Option) {
	if b.cfg.OTLPConfig.Timeout > 0 {
		*opts = append(*opts, otlploghttp.WithTimeout(b.cfg.OTLPConfig.Timeout))
	}
}

func (b *ConfigBuilder) configureCompression(opts *[]otlploghttp.Option) {
	if b.cfg.OTLPConfig.Compression > 0 {
		*opts = append(*opts, otlploghttp.WithCompression(otlploghttp.GzipCompression))
	}
}

func (b *ConfigBuilder) configureRetry(opts *[]otlploghttp.Option) error {
	retryConfig, err := b.cfg.OTLPConfig.BuildRetryConfig()
	if err != nil {
		return err
	}
	if retryConfig != nil {
		*opts = append(*opts, otlploghttp.WithRetry(otlploghttp.RetryConfig{
			Enabled:         retryConfig.Enabled,
			InitialInterval: retryConfig.InitialInterval,
			MaxInterval:     retryConfig.MaxInterval,
			MaxElapsedTime:  retryConfig.MaxElapsedTime,
		}))
	}

	return nil
}

func (b *ConfigBuilder) configureEndpoint(opts *[]otlploghttp.Option) {
	// TODO: check the correct order of precedence for EndpointURL vs Endpoint
	*opts = append(*opts, otlploghttp.WithURLPath(b.cfg.OTLPConfig.EndpointURLPath))

	if b.cfg.OTLPConfig.EndpointURL != "" {
		*opts = append(*opts, otlploghttp.WithEndpointURL(b.cfg.OTLPConfig.EndpointURL))
	} else {
		*opts = append(*opts, otlploghttp.WithEndpoint(b.cfg.OTLPConfig.Endpoint))
	}
}

func (b *ConfigBuilder) configureProxy(opts *[]otlploghttp.Option) {
	if b.cfg.OTLPConfig.HTTPProxy == "" {
		return
	}

	proxyURL, err := url.Parse(b.cfg.OTLPConfig.HTTPProxy)
	if err != nil {
		return
	}

	*opts = append(*opts, otlploghttp.WithProxy(func(_ *http.Request) (*url.URL, error) {
		return proxyURL, nil
	}))
}
