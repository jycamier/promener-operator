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
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"

	promenerv1alpha1 "github.com/jycamier/promener-operator/api/v1alpha1"
)

const (
	// Default promener CLI image
	defaultPromenerImage = "ghcr.io/jycamier/promener/promener:1.0.0"
)

// AudienceReconciler reconciles an Audience object
type AudienceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=promener.camier.family,resources=audiences,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=promener.camier.family,resources=audiences/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=promener.camier.family,resources=audiences/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=services,verbs=get;list;watch;create;update;patch;delete

// Reconcile manages the Audience resource and creates/updates the documentation Deployment
func (r *AudienceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	// Fetch the Audience instance
	var audience promenerv1alpha1.Audience
	if err := r.Get(ctx, req.NamespacedName, &audience); err != nil {
		if errors.IsNotFound(err) {
			log.Info("audience resource not found")
			return ctrl.Result{}, nil
		}
		log.Error(err, "failed to get Audience")
		return ctrl.Result{}, err
	}

	// Discover all services with matching audience annotation
	services, err := r.discoverServices(ctx, &audience)
	if err != nil {
		log.Error(err, "failed to discover services")
		return ctrl.Result{}, err
	}

	log.Info("discovered services for audience",
		"audience", audience.Spec.Name,
		"count", len(services),
	)

	// Create or update the Deployment
	deploymentName := fmt.Sprintf("audience-%s", audience.Name)
	if err := r.createOrUpdateDeployment(ctx, &audience, deploymentName, services); err != nil {
		log.Error(err, "failed to create/update Deployment")
		return ctrl.Result{}, err
	}

	// Create or update the Service
	serviceName := fmt.Sprintf("audience-%s", audience.Name)
	if err := r.createOrUpdateService(ctx, &audience, serviceName, deploymentName); err != nil {
		log.Error(err, "failed to create/update Service")
		return ctrl.Result{}, err
	}

	// Update status
	audience.Status.ServiceName = serviceName
	audience.Status.DeploymentName = deploymentName
	audience.Status.ServiceCount = len(services)
	audience.Status.Services = getServiceNames(services)
	audience.Status.LastUpdated = &metav1.Time{Time: metav1.Now().Time}

	// Update Ready condition
	setCondition(&audience, metav1.Condition{
		Type:               "Ready",
		Status:             metav1.ConditionTrue,
		Reason:             "DeploymentReady",
		Message:            fmt.Sprintf("Documentation deployed with %d services", len(services)),
		ObservedGeneration: audience.Generation,
	})

	if err := r.Status().Update(ctx, &audience); err != nil {
		log.Error(err, "failed to update Audience status")
		return ctrl.Result{}, err
	}

	log.Info("audience reconciled successfully",
		"audience", audience.Spec.Name,
		"services", len(services),
	)

	return ctrl.Result{}, nil
}

// discoverServices finds all Services with the matching audience annotation
func (r *AudienceReconciler) discoverServices(ctx context.Context, audience *promenerv1alpha1.Audience) ([]corev1.Service, error) {
	serviceList := &corev1.ServiceList{}
	if err := r.List(ctx, serviceList, client.InNamespace(audience.Namespace)); err != nil {
		return nil, err
	}

	var matchingServices []corev1.Service
	for _, svc := range serviceList.Items {
		// Check if service is enabled
		enabled, ok := svc.Labels[labelEnabled]
		if !ok || enabled != "true" {
			continue
		}

		// Check if audience matches
		svcAudience, ok := svc.Annotations[annotationAudience]
		if !ok || svcAudience != audience.Spec.Name {
			continue
		}

		// Check if route annotation exists
		if _, ok := svc.Annotations[annotationRoute]; !ok {
			continue
		}

		matchingServices = append(matchingServices, svc)
	}

	return matchingServices, nil
}

// createOrUpdateDeployment creates or updates the Deployment for the audience
func (r *AudienceReconciler) createOrUpdateDeployment(ctx context.Context, audience *promenerv1alpha1.Audience, name string, services []corev1.Service) error {
	// Build promener CLI arguments
	promenerArgs := r.buildPromenerArgsSlice(audience, services)

	replicas := int32(1)
	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: audience.Namespace,
			Labels: map[string]string{
				"app.kubernetes.io/name":          "promener-audience",
				"app.kubernetes.io/managed-by":    "promener-operator",
				"app.kubernetes.io/instance":      audience.Name,
				"promener.camier.family/audience": audience.Spec.Name,
			},
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app": name,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"app": name,
					},
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "nginx",
							Image: "nginx:alpine",
							Ports: []corev1.ContainerPort{
								{
									ContainerPort: 80,
									Name:          "http",
								},
							},
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      "html",
									MountPath: "/usr/share/nginx/html",
									ReadOnly:  true,
								},
							},
						},
						{
							Name:  "promener-updater",
							Image: defaultPromenerImage,
							Args:  promenerArgs,
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      "html",
									MountPath: "/html",
								},
							},
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: "html",
							VolumeSource: corev1.VolumeSource{
								EmptyDir: &corev1.EmptyDirVolumeSource{},
							},
						},
					},
				},
			},
		},
	}

	// Set Audience as owner
	if err := controllerutil.SetControllerReference(audience, deployment, r.Scheme); err != nil {
		return err
	}

	// Create or update
	existing := &appsv1.Deployment{}
	err := r.Get(ctx, types.NamespacedName{Name: name, Namespace: audience.Namespace}, existing)
	if err != nil {
		if errors.IsNotFound(err) {
			return r.Create(ctx, deployment)
		}
		return err
	}

	existing.Spec = deployment.Spec
	return r.Update(ctx, existing)
}

