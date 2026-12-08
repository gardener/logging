// Copyright 2026 SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestConfigPopulation(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Config Population Suite")
}

func startContainerAndGetLogs(configExt string) (lines []string, output []byte, teardown func()) {
	GinkgoHelper()

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	buildDir := GinkgoT().TempDir()

	// .dockerignore excludes tests/, so both files must be physically
	// copied into the temp build directory.
	copyFile(pluginSoPath, filepath.Join(buildDir, "output_plugin.so"))
	copyFile("testdata/config."+configExt, filepath.Join(buildDir, "config"))

	var df bytes.Buffer
	Expect(template.Must(template.ParseFiles("testdata/Dockerfile")).Execute(&df, struct{ ConfigExt string }{configExt})).To(Succeed())
	Expect(os.WriteFile(filepath.Join(buildDir, "Dockerfile"), df.Bytes(), 0o600)).To(Succeed())

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		Context:    buildDir,
		Dockerfile: "Dockerfile",
		KeepImage:  false,
		WaitingFor: wait.ForExit().WithExitTimeout(60 * time.Second),
		Started:    true,
	})
	Expect(container).NotTo(BeNil())
	Expect(err).NotTo(HaveOccurred())
	teardown = func() { _ = container.Terminate(context.Background()) }

	logs, err := container.Logs(ctx)
	Expect(err).NotTo(HaveOccurred())
	output, err = io.ReadAll(logs)
	Expect(err).NotTo(HaveOccurred())
	lines = strings.Split(string(output), "\n")
	_, _ = GinkgoWriter.Write(output)
	AddReportEntry("container logs", string(output))

	return lines, output, teardown
}
