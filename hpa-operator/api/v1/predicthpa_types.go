/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// PredictHPASpec defines the desired state of PredictHPA
type PredictHPASpec struct {
	DeploymentName string `json:"deploymentName,omitempty"`
	PredictHost    string `json:"predictHost"`
}

// PredictHPAStatus defines the observed state of PredictHPA.
type PredictHPAStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// PredictHPA is the Schema for the predicthpas API
type PredictHPA struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`

	// spec defines the desired state of PredictHPA
	// +required
	Spec PredictHPASpec `json:"spec"`

	// status defines the observed state of PredictHPA
	// +optional
	Status PredictHPAStatus `json:"status,omitempty,omitzero"`
}

// +kubebuilder:object:root=true

// PredictHPAList contains a list of PredictHPA
type PredictHPAList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []PredictHPA `json:"items"`
}

func init() {
	SchemeBuilder.Register(&PredictHPA{}, &PredictHPAList{})
}
