// Copyright 2025 SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0
package config

import (
	"crypto/tls"
	"time"
)

// DQueConfig contains the dqueue settings
type DQueConfig struct {
	DQueDir         string `mapstructure:"dque_dir"`
	DQueSegmentSize int    `mapstructure:"dque_segment_size"`
	DQueSync        bool   `mapstructure:"-"` // Handled specially in postProcessConfig
	DQueName        string `mapstructure:"dque_name"`
}

// DefaultDQueConfig holds dque configurations for the buffer
var DefaultDQueConfig = DQueConfig{
	DQueDir:         "/tmp/flb-storage",
	DQueSegmentSize: 500,
	DQueSync:        false,
	DQueName:        "dque",
}

// OTLPConfig holds configuration for otlp endpoint
type OTLPConfig struct {
	Endpoint        string            `mapstructure:"endpoint"`
	EndpointURL     string            `mapstructure:"endpoint_url"`
	EndpointURLPath string            `mapstructure:"endpoint_url_path"`
	Insecure        bool              `mapstructure:"insecure"`
	Compression     int               `mapstructure:"compression"`
	Timeout         time.Duration     `mapstructure:"timeout"`
	Headers         map[string]string `mapstructure:"-"` // Handled manually in processOTLPConfig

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

	// RetryConfig - processed from the above fields
	RetryConfig *RetryConfig `mapstructure:"-"`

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

	// TLS configuration - processed from the above fields
	TLSConfig *tls.Config `mapstructure:"-"`
}

// DefaultOTLPConfig holds the default configuration for OTLP
var DefaultOTLPConfig = OTLPConfig{
	Endpoint:               "localhost:4317",
	EndpointURL:            "",
	EndpointURLPath:        "/v1/logs",
	Insecure:               false,
	Compression:            0, // No compression by default
	Timeout:                30 * time.Second,
	Headers:                make(map[string]string),
	RetryEnabled:           true,
	RetryInitialInterval:   5 * time.Second,
	RetryMaxInterval:       30 * time.Second,
	RetryMaxElapsedTime:    1 * time.Minute,
	RetryConfig:            nil, // Will be built from other fields
	ThrottleEnabled:        false,
	ThrottleRequestsPerSec: 0, // No throttling by default
	TLSCertFile:            "",
	TLSKeyFile:             "",
	TLSCAFile:              "",
	TLSServerName:          "",
	TLSInsecureSkipVerify:  false,
	TLSMinVersion:          "1.2", // TLS 1.2 as default minimum
	TLSMaxVersion:          "",    // Use Go's default maximum
	TLSConfig:              nil,   // Will be built from other fields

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
