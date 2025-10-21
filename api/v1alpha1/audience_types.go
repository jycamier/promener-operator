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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// AudienceSpec defines the desired state of Audience
type AudienceSpec struct {
	// Name of the audience that matches the service annotation value.
	// Services with annotation "promener.camier.family/audience: <name>" will be included.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// Title for the generated HTML documentation.
	// If not specified, defaults to the audience name.
	// +optional
	Title string `json:"title,omitempty"`

	// WatchInterval defines how often promener should check for documentation updates.
	// Valid values are duration strings (e.g., "5m", "30s", "1h").
	// Defaults to "5m" if not specified.
	// +optional
	// +kubebuilder:default="5m"
	// +kubebuilder:validation:Pattern=`^([0-9]+(\.[0-9]+)?(s|m|h))+$`
	WatchInterval string `json:"watchInterval,omitempty"`
}

// AudienceStatus defines the observed state of Audience.
type AudienceStatus struct {
	// ServiceName is the name of the Kubernetes Service exposing the documentation.
	// +optional
	ServiceName string `json:"serviceName,omitempty"`

	// DeploymentName is the name of the Deployment running the documentation server.
	// +optional
	DeploymentName string `json:"deploymentName,omitempty"`

	// ServiceCount is the number of services currently included in this audience.
	// +optional
	ServiceCount int `json:"serviceCount,omitempty"`

	// Services is a list of service names that are part of this audience.
	// +optional
	Services []string `json:"services,omitempty"`

	// LastUpdated is the timestamp of the last documentation generation.
	// +optional
	LastUpdated *metav1.Time `json:"lastUpdated,omitempty"`

	// Conditions represent the current state of the Audience resource.
	// Standard condition types include:
	// - "Ready": the documentation is available and being served
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Audience",type=string,JSONPath=`.spec.name`
// +kubebuilder:printcolumn:name="Services",type=integer,JSONPath=`.status.serviceCount`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// Audience is the Schema for the audiences API
type Audience struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`

	// spec defines the desired state of Audience
	// +required
	Spec AudienceSpec `json:"spec"`

	// status defines the observed state of Audience
	// +optional
	Status AudienceStatus `json:"status,omitempty,omitzero"`
}

// +kubebuilder:object:root=true

// AudienceList contains a list of Audience
type AudienceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Audience `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Audience{}, &AudienceList{})
}
