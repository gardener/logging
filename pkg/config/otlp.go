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
	DQueDir         string `mapstructure:"dque_dir" flbname:"dque_dir" flbdefaultvalue:"/tmp/flb-storage" flbdescription:"DQue storage directory"`
	DQueSegmentSize int    `mapstructure:"dque_segment_size" flbname:"dque_segment_size" flbdefaultvalue:"500" flbdescription:"DQue segment size"`
	// DQueSync is the raw sync mode ("normal" or "full"). Use IsSync to get the derived bool.
	DQueSync string `mapstructure:"dque_sync" flbname:"dque_sync" flbdefaultvalue:"normal" flbdescription:"DQue sync mode (normal or full)"`
	DQueName string `mapstructure:"dque_name" flbname:"dque_name" flbdefaultvalue:"dque" flbdescription:"DQue name"`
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
	Endpoint        string        `mapstructure:"endpoint" flbname:"endpoint" flbdefaultvalue:"localhost:4317" flbdescription:"OTLP gRPC endpoint"`
	EndpointURL     string        `mapstructure:"endpoint_url" flbname:"endpoint_url" flbdefaultvalue:"" flbdescription:"OTLP HTTP endpoint URL"`
	EndpointURLPath string        `mapstructure:"endpoint_url_path" flbname:"endpoint_url_path" flbdefaultvalue:"/v1/logs" flbdescription:"OTLP HTTP endpoint path"`
	Insecure        bool          `mapstructure:"insecure" flbname:"insecure" flbdefaultvalue:"false" flbdescription:"Disable TLS"`
	Compression     int           `mapstructure:"compression" flbname:"compression" flbdefaultvalue:"0" flbdescription:"Compression type (0=none, 1=gzip)"`
	Timeout         time.Duration `mapstructure:"timeout" flbname:"timeout" flbdefaultvalue:"30s" flbdescription:"Export timeout"`
	// Headers is a raw JSON object string of additional headers. Use ParseHeaders to get the map.
	Headers string `mapstructure:"headers" flbname:"headers" flbdefaultvalue:"" flbdescription:"Additional headers as JSON object"`

	DQueConfig DQueConfig `mapstructure:",squash"`

	// Batch Processor configuration fields
	DQueBatchProcessorMaxQueueSize     int           `mapstructure:"dque_batch_processor_max_queue_size" flbname:"dque_batch_processor_max_queue_size" flbdefaultvalue:"512" flbdescription:"DQue batch processor max queue size"`
	DQueBatchProcessorMaxBatchSize     int           `mapstructure:"dque_batch_processor_max_batch_size" flbname:"dque_batch_processor_max_batch_size" flbdefaultvalue:"256" flbdescription:"DQue batch processor max batch size"`
	DQueBatchProcessorExportTimeout    time.Duration `mapstructure:"dque_batch_processor_export_timeout" flbname:"dque_batch_processor_export_timeout" flbdefaultvalue:"30s" flbdescription:"DQue batch processor export timeout"`
	DQueBatchProcessorExportInterval   time.Duration `mapstructure:"dque_batch_processor_export_interval" flbname:"dque_batch_processor_export_interval" flbdefaultvalue:"1s" flbdescription:"DQue batch processor export interval"`
	DQueBatchProcessorExportBufferSize int           `mapstructure:"dque_batch_processor_export_buffer_size" flbname:"dque_batch_processor_export_buffer_size" flbdefaultvalue:"10" flbdescription:"DQue batch processor export buffer size"`

	// Retry configuration fields
	RetryEnabled         bool          `mapstructure:"retry_enabled" flbname:"retry_enabled" flbdefaultvalue:"true" flbdescription:"Enable export retry"`
	RetryInitialInterval time.Duration `mapstructure:"retry_initial_interval" flbname:"retry_initial_interval" flbdefaultvalue:"5s" flbdescription:"Initial retry interval"`
	RetryMaxInterval     time.Duration `mapstructure:"retry_max_interval" flbname:"retry_max_interval" flbdefaultvalue:"30s" flbdescription:"Maximum retry interval"`
	RetryMaxElapsedTime  time.Duration `mapstructure:"retry_max_elapsed_time" flbname:"retry_max_elapsed_time" flbdefaultvalue:"1m0s" flbdescription:"Maximum total retry time"`

	// Throttle configuration fields
	ThrottleEnabled        bool `mapstructure:"throttle_enabled" flbname:"throttle_enabled" flbdefaultvalue:"false" flbdescription:"Enable request throttling"`
	ThrottleRequestsPerSec int  `mapstructure:"throttle_requests_per_sec" flbname:"throttle_requests_per_sec" flbdefaultvalue:"0" flbdescription:"Max requests per second (0=unlimited)"` // Maximum requests per second, 0 means no limit

	// SDK BatchProcessor configuration fields
	// When UseSDKBatchProcessor is true, uses OTEL SDK BatchProcessor instead of DQueBatchProcessor
	// SDK BatchProcessor is in-memory only (no disk persistence) but follows OTEL standards
	UseSDKBatchProcessor       bool          `mapstructure:"use_sdk_batch_processor" flbname:"use_sdk_batch_processor" flbdefaultvalue:"false" flbdescription:"Use OTEL SDK batch processor instead of DQue"`
	SDKBatchMaxQueueSize       int           `mapstructure:"sdk_batch_max_queue_size" flbname:"sdk_batch_max_queue_size" flbdefaultvalue:"2048" flbdescription:"SDK batch processor max queue size"`
	SDKBatchExportTimeout      time.Duration `mapstructure:"sdk_batch_export_timeout" flbname:"sdk_batch_export_timeout" flbdefaultvalue:"30s" flbdescription:"SDK batch export timeout"`
	SDKBatchExportInterval     time.Duration `mapstructure:"sdk_batch_export_interval" flbname:"sdk_batch_export_interval" flbdefaultvalue:"1s" flbdescription:"SDK batch export interval"`
	SDKBatchExportMaxBatchSize int           `mapstructure:"sdk_batch_export_max_batch_size" flbname:"sdk_batch_export_max_batch_size" flbdefaultvalue:"512" flbdescription:"SDK batch max export batch size"`

	// HTTPProxy is the proxy URL for HTTP transport
	HTTPProxy string `mapstructure:"http_proxy" flbname:"http_proxy" flbdefaultvalue:"" flbdescription:"OTLP HTTP proxy"`

	// HTTPPath and DeletedClientTimeExpiration are declared for schema completeness,
	// but have no processing behavior.
	HTTPPath                    string `mapstructure:"-" flbname:"http_path" flbdefaultvalue:"" flbdescription:"OTLP HTTP path override"`
	DeletedClientTimeExpiration string `mapstructure:"-" flbname:"deleted_client_time_expiration" flbdefaultvalue:"" flbdescription:"Time after which a deleted client is expired"`

	// TLS configuration fields
	TLSCertFile           string `mapstructure:"tls_cert_file" flbname:"tls_cert_file" flbdefaultvalue:"" flbdescription:"TLS client certificate file"`
	TLSKeyFile            string `mapstructure:"tls_key_file" flbname:"tls_key_file" flbdefaultvalue:"" flbdescription:"TLS client key file"`
	TLSCAFile             string `mapstructure:"tls_ca_file" flbname:"tls_ca_file" flbdefaultvalue:"" flbdescription:"TLS CA certificate file"`
	TLSServerName         string `mapstructure:"tls_server_name" flbname:"tls_server_name" flbdefaultvalue:"" flbdescription:"TLS server name override"`
	TLSInsecureSkipVerify bool   `mapstructure:"tls_insecure_skip_verify" flbname:"tls_insecure_skip_verify" flbdefaultvalue:"false" flbdescription:"Skip TLS certificate verification"`
	TLSMinVersion         string `mapstructure:"tls_min_version" flbname:"tls_min_version" flbdefaultvalue:"1.2" flbdescription:"Minimum TLS version"`
	TLSMaxVersion         string `mapstructure:"tls_max_version" flbname:"tls_max_version" flbdefaultvalue:"" flbdescription:"Maximum TLS version"`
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
