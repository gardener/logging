// Copyright 2026 SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var expectedSchema = [][3]string{
	// ControllerConfig
	{"controller_sync_timeout", "str", "1m0s"},
	{"dynamic_host_path", "str", ""},
	{"dynamic_host_regex", "str", ".*"},
	{"dynamic_host_prefix", "str", ""},
	{"dynamic_host_suffix", "str", ""},
	{"send_logs_to_shoot_when_is_in_creation_state", "bool", "true"},
	{"send_logs_to_shoot_when_is_in_ready_state", "bool", "true"},
	{"send_logs_to_shoot_when_is_in_hibernating_state", "bool", "false"},
	{"send_logs_to_shoot_when_is_in_hibernated_state", "bool", "false"},
	{"send_logs_to_shoot_when_is_in_waking_state", "bool", "true"},
	{"send_logs_to_shoot_when_is_in_deletion_state", "bool", "true"},
	{"send_logs_to_shoot_when_is_in_deleted_state", "bool", "true"},
	{"send_logs_to_shoot_when_is_in_restore_state", "bool", "true"},
	{"send_logs_to_shoot_when_is_in_migration_state", "bool", "true"},
	{"send_logs_to_seed_when_shoot_is_in_creation_state", "bool", "true"},
	{"send_logs_to_seed_when_shoot_is_in_ready_state", "bool", "false"},
	{"send_logs_to_seed_when_shoot_is_in_hibernating_state", "bool", "false"},
	{"send_logs_to_seed_when_shoot_is_in_hibernated_state", "bool", "false"},
	{"send_logs_to_seed_when_shoot_is_in_waking_state", "bool", "false"},
	{"send_logs_to_seed_when_shoot_is_in_deletion_state", "bool", "true"},
	{"send_logs_to_seed_when_shoot_is_in_deleted_state", "bool", "true"},
	{"send_logs_to_seed_when_shoot_is_in_restore_state", "bool", "true"},
	{"send_logs_to_seed_when_shoot_is_in_migration_state", "bool", "true"},
	{"watch_open_telemetry_collector", "bool", "false"},
	{"open_telemetry_collector_label_selector", "str", ""},
	{"open_telemetry_collector_namespace_label_selector", "str", ""},
	// PluginConfig
	{"seed_type", "str", "noop"},
	{"shoot_type", "str", "noop"},
	{"log_level", "str", "info"},
	{"pprof", "bool", "false"},
	{"fallback_to_tag_when_metadata_is_missing", "bool", "false"},
	{"drop_log_entry_without_k8s_metadata", "bool", "false"},
	{"tag_key", "str", "tag"},
	{"tag_prefix", "str", "kubernetes\\.var\\.log\\.containers"},
	{"tag_expression", "str", "\\.([^_]+)_([^_]+)_(.+)-([a-z0-9]{64})\\.log$"},
	{"hostname_value", "str", ""},
	{"origin", "str", ""},
	// OTLPConfig
	{"endpoint", "str", "localhost:4317"},
	{"endpoint_url", "str", ""},
	{"endpoint_url_path", "str", "/v1/logs"},
	{"insecure", "bool", "false"},
	{"compression", "int", "0"},
	{"timeout", "str", "30s"},
	{"headers", "str", ""},
	{"dque_dir", "str", "/tmp/flb-storage"},
	{"dque_segment_size", "int", "500"},
	{"dque_sync", "str", "normal"},
	{"dque_name", "str", "dque"},
	{"dque_batch_processor_max_queue_size", "int", "512"},
	{"dque_batch_processor_max_batch_size", "int", "256"},
	{"dque_batch_processor_export_timeout", "str", "30s"},
	{"dque_batch_processor_export_interval", "str", "1s"},
	{"dque_batch_processor_export_buffer_size", "int", "10"},
	{"retry_enabled", "bool", "true"},
	{"retry_initial_interval", "str", "5s"},
	{"retry_max_interval", "str", "30s"},
	{"retry_max_elapsed_time", "str", "1m0s"},
	{"throttle_enabled", "bool", "false"},
	{"throttle_requests_per_sec", "int", "0"},
	{"use_sdk_batch_processor", "bool", "false"},
	{"sdk_batch_max_queue_size", "int", "2048"},
	{"sdk_batch_export_timeout", "str", "30s"},
	{"sdk_batch_export_interval", "str", "1s"},
	{"sdk_batch_export_max_batch_size", "int", "512"},
	{"http_proxy", "str", ""},
	{"http_path", "str", ""},
	{"deleted_client_time_expiration", "str", ""},
	{"tls_cert_file", "str", ""},
	{"tls_key_file", "str", ""},
	{"tls_ca_file", "str", ""},
	{"tls_server_name", "str", ""},
	{"tls_insecure_skip_verify", "bool", "false"},
	{"tls_min_version", "str", "1.2"},
	{"tls_max_version", "str", ""},
}

var _ = Describe("Config schema", func() {
	It("registers exactly the schema derived from config.Config", func() {
		lines, output, teardown := startContainerAndGetLogs("yaml")
		defer teardown()

		// Extract the dumped schema block.
		var schemaLines []string
		inSchema := false
		for _, line := range lines {
			if strings.Contains(line, "Plugin Schema Start") {
				inSchema = true

				continue
			}
			if strings.Contains(line, "Plugin Schema End") {
				break
			}
			if inSchema && line != "" {
				schemaLines = append(schemaLines, line)
			}
		}

		Expect(len(schemaLines)).
			To(
				Equal(len(expectedSchema)),
				"number of dumped schema entries (%d) does not match expectedSchema (%d) - a field may have been added to or removed from config.Config",
				len(schemaLines), len(expectedSchema),
			)

		// Each expected entry must appear, in the "<name>":"<type>|<default>"
		// form the plugin logs it.
		for _, entry := range expectedSchema {
			name, typ, def := entry[0], entry[1], entry[2]
			escapedDef := strings.ReplaceAll(def, `\`, `\\`)
			Expect(string(output)).
				To(
					ContainSubstring(fmt.Sprintf(`"%s":"%s|%s"`, name, typ, escapedDef)),
					"missing schema entry: name=%s type=%s default=%s", name, typ, escapedDef,
				)
		}
	})
})
