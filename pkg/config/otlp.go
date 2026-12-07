// Copyright 2025 SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0
package config

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

// DQueConfig contains the dqueue settings
type DQueConfig struct {
	DQueDir         string `mapstructure:"dque_dir"`
	DQueSegmentSize int    `mapstructure:"dque_segment_size"`
	// DQueSync is the raw sync mode ("normal" or "full"). Use IsSync to get the derived bool.
	DQueSync string `mapstructure:"dque_sync"`
	DQueName string `mapstructure:"dque_name"`
}

// DefaultDQueConfig holds dque configurations for the buffer
var DefaultDQueConfig = DQueConfig{
	DQueDir:         "/tmp/flb-storage",
	DQueSegmentSize: 500,
	DQueSync:        "normal",
	DQueName:        "dque",
}

// IsSync reports whether the dque should be synced to disk on every write.
// It is derived from the raw DQueSync mode: "full" means sync, "normal" (or empty) does not.
// Callers should validate the raw value with ValidateDQueSync at parse time.
func (c DQueConfig) IsSync() bool {
	return c.DQueSync == "full"
}

// ValidateDQueSync checks that the raw DQueSync mode is one of the accepted values.
func (c DQueConfig) ValidateDQueSync() error {
	switch c.DQueSync {
	case "normal", "full", "":
		return nil
	default:
		return fmt.Errorf("invalid string queueSync: %v", c.DQueSync)
	}
}

// OTLPConfig holds configuration for otlp endpoint
type OTLPConfig struct {
	Endpoint        string        `mapstructure:"endpoint"`
	EndpointURL     string        `mapstructure:"endpoint_url"`
	EndpointURLPath string        `mapstructure:"endpoint_url_path"`
	Insecure        bool          `mapstructure:"insecure"`
	Compression     int           `mapstructure:"compression"`
	Timeout         time.Duration `mapstructure:"timeout"`
	// Headers is a raw JSON object string of additional headers. Use ParseHeaders to get the map.
	Headers string `mapstructure:"headers"`

	DQueConfig DQueConfig `mapstructure:",squash"`

	// Batch Processor configuration fields
	DQueBatchProcessorMaxQueueSize     int           `mapstructure:"dque_batch_processor_max_queue_size"`
	DQueBatchProcessorMaxBatchSize     int           `mapstructure:"dque_batch_processor_max_batch_size"`
	DQueBatchProcessorExportTimeout    time.Duration `mapstructure:"dque_batch_processor_export_timeout"`
	DQueBatchProcessorExportInterval   time.Duration `mapstructure:"dque_batch_processor_export_interval"`
	DQueBatchProcessorExportBufferSize int           `mapstructure:"dque_batch_processor_export_buffer_size"`

	// Retry configuration fields
	RetryEnabled         bool          `mapstructure:"retry_enabled"`
	RetryInitialInterval time.Duration `mapstructure:"retry_initial_interval"`
	RetryMaxInterval     time.Duration `mapstructure:"retry_max_interval"`
	RetryMaxElapsedTime  time.Duration `mapstructure:"retry_max_elapsed_time"`

	// Throttle configuration fields
	ThrottleEnabled        bool `mapstructure:"throttle_enabled"`
	ThrottleRequestsPerSec int  `mapstructure:"throttle_requests_per_sec"` // Maximum requests per second, 0 means no limit

	// SDK BatchProcessor configuration fields
	// When UseSDKBatchProcessor is true, uses OTEL SDK BatchProcessor instead of DQueBatchProcessor
	// SDK BatchProcessor is in-memory only (no disk persistence) but follows OTEL standards
	UseSDKBatchProcessor       bool          `mapstructure:"use_sdk_batch_processor"`
	SDKBatchMaxQueueSize       int           `mapstructure:"sdk_batch_max_queue_size"`
	SDKBatchExportTimeout      time.Duration `mapstructure:"sdk_batch_export_timeout"`
	SDKBatchExportInterval     time.Duration `mapstructure:"sdk_batch_export_interval"`
	SDKBatchExportMaxBatchSize int           `mapstructure:"sdk_batch_export_max_batch_size"`

	// HTTPProxy is the proxy URL for HTTP transport
	HTTPProxy string `mapstructure:"http_proxy"`

	// TLS configuration fields
	TLSCertFile           string `mapstructure:"tls_cert_file"`
	TLSKeyFile            string `mapstructure:"tls_key_file"`
	TLSCAFile             string `mapstructure:"tls_ca_file"`
	TLSServerName         string `mapstructure:"tls_server_name"`
	TLSInsecureSkipVerify bool   `mapstructure:"tls_insecure_skip_verify"`
	TLSMinVersion         string `mapstructure:"tls_min_version"`
	TLSMaxVersion         string `mapstructure:"tls_max_version"`
}

