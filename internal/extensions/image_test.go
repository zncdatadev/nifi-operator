package extensions

import (
	"testing"

	api "github.com/zncdatadev/nifi-operator/api/v1alpha1"
	"github.com/zncdatadev/nifi-operator/internal/version"
)

func TestReportingTaskImage(t *testing.T) {
	original := version.BuildVersion
	t.Cleanup(func() { version.BuildVersion = original })
	for _, build := range []string{"0.0.0-dev", "0.5.0-dev", "0.5.0"} {
		version.BuildVersion = build
		const prefix = "quay.io/zncdatadev/nifi:2.4.0-kubedoop"
		for _, tc := range []struct {
			image *api.ImageSpec
			want  string
		}{
			{nil, prefix + build},
			{&api.ImageSpec{KubedoopVersion: "0.4.0"}, prefix + "0.4.0"},
			{&api.ImageSpec{Custom: "example.org/nifi:fixed"}, "example.org/nifi:fixed"},
		} {
			cr := &api.NifiCluster{}
			cr.Spec.ClusterConfig = &api.ClusterConfigSpec{}
			cr.Spec.Image = tc.image
			job, err := (&ReportingTaskExtension{}).buildJob(cr, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := job.Spec.Template.Spec.Containers[0].Image; got != tc.want {
				t.Fatalf("build %s got %s want %s", build, got, tc.want)
			}
		}
	}
}
