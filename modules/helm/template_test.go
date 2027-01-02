//go:build kubeall || helm
// +build kubeall helm

// NOTE: we have build tags to differentiate kubernetes tests from non-kubernetes tests, and further differentiate helm
// tests. This is done because minikube is heavy and can interfere with docker related tests in terratest. Similarly,
// helm can overload the minikube system and thus interfere with the other kubernetes tests. To avoid overloading the
// system, we run the kubernetes tests and helm tests separately from the others.

package helm_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"

	"github.com/gruntwork-io/terratest/modules/core/v2/logger"
	"github.com/gruntwork-io/terratest/modules/core/v2/random"
	"github.com/gruntwork-io/terratest/modules/helm/v2"
	"github.com/gruntwork-io/terratest/modules/k8s/v2"
)

// Test that we can render locally a remote chart (e.g bitnami/nginx)
func TestRemoteChartRender(t *testing.T) {
	const (
		remoteChartSource  = "https://charts.bitnami.com/bitnami"
		remoteChartName    = "nginx"
		remoteChartVersion = "13.2.24"
		registry           = "registry-1.docker.io"
	)

	t.Parallel()

	namespaceName := fmt.Sprintf(
		"%s-%s",
		strings.ToLower(t.Name()),
		strings.ToLower(random.UniqueID()),
	)

	releaseName := remoteChartName

	options := &helm.Options{
		SetValues: map[string]string{
			"image.repository": remoteChartName,
			"image.registry":   registry,
			"image.tag":        remoteChartVersion,
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", namespaceName),
		Logger:         logger.Discard,
		Version:        remoteChartVersion,
	}

	// Run RenderTemplate to render the template and capture the output. Note that we use the version without `E`, since
	// we want to assert that the template renders without any errors.
	output := helm.RenderRemoteTemplateContext(t, context.Background(), options, remoteChartSource, releaseName, []string{"templates/deployment.yaml"})

	// Now we use kubernetes/client-go library to render the template output into the Deployment struct. This will
	// ensure the Deployment resource is rendered correctly.
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)

	// Verify the namespace matches the expected supplied namespace.
	require.Equal(t, namespaceName, deployment.Namespace)

	// Finally, we verify the deployment pod template spec is set to the expected container image value
	expectedContainerImage := registry + "/" + remoteChartName + ":" + remoteChartVersion
	deploymentContainers := deployment.Spec.Template.Spec.Containers
	require.Len(t, deploymentContainers, 1)
	require.Equal(t, expectedContainerImage, deploymentContainers[0].Image)
}

// Test that we can dump all the manifest locally a remote chart (e.g bitnami/nginx)
// so that I can use them later to compare between two versions of the same chart for example
func TestRemoteChartRenderDump(t *testing.T) {
	t.Parallel()
	renderChartDump(t, "13.2.20", t.TempDir())
}

// Test that we can diff all the manifest to a local snapshot using a remote chart (e.g bitnami/nginx)
func TestRemoteChartRenderDiff(t *testing.T) {
	t.Parallel()

	initialSnapshot := t.TempDir()
	updatedSnapshot := t.TempDir()
	renderChartDump(t, "13.2.20", initialSnapshot)
	output := renderChartDump(t, "13.2.24", updatedSnapshot)

	options := &helm.Options{
		Logger:       logger.Default,
		SnapshotPath: initialSnapshot,
	}
	// diff in: spec.initContainers.preserve-logs-symlinks.imag, spec.containers.nginx.image, tls certificates
	require.Equal(t, 4, helm.DiffAgainstSnapshotContext(t, context.Background(), options, output, "nginx"))
}

// render chart dump and return the rendered output
func renderChartDump(t *testing.T, remoteChartVersion, snapshotDir string) string {
	t.Helper()

	const (
		remoteChartSource = "https://charts.bitnami.com/bitnami"
		remoteChartName   = "nginx"
		// need to set a fix name for the namespace, so it is not flag as a difference
		namespaceName = "dump-ns"
	)

	releaseName := remoteChartName

	options := &helm.Options{
		SetValues: map[string]string{
			"image.repository": remoteChartName,
			"image.registry":   "",
			"image.tag":        remoteChartVersion,
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", namespaceName),
		Logger:         logger.Discard,
		Version:        remoteChartVersion,
	}

	// Run RenderTemplate to render the template and capture the output. Note that we use the version without `E`, since
	// we want to assert that the template renders without any errors.
	output := helm.RenderRemoteTemplateContext(t, context.Background(), options, remoteChartSource, releaseName, []string{})

	// Now we use kubernetes/client-go library to render the template output into the Deployment struct. This will
	// ensure the Deployment resource is rendered correctly.
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)

	// Verify the namespace matches the expected supplied namespace.
	require.Equal(t, namespaceName, deployment.Namespace)

	// write chart manifest to a local filesystem directory
	options = &helm.Options{
		Logger:       logger.Default,
		SnapshotPath: snapshotDir,
	}
	helm.UpdateSnapshotContext(t, context.Background(), options, output, releaseName)

	return output
}

