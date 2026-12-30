package v1alpha1

import (
	"testing"

	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/runtime"
)

func TestAddToScheme(t *testing.T) {
	g := NewWithT(t)
	s := runtime.NewScheme()
	g.Expect(AddToScheme(s)).To(Succeed())

	// The API client needs the meta/v1 option types in the group version.
	g.Expect(s.KnownTypes(GroupVersion)).To(SatisfyAll(
		HaveKey("ApprovalTask"),
		HaveKey("ApprovalTaskList"),
		HaveKey("ListOptions"),
	))
}
