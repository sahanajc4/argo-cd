package health

import (
	"fmt"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/argoproj/argo-cd/gitops-engine/v3/pkg/utils/kube"
)

// getCRDHealth returns the health status of a CustomResourceDefinition.
// A CRD is considered healthy when its Established condition is True.
// It is Progressing if the Established condition is not yet set to True.
func getCRDHealth(obj *unstructured.Unstructured) (*HealthStatus, error) {
	gvk := obj.GroupVersionKind()
	switch gvk {
	case apiextensionsv1.SchemeGroupVersion.WithKind(kube.CustomResourceDefinitionKind):
		var crd apiextensionsv1.CustomResourceDefinition
		err := runtime.DefaultUnstructuredConverter.FromUnstructured(obj.Object, &crd)
		if err != nil {
			return nil, fmt.Errorf("failed to convert unstructured CustomResourceDefinition to typed: %w", err)
		}
		return getAPIextensionsV1CustomResourceDefinitionHealth(&crd)
	default:
		return nil, fmt.Errorf("unsupported CustomResourceDefinition GVK: %s", gvk)
	}
}

// getAPIextensionsV1CustomResourceDefinitionHealth determines the health of a CRD
// by checking its Established condition.
func getAPIextensionsV1CustomResourceDefinitionHealth(crd *apiextensionsv1.CustomResourceDefinition) (*HealthStatus, error) {
	// Check if the CRD has an Established condition
	for _, condition := range crd.Status.Conditions {
		if condition.Type == apiextensionsv1.Established {
			switch condition.Status {
			case apiextensionsv1.ConditionTrue:
				return &HealthStatus{
					Status: HealthStatusHealthy,
					Message: fmt.Sprintf("CustomResourceDefinition %q is established", crd.Name),
				}, nil
			case apiextensionsv1.ConditionFalse:
				return &HealthStatus{
					Status: HealthStatusDegraded,
					Message: fmt.Sprintf("CustomResourceDefinition %q is not established: %s", crd.Name, condition.Message),
				}, nil
			case apiextensionsv1.ConditionUnknown:
				return &HealthStatus{
					Status: HealthStatusUnknown,
					Message: fmt.Sprintf("CustomResourceDefinition %q has unknown established status", crd.Name),
				}, nil
			}
		}
	}

	// If no Established condition is present, the CRD is not yet established
	return &HealthStatus{
		Status:  HealthStatusProgressing,
		Message: fmt.Sprintf("CustomResourceDefinition %q has not yet established", crd.Name),
	}, nil
}