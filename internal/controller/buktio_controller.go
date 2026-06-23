// Package controller reconciles Buktio resources by driving the buktio REST API.
package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	buktiov1alpha1 "github.com/buktio/buktio-operator/api/v1alpha1"
)

// BuktioReconciler reconciles a Buktio object against a buktio API.
type BuktioReconciler struct {
	client.Client
	HTTP *http.Client
}

// Reconcile ensures every bucket named in the Buktio spec exists on the instance.
func (r *BuktioReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var cr buktiov1alpha1.Buktio
	if err := r.Get(ctx, req.NamespacedName, &cr); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	token, err := r.token(ctx, req.Namespace, cr.Spec.TokenSecretRef)
	if err != nil {
		return r.fail(ctx, &cr, fmt.Sprintf("token: %v", err))
	}

	existing, err := r.listBuckets(ctx, cr.Spec.APIURL, token)
	if err != nil {
		return r.fail(ctx, &cr, fmt.Sprintf("list buckets: %v", err))
	}

	for _, name := range cr.Spec.Buckets {
		if existing[name] {
			continue
		}
		if err := r.createBucket(ctx, cr.Spec.APIURL, token, name); err != nil {
			return r.fail(ctx, &cr, fmt.Sprintf("create %q: %v", name, err))
		}
		logger.Info("created bucket", "name", name)
		existing[name] = true
	}

	observed := make([]string, 0, len(existing))
	for name := range existing {
		observed = append(observed, name)
	}
	cr.Status = buktiov1alpha1.BuktioStatus{ObservedBuckets: observed, Ready: true, Message: "reconciled"}
	if err := r.Status().Update(ctx, &cr); err != nil {
		return ctrl.Result{}, err
	}
	// Re-check periodically to heal drift (a bucket deleted out-of-band).
	return ctrl.Result{RequeueAfter: 2 * time.Minute}, nil
}

func (r *BuktioReconciler) fail(ctx context.Context, cr *buktiov1alpha1.Buktio, msg string) (ctrl.Result, error) {
	cr.Status.Ready = false
	cr.Status.Message = msg
	_ = r.Status().Update(ctx, cr)
	return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
}

func (r *BuktioReconciler) token(ctx context.Context, ns string, ref buktiov1alpha1.SecretKeyRef) (string, error) {
	var sec corev1.Secret
	if err := r.Get(ctx, types.NamespacedName{Namespace: ns, Name: ref.Name}, &sec); err != nil {
		if apierrors.IsNotFound(err) {
			return "", fmt.Errorf("secret %s not found", ref.Name)
		}
		return "", err
	}
	v, ok := sec.Data[ref.Key]
	if !ok {
		return "", fmt.Errorf("key %q absent in secret %s", ref.Key, ref.Name)
	}
	return string(v), nil
}

type bucketList struct {
	Data []struct {
		Name string `json:"name"`
	} `json:"data"`
}

func (r *BuktioReconciler) listBuckets(ctx context.Context, apiURL, token string) (map[string]bool, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, apiURL+"/api/v1/buckets", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := r.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	var bl bucketList
	if err := json.NewDecoder(resp.Body).Decode(&bl); err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, b := range bl.Data {
		out[b.Name] = true
	}
	return out, nil
}

func (r *BuktioReconciler) createBucket(ctx context.Context, apiURL, token, name string) error {
	body, _ := json.Marshal(map[string]string{"name": name})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, apiURL+"/api/v1/buckets", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusConflict {
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return nil
}

// SetupWithManager wires the reconciler to watch Buktio resources.
func (r *BuktioReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r.HTTP == nil {
		r.HTTP = &http.Client{Timeout: 15 * time.Second}
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&buktiov1alpha1.Buktio{}).
		Complete(r)
}
