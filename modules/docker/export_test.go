package docker

// TransformContainerVolumes exposes transformContainerVolumes for testing.
func TransformContainerVolumes(binds []string) []VolumeBind {
	container := &inspectOutput{}
	container.HostConfig.Binds = binds

	return transformContainerVolumes(container)
}
