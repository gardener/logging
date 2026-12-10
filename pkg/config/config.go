// Copyright 2025 SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"fmt"
	"time"

	"github.com/go-viper/mapstructure/v2"

	"github.com/gardener/logging/v1/pkg/types"
)

const (
	// DefaultKubernetesMetadataTagExpression for extracting the kubernetes metadata from tag
	DefaultKubernetesMetadataTagExpression = "\\.([^_]+)_([^_]+)_(.+)-([a-z0-9]{64})\\.log$"

	// DefaultKubernetesMetadataTagKey represents the key for the tag in the entry
	DefaultKubernetesMetadataTagKey = "tag"

	// DefaultKubernetesMetadataTagPrefix represents the prefix of the entry's tag
	DefaultKubernetesMetadataTagPrefix = "kubernetes\\.var\\.log\\.containers"

	// MaxJSONSize parsing size limits
	MaxJSONSize = 1 * 1024 * 1024 // 1MB limit for JSON parsing operations
)

// Config holds the needed properties of the vali output plugin
type Config struct {
	ControllerConfig ControllerConfig `mapstructure:",squash"`
	PluginConfig     PluginConfig     `mapstructure:",squash"`
	OTLPConfig       OTLPConfig       `mapstructure:",squash"`
}

// ParseConfig parses a configuration from a map of string interfaces
func ParseConfig(configMap map[string]any) (*Config, error) {
	config, err := defaultConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to create default config: %w", err)
	}

	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		DecodeHook: mapstructure.ComposeDecodeHookFunc(
			mapstructure.StringToTimeDurationHookFunc(),
			mapstructure.StringToSliceHookFunc(","),
			mapstructure.StringToBoolHookFunc(),
			mapstructure.StringToIntHookFunc(),
		),
		WeaklyTypedInput:     true,
		Result:               config,
		TagName:              "mapstructure",
		IgnoreUntaggedFields: false,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create mapstructure decoder: %w", err)
	}

	if err = decoder.Decode(configMap); err != nil {
		return nil, fmt.Errorf("failed to decode configuration: %w", err)
	}

	if err = postProcessConfig(config, configMap); err != nil {
		return nil, fmt.Errorf("failed to post-process config: %w", err)
	}

	return config, nil
}

// ParseConfigFromStringMap parses a configuration from a string-to-string map
func ParseConfigFromStringMap(configMap map[string]string) (*Config, error) {
	interfaceMap := make(map[string]any)
	for k, v := range configMap {
		interfaceMap[k] = v
	}

	return ParseConfig(interfaceMap)
}

// postProcessConfig validates the raw configuration values that back derived
// artifacts. The artifacts themselves (retry config, TLS config, parsed headers,
// parsed dynamic host path, dque sync mode) are produced on demand by methods on
// the config structs; here we only run their validation so a bad config is rejected
// at parse time (fail-fast) rather than when a client is later constructed.
func postProcessConfig(config *Config, configMap map[string]any) error {
	processors := []func(*Config, map[string]any) error{
		processClientTypes,
		validateDynamicHostPath,
		validateQueueSync,
		validateHeaders,
		validateCompression,
		validateRetryConfig,
		validateTLSConfig,
	}

	for _, processor := range processors {
		if err := processor(config, configMap); err != nil {
			return err
		}
	}

	return nil
}

func processClientTypes(config *Config, configMap map[string]any) error {
	if seedType, ok := configMap["seed_type"].(string); ok && seedType != "" {
		t := types.ClientTypeFromString(seedType)
		if t == types.Unknown {
			return fmt.Errorf("invalid SeedType: %s", seedType)
		}
		config.PluginConfig.SeedType = t.String()
	}

	if shootType, ok := configMap["shoot_type"].(string); ok && shootType != "" {
		t := types.ClientTypeFromString(shootType)
		if t == types.Unknown {
			return fmt.Errorf("invalid ShootType: %s", shootType)
		}
		config.PluginConfig.ShootType = t.String()
	}

	return nil
}

func validateDynamicHostPath(config *Config, _ map[string]any) error {
	_, err := config.ControllerConfig.ParseDynamicHostPath()

	return err
}

func validateQueueSync(config *Config, _ map[string]any) error {
	return config.OTLPConfig.DQueConfig.ValidateDQueSync()
}

func validateHeaders(config *Config, _ map[string]any) error {
	_, err := config.OTLPConfig.ParseHeaders()

	return err
}

func validateCompression(config *Config, _ map[string]any) error {
	if config.OTLPConfig.Compression < 0 || config.OTLPConfig.Compression > 2 {
		return fmt.Errorf("invalid Compression value %d: must be between 0 and 2", config.OTLPConfig.Compression)
	}

	return nil
}

func validateRetryConfig(config *Config, _ map[string]any) error {
	_, err := config.OTLPConfig.BuildRetryConfig()

	return err
}

func validateTLSConfig(config *Config, _ map[string]any) error {
	_, err := config.OTLPConfig.BuildTLSConfig()

	return err
}

func defaultConfig() (*Config, error) {
	config := &Config{
		ControllerConfig: ControllerConfig{
			ShootControllerClientConfig: ShootControllerClientConfig,
			SeedControllerClientConfig:  SeedControllerClientConfig,
			ControllerSyncTimeout:       60 * time.Second,
			DynamicHostRegex:            ".*",
		},
		PluginConfig: PluginConfig{
			SeedType:  types.NOOP.String(),
			ShootType: types.NOOP.String(),
			LogLevel:  "info",
			Pprof:     false,

			KubernetesMetadata: KubernetesMetadataExtraction{
				TagKey:        DefaultKubernetesMetadataTagKey,
				TagPrefix:     DefaultKubernetesMetadataTagPrefix,
				TagExpression: DefaultKubernetesMetadataTagExpression,
			},
		},
		OTLPConfig: DefaultOTLPConfig,
	}

	return config, nil
}