// DefaultOTLPConfig holds the default configuration for OTLP
var DefaultOTLPConfig = OTLPConfig{
	Endpoint:               "localhost:4317",
	EndpointURL:            "",
	EndpointURLPath:        "/v1/logs",
	Insecure:               false,
	Compression:            0, // No compression by default
	Timeout:                30 * time.Second,
	Headers:                "",
	RetryEnabled:           true,
	RetryInitialInterval:   5 * time.Second,
	RetryMaxInterval:       30 * time.Second,
	RetryMaxElapsedTime:    1 * time.Minute,
	ThrottleEnabled:        false,
	ThrottleRequestsPerSec: 0, // No throttling by default
	TLSCertFile:            "",
	TLSKeyFile:             "",
	TLSCAFile:              "",
	TLSServerName:          "",
	TLSInsecureSkipVerify:  false,
	TLSMinVersion:          "1.2", // TLS 1.2 as default minimum
	TLSMaxVersion:          "",    // Use Go's default maximum

	DQueConfig: DefaultDQueConfig, // Use default dque config

	// Batch Processor defaults - tuned to prevent OOM under high load
	DQueBatchProcessorMaxQueueSize:     512,              // Max records in queue before dropping
	DQueBatchProcessorMaxBatchSize:     256,              // Max records per export batch
	DQueBatchProcessorExportTimeout:    30 * time.Second, // Timeout for single export
	DQueBatchProcessorExportInterval:   1 * time.Second,  // Flush interval
	DQueBatchProcessorExportBufferSize: 10,

	// SDK BatchProcessor defaults (used when UseSDKBatchProcessor is true)
	UseSDKBatchProcessor:       false,            // Default to DQueBatchProcessor for disk persistence
	SDKBatchMaxQueueSize:       2048,             // OTEL SDK default max queue size
	SDKBatchExportTimeout:      30 * time.Second, // Export timeout
	SDKBatchExportInterval:     1 * time.Second,  // Export interval
	SDKBatchExportMaxBatchSize: 512,              // Max batch size for export
}

// RetryConfig holds the retry configuration for OTLP exporter
type RetryConfig struct {
	Enabled         bool
	InitialInterval time.Duration
	MaxInterval     time.Duration
	MaxElapsedTime  time.Duration
}

// BuildRetryConfig derives the retry configuration from the raw retry_* fields.
// It returns (nil, nil) when retry is disabled, and validates the intervals otherwise.
func (c OTLPConfig) BuildRetryConfig() (*RetryConfig, error) {
	if !c.RetryEnabled {
		return nil, nil
	}

	if c.RetryInitialInterval <= 0 {
		return nil, fmt.Errorf("RetryInitialInterval must be positive, got %v", c.RetryInitialInterval)
	}
	if c.RetryMaxInterval <= 0 {
		return nil, fmt.Errorf("RetryMaxInterval must be positive, got %v", c.RetryMaxInterval)
	}
	if c.RetryMaxElapsedTime <= 0 {
		return nil, fmt.Errorf("RetryMaxElapsedTime must be positive, got %v", c.RetryMaxElapsedTime)
	}
	if c.RetryInitialInterval > c.RetryMaxInterval {
		return nil, fmt.Errorf("RetryInitialInterval (%v) cannot be greater than RetryMaxInterval (%v)",
			c.RetryInitialInterval, c.RetryMaxInterval)
	}

	return &RetryConfig{
		Enabled:         c.RetryEnabled,
		InitialInterval: c.RetryInitialInterval,
		MaxInterval:     c.RetryMaxInterval,
		MaxElapsedTime:  c.RetryMaxElapsedTime,
	}, nil
}

