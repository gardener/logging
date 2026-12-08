// Copyright 2025 SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

package config

// PluginConfig holds configuration for the plugin
type PluginConfig struct {
	SeedType           string                       `mapstructure:"seed_type" flbname:"seed_type" flbdefaultvalue:"noop" flbdescription:"Seed client type"`
	ShootType          string                       `mapstructure:"shoot_type" flbname:"shoot_type" flbdefaultvalue:"noop" flbdescription:"Shoot client type"`
	LogLevel           string                       `mapstructure:"log_level" flbname:"log_level" flbdefaultvalue:"info" flbdescription:"Log level"`
	Pprof              bool                         `mapstructure:"pprof" flbname:"pprof" flbdefaultvalue:"false" flbdescription:"Enable pprof"`
	KubernetesMetadata KubernetesMetadataExtraction `mapstructure:",squash"`
	HostnameValue      string                       `mapstructure:"hostname_value" flbname:"hostname_value" flbdefaultvalue:"" flbdescription:"Hostname value"`
	Origin             string                       `mapstructure:"origin" flbname:"origin" flbdefaultvalue:"" flbdescription:"Origin label"`
}

// KubernetesMetadataExtraction holds kubernetes metadata extraction configuration
type KubernetesMetadataExtraction struct {
	FallbackToTagWhenMetadataIsMissing bool   `mapstructure:"fallback_to_tag_when_metadata_is_missing" flbname:"fallback_to_tag_when_metadata_is_missing" flbdefaultvalue:"false" flbdescription:"Fallback to tag when k8s metadata is missing"`
	DropLogEntryWithoutK8sMetadata     bool   `mapstructure:"drop_log_entry_without_k8s_metadata" flbname:"drop_log_entry_without_k8s_metadata" flbdefaultvalue:"false" flbdescription:"Drop log entries without k8s metadata"`
	TagKey                             string `mapstructure:"tag_key" flbname:"tag_key" flbdefaultvalue:"tag" flbdescription:"Tag key name"`
	TagPrefix                          string `mapstructure:"tag_prefix" flbname:"tag_prefix" flbdefaultvalue:"kubernetes\\.var\\.log\\.containers" flbdescription:"Tag prefix"`
	TagExpression                      string `mapstructure:"tag_expression" flbname:"tag_expression" flbdefaultvalue:"\\.([^_]+)_([^_]+)_(.+)-([a-z0-9]{64})\\.log$" flbdescription:"Tag regex expression"`
}