func TestUnmarshall(t *testing.T) {
	t.Parallel()

	t.Run("Single", func(t *testing.T) {
		t.Parallel()

		b, err := os.ReadFile("testdata/deployment.yaml")
		require.NoError(t, err)

		var deployment appsv1.Deployment
		helm.UnmarshalK8SYaml(t, string(b), &deployment)
		assert.Equal(t, "nginx-deployment", deployment.Name)
	})
	t.Run("EmptyDocument", func(t *testing.T) {
		t.Parallel()

		const comments = "---\n# Source: demo/templates/ingress.yaml\n# Ingress for the demo app\n"

		const config = "---\napiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: demo\n"

		t.Run("Single", func(t *testing.T) {
			t.Parallel()

			var deployment appsv1.Deployment

			deployment.Name = "original"

			for _, input := range []string{"---", "---\n---\n---", comments + config} {
				require.NoError(t, helm.UnmarshalK8SYamlE(t, input, &deployment))
				assert.Equal(t, "original", deployment.Name)
			}
		})
		t.Run("Slice", func(t *testing.T) {
			t.Parallel()

			for _, input := range []string{config + comments, comments + config} {
				var configs []corev1.ConfigMap
				require.NoError(t, helm.UnmarshalK8SYamlE(t, input, &configs))
				require.Len(t, configs, 1)
				assert.Equal(t, "demo", configs[0].Name)
			}
		})
		t.Run("Filtered", func(t *testing.T) {
			t.Parallel()

			var configs []corev1.ConfigMap

			check := func(v corev1.ConfigMap) bool { return v.Kind == "ConfigMap" }
			require.NoError(t, helm.UnmarshalK8SYamlsE(t, config+comments, &configs, check))
			require.Len(t, configs, 1)
			assert.Equal(t, "demo", configs[0].Name)
			require.ErrorIs(t, helm.UnmarshalK8SYamlsE(t, comments, &configs, check), helm.ErrNoMatchingData)
		})
	})
	t.Run("Multiple", func(t *testing.T) {
		t.Parallel()

		for _, f := range []string{"testdata/deployments.yaml", "testdata/deployments-array.yaml"} {
			b, err := os.ReadFile(f)
			require.NoError(t, err)

			var deployment []appsv1.Deployment
			helm.UnmarshalK8SYaml(t, string(b), &deployment)
			require.Len(t, deployment, 2)
			assert.Equal(t, "nginx-deployment-1", deployment[0].Name)
			assert.Equal(t, "nginx-deployment-2", deployment[1].Name)

			// overwrite for equality check
			deployment[1].Name = deployment[0].Name
			assert.Equal(t, deployment[0], deployment[1])
		}
	})
	t.Run("Invalid", func(t *testing.T) {
		t.Parallel()

		b, err := os.ReadFile("testdata/invalid-duplicate.yaml")
		require.NoError(t, err)

		var deployment appsv1.Deployment

		err = helm.UnmarshalK8SYamlE(t, string(b), &deployment)
		require.Error(t, err)
		assert.Regexp(t, `mapping key ".+" already defined at line \d+`, err.Error())
	})
	t.Run("LiteralBlock", func(t *testing.T) {
		t.Parallel()

		b, err := os.ReadFile("testdata/configmap-literalblock.yaml")
		require.NoError(t, err)

		var configmap corev1.ConfigMap

		err = helm.UnmarshalK8SYamlE(t, string(b), &configmap)
		require.NoError(t, err)

		data := "configmap-data-value-1;      \nconfigmap-data-value-2;\n"
		assert.Equal(t, data, configmap.Data["thisIsSomeDataKey"])
	})
}

func TestRenderWarning(t *testing.T) {
	t.Parallel()

	chart, err := filepath.Abs("testdata/deprecated-chart")
	require.NoError(t, err)

	stdout, stderr, err := helm.RenderTemplateAndGetStdOutErrContextE(t, context.Background(), &helm.Options{}, chart, "test", nil)
	require.NoError(t, err)

	assert.Contains(t, stderr, "WARNING:")

	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, stdout, &deployment)
	assert.Equal(t, "nginx-deployment", deployment.Name)
}

func TestRenderMultipleManifests(t *testing.T) {
	t.Parallel()

	chart, err := filepath.Abs("testdata/multiple-manifests")
	require.NoError(t, err)

	out := helm.RenderTemplateContext(t, context.Background(), &helm.Options{}, chart, "test", []string{})

	var configs []corev1.ConfigMap
	helm.UnmarshalK8SYamlsE(t, out, &configs, func(v corev1.ConfigMap) bool {
		return v.Kind == "ConfigMap"
	})
	require.Len(t, configs, 1)
	assert.Equal(t, "test-configmap", configs[0].Name)

	var deploys []appsv1.Deployment
	helm.UnmarshalK8SYamlsE(t, out, &deploys, func(v appsv1.Deployment) bool {
		return v.Kind == "Deployment"
	})
	require.Len(t, deploys, 1)
	assert.Equal(t, "test-deployment", deploys[0].Name)
}
