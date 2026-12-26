package docker_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/gruntwork-io/terratest/modules/core/v2/random"
	"github.com/gruntwork-io/terratest/modules/core/v2/shell"
	"github.com/gruntwork-io/terratest/modules/docker/v2"
	"github.com/stretchr/testify/require"
)

const dockerInspectTestImage = "nginx:1.17-alpine"

func TestInspect(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	// append timestamp to container name to allow running tests in parallel
	name := "inspect-test-" + random.UniqueID()

	// running the container detached to allow inspection while it is running
	options := &docker.RunOptions{
		Detach: true,
		Name:   name,
	}

	id := docker.RunAndGetIDContext(t, ctx, dockerInspectTestImage, options)
	defer removeContainer(t, ctx, id)

	c := docker.InspectContext(t, ctx, id)

	require.Equal(t, id, c.ID)
	require.Equal(t, name, c.Name)
	require.IsType(t, time.Time{}, c.Created)
	require.True(t, c.Running)
}

func TestInspectWithExposedPort(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	// choosing an unique high port to avoid conflict on test machines
	port := 13031

	options := &docker.RunOptions{
		Detach:       true,
		OtherOptions: []string{fmt.Sprintf("-p=%d:80", port)},
	}

	id := docker.RunAndGetIDContext(t, ctx, dockerInspectTestImage, options)
	defer removeContainer(t, ctx, id)

	c := docker.InspectContext(t, ctx, id)

	require.NotEmptyf(t, c.Ports, "Container's exposed ports should not be empty")
	require.EqualValues(t, 80, c.Ports[0].ContainerPort)
	require.EqualValues(t, port, c.Ports[0].HostPort)
}

func TestInspectWithRandomExposedPort(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	var expectedPort uint16 = 80

	var unexpectedPort uint16 = 1234

	options := &docker.RunOptions{
		Detach:       true,
		OtherOptions: []string{"-P"},
	}

	id := docker.RunAndGetIDContext(t, ctx, dockerInspectTestImage, options)
	defer removeContainer(t, ctx, id)

	c := docker.InspectContext(t, ctx, id)

	require.NotEmptyf(t, c.Ports, "Container's exposed ports should not be empty")
	require.NotEqualf(t, uint16(0), c.GetExposedHostPort(expectedPort), "There are no exposed port %d!", expectedPort)
	require.Equalf(t, uint16(0), c.GetExposedHostPort(unexpectedPort), "There is an unexpected exposed port %d!", unexpectedPort)
}

func TestInspectWithHostVolume(t *testing.T) {
	t.Parallel()

	c := runWithVolume(t, "/tmp:/foo/bar")

	require.NotEmptyf(t, c.Binds, "Container's host volumes should not be empty")
	require.Equal(t, "/tmp", c.Binds[0].Source)
	require.Equal(t, "/foo/bar", c.Binds[0].Destination)
}

func TestInspectWithAnonymousVolume(t *testing.T) {
	t.Parallel()

	c := runWithVolume(t, "/foo/bar")

	require.Empty(t, c.Binds, "Container's host volumes be empty when using an anonymous volume")
}

func TestInspectWithNamedVolume(t *testing.T) {
	t.Parallel()

	c := runWithVolume(t, "foobar:/foo/bar")

	require.NotEmptyf(t, c.Binds, "Container's host volumes should not be empty")
	require.Equal(t, "foobar", c.Binds[0].Source)
	require.Equal(t, "/foo/bar", c.Binds[0].Destination)
}

func TestTransformContainerVolumes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		bind        string
		source      string
		destination string
	}{
		{"host volume", "/tmp:/foo/bar", "/tmp", "/foo/bar"},
		{"named volume", "foobar:/foo/bar", "foobar", "/foo/bar"},
		{"host volume with option", "/tmp:/foo/bar:ro", "/tmp", "/foo/bar"},
		{"named volume with options", "foobar:/foo/bar:rw,nocopy", "foobar", "/foo/bar"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			expected := []docker.VolumeBind{{Source: tc.source, Destination: tc.destination}}
			require.Equal(t, expected, docker.TransformContainerVolumes([]string{tc.bind}))
		})
	}
}

func TestInspectWithInvalidContainerID(t *testing.T) {
	t.Parallel()

	_, err := docker.InspectContextE(t, t.Context(), "This is not a valid container ID")
	require.Error(t, err)
}

func TestInspectWithUnknownContainerID(t *testing.T) {
	t.Parallel()

	_, err := docker.InspectContextE(t, t.Context(), "abcde123456")
	require.Error(t, err)
}

func TestInspectReturnsCorrectHealthCheckWhenStarting(t *testing.T) {
	t.Parallel()

	c := runWithHealthCheck(t, "service nginx status", time.Second, 0)

	require.Equal(t, "starting", c.Health.Status)
	require.Equal(t, uint8(0), c.Health.FailingStreak)
	require.Emptyf(t, c.Health.Log, "Mising log of health check runs")
}

func TestInspectReturnsCorrectHealthCheckWhenUnhealthy(t *testing.T) {
	t.Parallel()

	c := runWithHealthCheck(t, "service nginx status", time.Second, 5*time.Second)

	require.Equal(t, "unhealthy", c.Health.Status)
	require.NotEqual(t, uint8(0), c.Health.FailingStreak)
	require.NotEmptyf(t, c.Health.Log, "Mising log of health check runs")
	require.Equal(t, uint8(0x7f), c.Health.Log[0].ExitCode)
	require.Equal(t, "/bin/sh: service nginx status: not found\n", c.Health.Log[0].Output)
}

func runWithHealthCheck(t *testing.T, check string, frequency time.Duration, delay time.Duration) *docker.ContainerInspect {
	t.Helper()

	ctx := t.Context()

	// append timestamp to container name to allow running tests in parallel
	name := "inspect-test-" + random.UniqueID()

	// running the container detached to allow inspection while it is running
	options := &docker.RunOptions{
		Detach: true,
		Name:   name,
		OtherOptions: []string{
			fmt.Sprintf("--health-cmd='%s'", check),
			fmt.Sprintf("--health-interval=%s", frequency),
		},
	}

	id := docker.RunAndGetIDContext(t, ctx, dockerInspectTestImage, options)
	defer removeContainer(t, ctx, id)

	time.Sleep(delay)

	return docker.InspectContext(t, ctx, id)
}

func runWithVolume(t *testing.T, volume string) *docker.ContainerInspect {
	t.Helper()

	ctx := t.Context()

	options := &docker.RunOptions{
		Detach:  true,
		Volumes: []string{volume},
	}

	id := docker.RunAndGetIDContext(t, ctx, dockerInspectTestImage, options)
	defer removeContainer(t, ctx, id)

	return docker.InspectContext(t, ctx, id)
}

func removeContainer(t *testing.T, ctx context.Context, id string) {
	t.Helper()

	cmd := &shell.Command{
		Command: "docker",
		Args:    []string{"container", "rm", "--force", id},
	}

	shell.RunCommandContext(t, ctx, cmd)
}
