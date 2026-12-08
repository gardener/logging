// Copyright 2025 SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"encoding/json"
	"fmt"
	"time"
)

// ControllerConfig hold the configuration fot the Vali client controller
type ControllerConfig struct {
	ControllerSyncTimeout time.Duration `mapstructure:"controller_sync_timeout" flbname:"controller_sync_timeout" flbdefaultvalue:"1m0s" flbdescription:"Controller sync timeout"`
	// DynamicHostPath is the raw JSON object string describing where to extract the
	// dynamic host from a record. Use ParseDynamicHostPath to get the parsed map.
	DynamicHostPath  string `mapstructure:"dynamic_host_path" flbname:"dynamic_host_path" flbdefaultvalue:"" flbdescription:"Dynamic host path JSON"`
	DynamicHostRegex string `mapstructure:"dynamic_host_regex" flbname:"dynamic_host_regex" flbdefaultvalue:".*" flbdescription:"Dynamic host regex"`
	// DynamicHostPrefix is the prefix of the dynamic host endpoint
	DynamicHostPrefix string `mapstructure:"dynamic_host_prefix" flbname:"dynamic_host_prefix" flbdefaultvalue:"" flbdescription:"Dynamic host prefix"`
	// DynamicHostSuffix is the suffix of the dynamic host endpoint
	DynamicHostSuffix string `mapstructure:"dynamic_host_suffix" flbname:"dynamic_host_suffix" flbdefaultvalue:"" flbdescription:"Dynamic host suffix"`
	// ShootControllerClientConfig configure to whether to send or not the log to the shoot backend for a particular shoot state.
	ShootControllerClientConfig ShootControllerClientConfiguration `mapstructure:",squash"`
	// SeedControllerClientConfig configure to whether to send or not the log to the seed backend for a particular shoot state.
	SeedControllerClientConfig SeedControllerClientConfiguration `mapstructure:",squash"`

	// WatchOpenTelemetryCollector enables watching OpenTelemetryCollector resources instead of Cluster resources.
	// When enabled, the controller creates dynamic clients based on OpenTelemetryCollector resources
	// instead of Gardener Cluster resources. This is mutually exclusive with Cluster watching.
	// Default: false (Cluster mode)
	WatchOpenTelemetryCollector bool `mapstructure:"watch_open_telemetry_collector" flbname:"watch_open_telemetry_collector" flbdefaultvalue:"false" flbdescription:"Watch OpenTelemetryCollector resources instead of Cluster resources"`
	// OpenTelemetryCollectorLabelSelector is a label selector to filter OpenTelemetryCollector resources.
	// Only collectors matching this selector will be considered for dynamic client creation.
	// Example: "app.kubernetes.io/managed-by=gardener"
	OpenTelemetryCollectorLabelSelector string `mapstructure:"open_telemetry_collector_label_selector" flbname:"open_telemetry_collector_label_selector" flbdefaultvalue:"" flbdescription:"Label selector for OpenTelemetryCollector resources"`
	// OpenTelemetryCollectorNamespaceLabelSelector is a label selector to filter namespaces.
	// Only OpenTelemetryCollector resources in namespaces matching this selector will be considered.
	// Additionally, the namespace name must match DynamicHostRegex.
	// When empty, all namespaces are considered (no filtering).
	OpenTelemetryCollectorNamespaceLabelSelector string `mapstructure:"open_telemetry_collector_namespace_label_selector" flbname:"open_telemetry_collector_namespace_label_selector" flbdefaultvalue:"" flbdescription:"Namespace label selector for OpenTelemetryCollector resources"`
}

// ParseDynamicHostPath parses the raw DynamicHostPath JSON object string into a map.
// It returns (nil, nil) when DynamicHostPath is empty.
func (c ControllerConfig) ParseDynamicHostPath() (map[string]any, error) {
	if c.DynamicHostPath == "" {
		return nil, nil
	}

	if len(c.DynamicHostPath) > MaxJSONSize {
		return nil, fmt.Errorf("DynamicHostPath JSON exceeds maximum size of %d bytes", MaxJSONSize)
	}

	var parsedMap map[string]any
	if err := json.Unmarshal([]byte(c.DynamicHostPath), &parsedMap); err != nil {
		return nil, fmt.Errorf("failed to parse DynamicHostPath JSON: %w", err)
	}

	return parsedMap, nil
}

