package e2e

import (
	"context"
	"fmt"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/e2e-framework/pkg/envconf"
	"sigs.k8s.io/e2e-framework/pkg/features"
)

func TestEventLogger(t *testing.T) {
	eventName := "test-event-logger"
	eventMessage := "Test event for e2e event-logger validation in namespace "
	eventNamespaces := []string{namespace, metav1.NamespaceDefault}

	feature := features.New("event-logger/basic").
		WithLabel("type", "event-logger").
		Setup(func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			// Create event-logger service account and RBAC
			if err := createEventLoggerServiceAccount(ctx, cfg, namespace); err != nil {
				t.Fatalf("failed to create event-logger ServiceAccount: %v", err)
			}

			// Create event-logger deployment
			if err := createEventLoggerDeployment(ctx, cfg, namespace); err != nil {
				t.Fatalf("failed to create event-logger Deployment: %v", err)
			}

			// Wait for event-logger to be ready
			if err := waitForDeploymentReady(ctx, cfg, namespace, "event-logger"); err != nil {
				t.Fatalf("event-logger Deployment is not ready: %v", err)
			}

			for _, eventNamespace := range eventNamespaces {
				event := &corev1.Event{
					Name:      eventName,
					Namespace: eventNamespace,
					InvolvedObject: corev1.ObjectReference{
						Kind:      "Namespace",
						Name:      eventNamespace,
						Namespace: eventNamespace,
					},
					Reason:  "TestEvent",
					Message: eventMessage + eventNamespace,
					Type:    corev1.EventTypeNormal,
					Source: corev1.EventSource{
						Component: "e2e-test",
					},
					FirstTimestamp: metav1.Now(),
					LastTimestamp:  metav1.Now(),
					Count:          1,
				}

				if err := cfg.Client().Resources(eventNamespace).Create(ctx, event); err != nil {
					t.Fatalf("failed to create event in namespace %s: %v", eventNamespace, err)
				}

				t.Logf("Created test event %s in namespace %s", eventName, eventNamespace)
			}

			return ctx
		})

	for _, eventNamespace := range eventNamespaces {
		feature.Assess("event from "+eventNamespace+" in victoria-logs", func(ctx context.Context, t *testing.T, cfg *envconf.Config) context.Context {
			// Query victoria-logs for the test event
			query := fmt.Sprintf(`k8s.namespace.name:="%s" k8s.container.name:="event-logger" "%s" | count()`, namespace, eventMessage+eventNamespace)

			// Retry query for up to 60 seconds
			timeout := time.After(60 * time.Second)
			ticker := time.NewTicker(2 * time.Second)
			defer ticker.Stop()

			for {
				select {
				case <-timeout:
					t.Fatalf("timeout waiting for event from %s to appear in victoria-logs", eventNamespace)
				case <-ticker.C:
					response, err := queryCurl(ctx, cfg, namespace, query)
					if err != nil {
						t.Logf("query failed: %v, retrying...", err)

						continue
					}

					count, err := parseQueryResponse(response)
					if err != nil {
						t.Logf("failed to parse response: %v, retrying...", err)

						continue
					}

					if count > 0 {
						t.Logf("Successfully found %d event(s) in victoria-logs", count)

						return ctx
					}

					t.Logf("Event not found yet in victoria-logs, count=%d, retrying...", count)
				}
			}
		})
	}

	testenv.Test(t, feature.Feature())
}

// createEventLoggerServiceAccount creates a ServiceAccount and RBAC for event-logger
func createEventLoggerServiceAccount(ctx context.Context, cfg *envconf.Config, namespace string) error {
	serviceAccount := &corev1.ServiceAccount{
		Name:      "event-logger",
		Namespace: namespace,
	}

	if err := cfg.Client().Resources(namespace).Create(ctx, serviceAccount); err != nil {
		return fmt.Errorf("failed to create ServiceAccount: %w", err)
	}

	clusterRole := &rbacv1.ClusterRole{
		Name: "event-logger-read",
		Rules: []rbacv1.PolicyRule{
			{
				APIGroups: []string{""},
				Resources: []string{"events"},
				Verbs:     []string{"get", "list", "watch"},
			},
		},
	}

	if err := cfg.Client().Resources().Create(ctx, clusterRole); err != nil {
		return fmt.Errorf("failed to create ClusterRole: %w", err)
	}

	clusterRoleBinding := &rbacv1.ClusterRoleBinding{
		Name: "event-logger-read",
		RoleRef: rbacv1.RoleRef{
			APIGroup: "rbac.authorization.k8s.io",
			Kind:     "ClusterRole",
			Name:     "event-logger-read",
		},
		Subjects: []rbacv1.Subject{
			{
				Kind:      "ServiceAccount",
				Name:      "event-logger",
				Namespace: namespace,
			},
		},
	}

	if err := cfg.Client().Resources().Create(ctx, clusterRoleBinding); err != nil {
		return fmt.Errorf("failed to create ClusterRoleBinding: %w", err)
	}

	return nil
}

// createEventLoggerDeployment creates an event-logger deployment
func createEventLoggerDeployment(ctx context.Context, cfg *envconf.Config, namespace string) error {
	replicas := int32(1)
	deployment := &appsv1.Deployment{
		Name:      "event-logger",
		Namespace: namespace,
		Labels: map[string]string{
			"app": "event-logger",
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app": "event-logger",
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"app": "event-logger",
					},
				},
				Spec: corev1.PodSpec{
					ServiceAccountName: "event-logger",
					Containers: []corev1.Container{
						{
							Name:            "event-logger",
							Image:           eventLoggerImage,
							ImagePullPolicy: corev1.PullNever,
							Args: []string{
								"--seed-event-namespaces=*",
							},
							Resources: corev1.ResourceRequirements{
								Limits: corev1.ResourceList{
									corev1.ResourceMemory: resource.MustParse("128Mi"),
								},
								Requests: corev1.ResourceList{
									corev1.ResourceMemory: resource.MustParse("64Mi"),
									corev1.ResourceCPU:    resource.MustParse("100m"),
								},
							},
						},
					},
				},
			},
		},
	}

	r := cfg.Client().Resources(namespace)
	if err := r.Create(ctx, deployment); err != nil {
		return fmt.Errorf("failed to create event-logger Deployment: %w", err)
	}

	return nil
}
