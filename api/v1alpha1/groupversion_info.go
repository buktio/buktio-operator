// Package v1alpha1 defines the Buktio CRD API. A Buktio resource declares a set of
// buckets a buktio instance should have; the operator reconciles them via the
// buktio REST API (authenticated with a PAT), so the cluster's desired storage
// state is GitOps-managed.
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

// GroupVersion is the group/version for this API.
var GroupVersion = schema.GroupVersion{Group: "buktio.io", Version: "v1alpha1"}

// SchemeBuilder registers the API types with a runtime scheme.
var SchemeBuilder = &scheme.Builder{GroupVersion: GroupVersion}

// AddToScheme adds the types in this group-version to a scheme.
var AddToScheme = SchemeBuilder.AddToScheme

func init() {
	SchemeBuilder.Register(&Buktio{}, &BuktioList{})
}

var _ = metav1.TypeMeta{}