// BuildTLSConfig derives a *tls.Config from the raw tls_* fields.
// It returns (nil, nil) when no TLS settings are configured, and loads
// certificate/CA files from disk otherwise (so it can fail with I/O errors).
func (c OTLPConfig) BuildTLSConfig() (*tls.Config, error) {
	if c.TLSCertFile == "" && c.TLSKeyFile == "" && c.TLSCAFile == "" &&
		c.TLSServerName == "" && !c.TLSInsecureSkipVerify &&
		(c.TLSMinVersion == "" || c.TLSMinVersion == "1.2") && c.TLSMaxVersion == "" {
		return nil, nil
	}

	tlsConfig := &tls.Config{
		ServerName:         c.TLSServerName,
		InsecureSkipVerify: c.TLSInsecureSkipVerify, // #nosec G402 //nolint:gosec // This is configured by the user
	}

	if c.TLSCertFile != "" && c.TLSKeyFile != "" {
		cert, err := tls.LoadX509KeyPair(c.TLSCertFile, c.TLSKeyFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load client certificate: %w", err)
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	} else if c.TLSCertFile != "" || c.TLSKeyFile != "" {
		return nil, errors.New("both TLSCertFile and TLSKeyFile must be specified together")
	}

	if c.TLSCAFile != "" {
		caCert, err := os.ReadFile(c.TLSCAFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read CA certificate file: %w", err)
		}
		caCertPool := x509.NewCertPool()
		if !caCertPool.AppendCertsFromPEM(caCert) {
			return nil, errors.New("failed to parse CA certificate")
		}
		tlsConfig.RootCAs = caCertPool
	}

	if c.TLSMinVersion != "" {
		minVersion, err := parseTLSVersion(c.TLSMinVersion)
		if err != nil {
			return nil, fmt.Errorf("invalid TLSMinVersion: %w", err)
		}
		tlsConfig.MinVersion = minVersion
	}

	if c.TLSMaxVersion != "" {
		maxVersion, err := parseTLSVersion(c.TLSMaxVersion)
		if err != nil {
			return nil, fmt.Errorf("invalid TLSMaxVersion: %w", err)
		}
		tlsConfig.MaxVersion = maxVersion
	}

	if tlsConfig.MinVersion != 0 && tlsConfig.MaxVersion != 0 && tlsConfig.MinVersion > tlsConfig.MaxVersion {
		return nil, errors.New("TLSMinVersion cannot be greater than TLSMaxVersion")
	}

	return tlsConfig, nil
}

func parseTLSVersion(version string) (uint16, error) {
	switch version {
	case "1.0":
		return tls.VersionTLS10, nil
	case "1.1":
		return tls.VersionTLS11, nil
	case "1.2":
		return tls.VersionTLS12, nil
	case "1.3":
		return tls.VersionTLS13, nil
	default:
		return 0, fmt.Errorf("unsupported TLS version: %s (supported: 1.0, 1.1, 1.2, 1.3)", version)
	}
}

// ParseHeaders parses the raw Headers JSON object string into a map.
// It returns an empty map when Headers is empty.
func (c OTLPConfig) ParseHeaders() (map[string]string, error) {
	if c.Headers == "" {
		return map[string]string{}, nil
	}

	if len(c.Headers) > MaxJSONSize {
		return nil, fmt.Errorf("field Headers JSON exceeds maximum size of %d bytes", MaxJSONSize)
	}

	var headerMap map[string]string
	if err := json.Unmarshal([]byte(c.Headers), &headerMap); err != nil {
		return nil, fmt.Errorf("failed to parse Headers JSON: %w", err)
	}

	return headerMap, nil
}
