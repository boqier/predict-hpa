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
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	gpav1 "github.com/boqier/predict-hpa/api/v1"
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/retry"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// PredictHPAReconciler reconciles a PredictHPA object
type PredictHPAReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=gpa.aiops.com,resources=predicthpas,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=gpa.aiops.com,resources=predicthpas/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=gpa.aiops.com,resources=predicthpas/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the PredictHPA object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.22.1/pkg/reconcile
func (r *PredictHPAReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := logf.FromContext(ctx)
	var predictHPA gpav1.PredictHPA
	if err := r.Get(ctx, req.NamespacedName, &predictHPA); err != nil {
		logger.Error(err, "unable to fetch")
		return ctrl.Result{}, err
	}
	deployment := &appsv1.Deployment{}
	if err := r.Get(ctx, types.NamespacedName{Name: predictHPA.Spec.DeploymentName, Namespace: req.Namespace}, deployment); err != nil {
		logger.Error(err, "unable to fetch deployment")
		return ctrl.Result{}, err
	}
	//请求推理服务获取副本数量
	recommendReplicas, err := getrecommandRelicas(predictHPA.Spec.PredictHost)
	if err != nil {
		logger.Error(err, "fail to get recommand replicas")
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}
	if *deployment.Spec.Replicas != recommendReplicas {
		deployment.Spec.Replicas = &recommendReplicas
		err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
			return r.Update(ctx, deployment)
		})
		if err != nil {
			logger.Error(err, "failed to update deployment")
		}
		logger.Info("update deloyment replicas to :", "replicas", recommendReplicas)
	}

	// TODO(user): your logic here

	return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
}

var data struct {
	Instances int32 `json:"instances"`
}

func getrecommandRelicas(host string) (int32, error) {
	resp, err := http.Get(fmt.Sprintf("http://%s/predict", host))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	fmt.Println(string(body))
	if err != nil {
		return 0, err
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return 0, err
	}
	return data.Instances, nil

}

// SetupWithManager sets up the controller with the Manager.
func (r *PredictHPAReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&gpav1.PredictHPA{}).
		Named("predicthpa").
		Complete(r)
}