// buildPromenerArgsSlice builds the argument list for the promener CLI sidecar
func (r *AudienceReconciler) buildPromenerArgsSlice(audience *promenerv1alpha1.Audience, services []corev1.Service) []string {
	watchInterval := audience.Spec.WatchInterval
	if watchInterval == "" {
		watchInterval = "5m"
	}

	// Start with the subcommand
	args := []string{"html"}

	// Add input URLs for each service
	for _, svc := range services {
		route := svc.Annotations[annotationRoute]

		// Determine port: annotation > first service port > default 80
		port := int32(80) // default
		if portStr, ok := svc.Annotations[annotationPort]; ok {
			// Parse port from annotation
			var portInt int
			if _, err := fmt.Sscanf(portStr, "%d", &portInt); err == nil {
				port = int32(portInt)
			}
		} else if len(svc.Spec.Ports) > 0 {
			// Use first port from service spec
			port = svc.Spec.Ports[0].Port
		}

		url := fmt.Sprintf("http://%s.%s.svc.cluster.local:%d%s",
			svc.Name,
			svc.Namespace,
			port,
			route,
		)
		args = append(args, "-i", url)
	}

	// Add output and watch interval
	args = append(args, "-o", "/html/index.html", "--watch", watchInterval)

	return args
}

// createOrUpdateService creates or updates the Service exposing the documentation
func (r *AudienceReconciler) createOrUpdateService(ctx context.Context, audience *promenerv1alpha1.Audience, name, deploymentName string) error {
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: audience.Namespace,
			Labels: map[string]string{
				"app.kubernetes.io/name":       "promener-audience",
				"app.kubernetes.io/managed-by": "promener-operator",
				"app.kubernetes.io/instance":   audience.Name,
			},
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{
				"app": deploymentName,
			},
			Ports: []corev1.ServicePort{
				{
					Name:       "http",
					Protocol:   corev1.ProtocolTCP,
					Port:       80,
					TargetPort: intstr.FromInt(80),
				},
			},
			Type: corev1.ServiceTypeClusterIP,
		},
	}

	// Set Audience as owner
	if err := controllerutil.SetControllerReference(audience, service, r.Scheme); err != nil {
		return err
	}

	// Create or update
	existing := &corev1.Service{}
	err := r.Get(ctx, types.NamespacedName{Name: name, Namespace: audience.Namespace}, existing)
	if err != nil {
		if errors.IsNotFound(err) {
			return r.Create(ctx, service)
		}
		return err
	}

	existing.Spec.Ports = service.Spec.Ports
	existing.Spec.Selector = service.Spec.Selector
	return r.Update(ctx, existing)
}

// getServiceNames extracts service names from a list of services
func getServiceNames(services []corev1.Service) []string {
	names := make([]string, len(services))
	for i, svc := range services {
		names[i] = svc.Name
	}
	return names
}

// setCondition sets or updates a condition in the Audience status
func setCondition(audience *promenerv1alpha1.Audience, condition metav1.Condition) {
	condition.LastTransitionTime = metav1.Now()

	for i, existing := range audience.Status.Conditions {
		if existing.Type == condition.Type {
			audience.Status.Conditions[i] = condition
			return
		}
	}

	audience.Status.Conditions = append(audience.Status.Conditions, condition)
}

// SetupWithManager sets up the controller with the Manager
func (r *AudienceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&promenerv1alpha1.Audience{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		// Watch Services with promener annotations and trigger Audience reconciliation
		Watches(
			&corev1.Service{},
			handler.EnqueueRequestsFromMapFunc(r.findAudiencesForService),
		).
		Named("audience").
		Complete(r)
}

// findAudiencesForService finds all Audience resources that should be reconciled
// when a Service with promener annotations changes
func (r *AudienceReconciler) findAudiencesForService(ctx context.Context, service client.Object) []ctrl.Request {
	svc, ok := service.(*corev1.Service)
	if !ok {
		return nil
	}

	// Check if service is enabled for promener
	enabled, ok := svc.Labels[labelEnabled]
	if !ok || enabled != "true" {
		return nil
	}

	// Get the audience annotation
	audienceName, ok := svc.Annotations[annotationAudience]
	if !ok {
		return nil
	}

	// List all Audiences with matching name
	audienceList := &promenerv1alpha1.AudienceList{}
	if err := r.List(ctx, audienceList, client.InNamespace(svc.Namespace)); err != nil {
		return nil
	}

	var requests []ctrl.Request
	for _, audience := range audienceList.Items {
		if audience.Spec.Name == audienceName {
			requests = append(requests, ctrl.Request{
				NamespacedName: client.ObjectKey{
					Name:      audience.Name,
					Namespace: audience.Namespace,
				},
			})
		}
	}

	return requests
}
