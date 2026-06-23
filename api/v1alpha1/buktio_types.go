package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// SecretKeyRef points at a key in a Secret holding the buktio PAT.
type SecretKeyRef struct {
	Name string `json:"name"`
	Key  string `json:"key"`
}

// BuktioSpec is the desired state: which buckets should exist on the instance.
type BuktioSpec struct {
	// APIURL is the buktio API base, e.g. http://buktio-api:8080.
	APIURL string `json:"apiURL"`
	// TokenSecretRef references a Secret key holding a buktio PAT (bk_pat_...).
	TokenSecretRef SecretKeyRef `json:"tokenSecretRef"`
	// Buckets are the bucket names the operator ensures exist.
	Buckets []string `json:"buckets,omitempty"`
}

// BuktioStatus is the observed state.
type BuktioStatus struct {
	ObservedBuckets []string `json:"observedBuckets,omitempty"`
	Ready           bool     `json:"ready,omitempty"`
	Message         string   `json:"message,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// Buktio is the Schema for the buktios API.
type Buktio struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BuktioSpec   `json:"spec,omitempty"`
	Status BuktioStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// BuktioList contains a list of Buktio.
type BuktioList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Buktio `json:"items"`
}

// --- DeepCopy implementations (hand-written; would normally be controller-gen). ---

func (in *SecretKeyRef) DeepCopyInto(out *SecretKeyRef) { *out = *in }

func (in *BuktioSpec) DeepCopyInto(out *BuktioSpec) {
	*out = *in
	out.TokenSecretRef = in.TokenSecretRef
	if in.Buckets != nil {
		out.Buckets = append([]string(nil), in.Buckets...)
	}
}

func (in *BuktioStatus) DeepCopyInto(out *BuktioStatus) {
	*out = *in
	if in.ObservedBuckets != nil {
		out.ObservedBuckets = append([]string(nil), in.ObservedBuckets...)
	}
}

func (in *Buktio) DeepCopyInto(out *Buktio) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	in.Spec.DeepCopyInto(&out.Spec)
	in.Status.DeepCopyInto(&out.Status)
}

func (in *Buktio) DeepCopy() *Buktio {
	if in == nil {
		return nil
	}
	out := new(Buktio)
	in.DeepCopyInto(out)
	return out
}

func (in *Buktio) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}

func (in *BuktioList) DeepCopyInto(out *BuktioList) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ListMeta.DeepCopyInto(&out.ListMeta)
	if in.Items != nil {
		out.Items = make([]Buktio, len(in.Items))
		for i := range in.Items {
			in.Items[i].DeepCopyInto(&out.Items[i])
		}
	}
}

func (in *BuktioList) DeepCopy() *BuktioList {
	if in == nil {
		return nil
	}
	out := new(BuktioList)
	in.DeepCopyInto(out)
	return out
}

func (in *BuktioList) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}
