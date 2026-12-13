/*
Copyright Akeyless Community

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    https://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package akeylessdynamicsecret

import (
	"context"
	"testing"

	"github.com/go-logr/logr"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	akeylessv1alpha1 "github.com/external-secrets/external-secrets/apis/akeyless/v1alpha1"
)

func newFinalizerReconciler(t *testing.T, objs ...*akeylessv1alpha1.AkeylessDynamicSecret) *Reconciler {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := akeylessv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	b := fake.NewClientBuilder().WithScheme(scheme)
	for _, o := range objs {
		b = b.WithObjects(o)
	}
	return &Reconciler{Client: b.Build(), Log: logr.Discard(), Scheme: scheme, Recorder: record.NewFakeRecorder(10)}
}

// A resource created by an older version carries the finalizer; deleting it must not hang.
func TestReconcileReleasesFinalizerOnDelete(t *testing.T) {
	t.Parallel()
	now := metav1.Now()
	ads := &akeylessv1alpha1.AkeylessDynamicSecret{ObjectMeta: metav1.ObjectMeta{
		Name: "s", Namespace: "ns", Finalizers: []string{finalizer}, DeletionTimestamp: &now,
	}}
	r := newFinalizerReconciler(t, ads)
	key := types.NamespacedName{Name: "s", Namespace: "ns"}

	if _, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: key}); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	err := r.Get(context.Background(), key, &akeylessv1alpha1.AkeylessDynamicSecret{})
	if !apierrors.IsNotFound(err) {
		t.Fatalf("expected resource to be gone after finalizer removal, got err=%v", err)
	}
}

// New resources must not get a finalizer, and legacy ones are cleaned up on the next reconcile.
func TestReconcileDoesNotKeepFinalizer(t *testing.T) {
	t.Parallel()
	ads := &akeylessv1alpha1.AkeylessDynamicSecret{ObjectMeta: metav1.ObjectMeta{
		Name: "s", Namespace: "ns", Finalizers: []string{finalizer},
	}}
	r := newFinalizerReconciler(t, ads)
	key := types.NamespacedName{Name: "s", Namespace: "ns"}

	// The reconcile may fail later (no store configured); only finalizer handling matters here.
	_, _ = r.Reconcile(context.Background(), ctrl.Request{NamespacedName: key})

	got := &akeylessv1alpha1.AkeylessDynamicSecret{}
	if err := r.Get(context.Background(), key, got); err != nil {
		t.Fatal(err)
	}
	for _, f := range got.Finalizers {
		if f == finalizer {
			t.Fatalf("finalizer %q should have been removed", finalizer)
		}
	}
}
