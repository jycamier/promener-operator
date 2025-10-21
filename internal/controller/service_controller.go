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

package controller

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

const (
	// Label and annotation keys used by Promener
	labelEnabled       = "promener.camier.family/enabled"
	annotationRoute    = "promener.camier.family/route"
	annotationAudience = "promener.camier.family/audience"
	annotationPort     = "promener.camier.family/port"
)

// ServiceReconciler watches Services and triggers Audience reconciliation
type ServiceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=core,resources=services,verbs=get;list;watch
// +kubebuilder:rbac:groups=promener.camier.family,resources=audiences,verbs=get;list;watch

// Reconcile watches Services with promener labels and triggers Audience reconciliation
func (r *ServiceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	// Fetch the Service
	var service corev1.Service
	if err := r.Get(ctx, req.NamespacedName, &service); err != nil {
		if errors.IsNotFound(err) {
			// Service was deleted - find and reconcile affected Audiences
			log.V(1).Info("service deleted", "service", req.Name)
			return ctrl.Result{}, nil
		}
		log.Error(err, "failed to get Service")
		return ctrl.Result{}, err
	}

	// Check if promener is enabled
	enabled, ok := service.Labels[labelEnabled]
	if !ok || enabled != "true" {
		log.V(1).Info("service not enabled for promener", "service", req.Name)
		return ctrl.Result{}, nil
	}

	// Get the audience annotation
	audience, audienceExists := service.Annotations[annotationAudience]
	if !audienceExists {
		log.Info("service missing audience annotation",
			"service", req.Name,
			"namespace", req.Namespace,
		)
		return ctrl.Result{}, nil
	}

	// Validate route annotation exists
	_, routeExists := service.Annotations[annotationRoute]
	if !routeExists {
		log.Info("service missing route annotation",
			"service", req.Name,
			"namespace", req.Namespace,
		)
		return ctrl.Result{}, nil
	}

	log.Info("service reconciled",
		"service", service.Name,
		"namespace", service.Namespace,
		"audience", audience,
	)

	// The Audience reconciliation will be triggered automatically
	// via the watch mechanism in SetupWithManager
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager
// NOTE: This controller is now deprecated. Service watching is handled directly
// by the AudienceReconciler. This is kept for backward compatibility but does nothing.
func (r *ServiceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	// The AudienceReconciler now handles Service watching directly
	// This controller is no longer needed
	return nil
}
