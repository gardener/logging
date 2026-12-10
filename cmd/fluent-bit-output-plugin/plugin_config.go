// Copyright 2025 SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"reflect"
	"unsafe"

	"github.com/fluent/fluent-bit-go/output"

	"github.com/gardener/logging/v1/pkg/app"
)

func configToStringMap(ctx unsafe.Pointer) map[string]string {
	m := make(map[string]string, len(app.Inst().ConfigSchema))
	for _, entry := range app.Inst().ConfigSchema {
		if v := output.FLBPluginConfigKey(ctx, entry.Name); v != "" {
			m[entry.Name] = v
		}
	}

	return m
}

// dumpConfiguration logs the complete plugin configuration, one line per field.
func dumpConfiguration(cfg reflect.Value) {
	app.Inst().Logger.Info("[flb-go] =====   Plugin Config Start   =====")
	for _, bucket := range cfg.Fields() {
		for field, fval := range bucket.Fields() {
			if field.Type.Kind() == reflect.Pointer {
				if !fval.IsNil() {
					app.Inst().Logger.Info("[flb-go]", field.Name, "configured")
				}

				continue
			}

			app.Inst().Logger.Info("[flb-go]", field.Name, fmt.Sprintf("%+v", fval.Interface()))
		}
	}
	app.Inst().Logger.Info("[flb-go] =====   Plugin Config End   =====")
}

// dumpSchema logs the registered plugin config schema.
func dumpSchema() {
	app.Inst().Logger.Info("[flb-go] =====   Plugin Schema Start   =====")
	for _, entry := range app.Inst().ConfigSchema {
		// Convert Fluent Bit configuration type constants into human-readable strings.
		var strEntryType string
		switch entry.Type {
		case output.FLB_CONFIG_MAP_BOOL:
			strEntryType = "bool"
		case output.FLB_CONFIG_MAP_INT:
			strEntryType = "int"
		default:
			strEntryType = "str"
		}
		app.Inst().Logger.Info("[flb-go]", entry.Name, strEntryType+"|"+entry.DefValue)
	}
	app.Inst().Logger.Info("[flb-go] =====   Plugin Schema End   =====")
}
