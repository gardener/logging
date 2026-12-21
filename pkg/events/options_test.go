// Copyright 2026 SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

package events_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/pflag"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gardener/logging/v1/cmd/event-logger/app"
	"github.com/gardener/logging/v1/pkg/events"
)

var _ = Describe("Event logger namespace options", func() {
	var (
		flags   *pflag.FlagSet
		options *app.Options
	)

	BeforeEach(func() {
		flags = pflag.NewFlagSet("test", pflag.ContinueOnError)
		options = app.NewOptions()
		options.AddFlags(flags)
	})

	DescribeTable("configuring event namespaces",
		func(args, seedNamespaces, shootNamespaces []string) {
			Expect(flags.Parse(args)).To(Succeed())
			Expect(options.Validate()).To(Succeed())

			config := &events.GardenerEventWatcherConfig{}
			Expect(options.ApplyTo(config)).To(Succeed())
			Expect(config.SeedEventWatcherConfig.Namespaces).To(Equal(seedNamespaces))
			Expect(config.ShootEventWatcherConfig.Namespaces).To(Equal(shootNamespaces))
		},
		Entry("uses the Seed and Shoot defaults",
			[]string(nil), []string{"kube-system"}, []string{"kube-system", "default"}),
		Entry("accepts a standalone wildcard for both watchers",
			[]string{"--seed-event-namespaces=*", "--shoot-event-namespaces=*"},
			[]string{metav1.NamespaceAll}, []string{metav1.NamespaceAll}),
		Entry("keeps explicit lists scoped to each watcher",
			[]string{"--seed-event-namespaces=kube-system,seed-tenant", "--shoot-event-namespaces=default,shoot-tenant"},
			[]string{"kube-system", "seed-tenant"}, []string{"default", "shoot-tenant"}),
	)

	DescribeTable("rejects invalid namespace selectors",
		func(flag string) {
			Expect(flags.Parse([]string{flag})).To(Succeed())
			Expect(options.Validate()).To(HaveOccurred())
		},
		Entry("a wildcard before a name", "--shoot-event-namespaces=*,kube-system"),
		Entry("a wildcard after a name", "--seed-event-namespaces=kube-system,*"),
		Entry("multiple wildcards", "--shoot-event-namespaces=*,*"),
		Entry("an invalid namespace name", "--seed-event-namespaces=Invalid_Namespace"),
	)
})
