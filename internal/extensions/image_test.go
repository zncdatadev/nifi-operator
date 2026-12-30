package extensions

import (
	"testing"

	api "github.com/zncdatadev/nifi-operator/api/v1alpha1"
	"github.com/zncdatadev/nifi-operator/internal/util/version"
)

func TestReportingTaskImage(t *testing.T) {
	original := version.BuildVersion
	t.Cleanup(func() { version.BuildVersion = original })
	const build = "test-build"
	version.BuildVersion = build
	const prefix = "quay.io/zncdatadev/nifi:" + api.DefaultProductVersion + "-kubedoop"
	for _, tc := range []struct {
		image *api.ImageSpec
		want  string
	}{
		{nil, prefix + build},
		{&api.ImageSpec{KubedoopVersion: "user-pin"}, prefix + "user-pin"},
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