// ShootControllerClientConfiguration contains flags which
// mutes/unmutes Shoot's Vali for a given Shoot state.
type ShootControllerClientConfiguration struct {
	SendLogsWhenIsInCreationState    bool `mapstructure:"send_logs_to_shoot_when_is_in_creation_state" flbname:"send_logs_to_shoot_when_is_in_creation_state" flbdefaultvalue:"true" flbdescription:"Send logs to shoot in creation state"`
	SendLogsWhenIsInReadyState       bool `mapstructure:"send_logs_to_shoot_when_is_in_ready_state" flbname:"send_logs_to_shoot_when_is_in_ready_state" flbdefaultvalue:"true" flbdescription:"Send logs to shoot in ready state"`
	SendLogsWhenIsInHibernatingState bool `mapstructure:"send_logs_to_shoot_when_is_in_hibernating_state" flbname:"send_logs_to_shoot_when_is_in_hibernating_state" flbdefaultvalue:"false" flbdescription:"Send logs to shoot in hibernating state"`
	SendLogsWhenIsInHibernatedState  bool `mapstructure:"send_logs_to_shoot_when_is_in_hibernated_state" flbname:"send_logs_to_shoot_when_is_in_hibernated_state" flbdefaultvalue:"false" flbdescription:"Send logs to shoot in hibernated state"`
	SendLogsWhenIsInWakingState      bool `mapstructure:"send_logs_to_shoot_when_is_in_waking_state" flbname:"send_logs_to_shoot_when_is_in_waking_state" flbdefaultvalue:"true" flbdescription:"Send logs to shoot in waking state"`
	SendLogsWhenIsInDeletionState    bool `mapstructure:"send_logs_to_shoot_when_is_in_deletion_state" flbname:"send_logs_to_shoot_when_is_in_deletion_state" flbdefaultvalue:"true" flbdescription:"Send logs to shoot in deletion state"`
	SendLogsWhenIsInDeletedState     bool `mapstructure:"send_logs_to_shoot_when_is_in_deleted_state" flbname:"send_logs_to_shoot_when_is_in_deleted_state" flbdefaultvalue:"true" flbdescription:"Send logs to shoot in deleted state"`
	SendLogsWhenIsInRestoreState     bool `mapstructure:"send_logs_to_shoot_when_is_in_restore_state" flbname:"send_logs_to_shoot_when_is_in_restore_state" flbdefaultvalue:"true" flbdescription:"Send logs to shoot in restore state"`
	SendLogsWhenIsInMigrationState   bool `mapstructure:"send_logs_to_shoot_when_is_in_migration_state" flbname:"send_logs_to_shoot_when_is_in_migration_state" flbdefaultvalue:"true" flbdescription:"Send logs to shoot in migration state"`
}

// SeedControllerClientConfiguration contains flags which
// mutes/unmutes Seed's Vali for a given Shoot state.
type SeedControllerClientConfiguration struct {
	SendLogsWhenIsInCreationState    bool `mapstructure:"send_logs_to_seed_when_shoot_is_in_creation_state" flbname:"send_logs_to_seed_when_shoot_is_in_creation_state" flbdefaultvalue:"true" flbdescription:"Send logs to seed when shoot is in creation state"`
	SendLogsWhenIsInReadyState       bool `mapstructure:"send_logs_to_seed_when_shoot_is_in_ready_state" flbname:"send_logs_to_seed_when_shoot_is_in_ready_state" flbdefaultvalue:"false" flbdescription:"Send logs to seed when shoot is in ready state"`
	SendLogsWhenIsInHibernatingState bool `mapstructure:"send_logs_to_seed_when_shoot_is_in_hibernating_state" flbname:"send_logs_to_seed_when_shoot_is_in_hibernating_state" flbdefaultvalue:"false" flbdescription:"Send logs to seed when shoot is in hibernating state"`
	SendLogsWhenIsInHibernatedState  bool `mapstructure:"send_logs_to_seed_when_shoot_is_in_hibernated_state" flbname:"send_logs_to_seed_when_shoot_is_in_hibernated_state" flbdefaultvalue:"false" flbdescription:"Send logs to seed when shoot is in hibernated state"`
	SendLogsWhenIsInWakingState      bool `mapstructure:"send_logs_to_seed_when_shoot_is_in_waking_state" flbname:"send_logs_to_seed_when_shoot_is_in_waking_state" flbdefaultvalue:"false" flbdescription:"Send logs to seed when shoot is in waking state"`
	SendLogsWhenIsInDeletionState    bool `mapstructure:"send_logs_to_seed_when_shoot_is_in_deletion_state" flbname:"send_logs_to_seed_when_shoot_is_in_deletion_state" flbdefaultvalue:"true" flbdescription:"Send logs to seed when shoot is in deletion state"`
	SendLogsWhenIsInDeletedState     bool `mapstructure:"send_logs_to_seed_when_shoot_is_in_deleted_state" flbname:"send_logs_to_seed_when_shoot_is_in_deleted_state" flbdefaultvalue:"true" flbdescription:"Send logs to seed when shoot is in deleted state"`
	SendLogsWhenIsInRestoreState     bool `mapstructure:"send_logs_to_seed_when_shoot_is_in_restore_state" flbname:"send_logs_to_seed_when_shoot_is_in_restore_state" flbdefaultvalue:"true" flbdescription:"Send logs to seed when shoot is in restore state"`
	SendLogsWhenIsInMigrationState   bool `mapstructure:"send_logs_to_seed_when_shoot_is_in_migration_state" flbname:"send_logs_to_seed_when_shoot_is_in_migration_state" flbdefaultvalue:"true" flbdescription:"Send logs to seed when shoot is in migration state"`
}

// SeedControllerClientConfig is the default controller client configuration
var SeedControllerClientConfig = SeedControllerClientConfiguration{
	SendLogsWhenIsInCreationState:    true,
	SendLogsWhenIsInReadyState:       false,
	SendLogsWhenIsInHibernatingState: false,
	SendLogsWhenIsInHibernatedState:  false,
	SendLogsWhenIsInWakingState:      false,
	SendLogsWhenIsInDeletionState:    true,
	SendLogsWhenIsInDeletedState:     true,
	SendLogsWhenIsInRestoreState:     true,
	SendLogsWhenIsInMigrationState:   true,
}

// ShootControllerClientConfig is the main controller client configuration
var ShootControllerClientConfig = ShootControllerClientConfiguration{
	SendLogsWhenIsInCreationState:    true,
	SendLogsWhenIsInReadyState:       true,
	SendLogsWhenIsInHibernatingState: false,
	SendLogsWhenIsInHibernatedState:  false,
	SendLogsWhenIsInWakingState:      true,
	SendLogsWhenIsInDeletionState:    true,
	SendLogsWhenIsInDeletedState:     true,
	SendLogsWhenIsInRestoreState:     true,
	SendLogsWhenIsInMigrationState:   true,
}
