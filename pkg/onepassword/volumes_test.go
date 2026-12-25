package onepassword

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestAreVolmesUsingSecrets(t *testing.T) {
	secretNamesToSearch := map[string]*corev1.Secret{
		"onepassword-database-secret":  {},
		"onepassword-api-key":          {},
		"onepassword-app-token":        {},
		"onepassword-user-credentials": {},
	}

	volumeSecretNames := []string{
		"onepassword-database-secret",
		"onepassword-api-key",
	}

	volumes := generateVolumes(volumeSecretNames)

	volumeProjectedSecretNames := []string{
		"onepassword-app-token",
		"onepassword-user-credentials",
	}

	volumeProjected := generateVolumesProjected(volumeProjectedSecretNames)

	volumes = append(volumes, volumeProjected)

	if !AreVolumesUsingSecrets(volumes, secretNamesToSearch) {
		t.Errorf("Expected that volumes were using secrets but they were not detected.")
	}
}

func TestAreVolumesUsingSecretsWithOtherVolumes(t *testing.T) {
	secretNamesToSearch := map[string]*corev1.Secret{
		"onepassword-database-secret": {},
	}

	configMapVolume := corev1.Volume{
		Name:         "config",
		VolumeSource: corev1.VolumeSource{ConfigMap: &corev1.ConfigMapVolumeSource{}},
	}

	secretVolumes := map[string]corev1.Volume{
		"secret":    generateVolumes([]string{"onepassword-database-secret"})[0],
		"projected": generateVolumesProjected([]string{"onepassword-database-secret"}),
	}

	for name, secretVolume := range secretVolumes {
		if !AreVolumesUsingSecrets([]corev1.Volume{configMapVolume, secretVolume}, secretNamesToSearch) {
			t.Errorf("Expected that the %s volume was using secrets but it was not detected.", name)
		}
	}

	if AreVolumesUsingSecrets([]corev1.Volume{configMapVolume}, secretNamesToSearch) {
		t.Errorf("Expected that volumes were not using secrets but they were detected.")
	}
}

func TestAreVolumesNotUsingSecrets(t *testing.T) {
	secretNamesToSearch := map[string]*corev1.Secret{
		"onepassword-database-secret": {},
		"onepassword-api-key":         {},
	}

	volumeSecretNames := []string{
		"some_other_key",
	}

	volumes := generateVolumes(volumeSecretNames)

	if AreVolumesUsingSecrets(volumes, secretNamesToSearch) {
		t.Errorf("Expected that volumes were not using secrets but they were detected.")
	}
}
