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

package webhook

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-logr/logr"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	akeylessv1alpha1 "github.com/external-secrets/external-secrets/apis/akeyless/v1alpha1"
)

func TestHandleEventAuth(t *testing.T) {
	t.Parallel()
	scheme := runtime.NewScheme()
	if err := akeylessv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	s := &Server{
		Client: fake.NewClientBuilder().WithScheme(scheme).Build(),
		Log:    logr.Discard(),
		Token:  "s3cret",
	}

	tests := []struct {
		name   string
		header string
		want   int
	}{
		{"missing header", "", http.StatusUnauthorized},
		{"wrong token", "Bearer nope", http.StatusUnauthorized},
		{"token without scheme", "s3cret", http.StatusUnauthorized},
		{"correct token", "Bearer s3cret", http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, defaultPath, strings.NewReader(`{"item_name":"/a/b"}`))
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			s.handleEvent(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("got %d, want %d (body %q)", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestHandleEventNoTokenConfigured(t *testing.T) {
	t.Parallel()
	scheme := runtime.NewScheme()
	if err := akeylessv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	s := &Server{Client: fake.NewClientBuilder().WithScheme(scheme).Build(), Log: logr.Discard()}
	req := httptest.NewRequest(http.MethodPost, defaultPath, strings.NewReader(`{"item_name":"/a/b"}`))
	rec := httptest.NewRecorder()
	s.handleEvent(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200", rec.Code)
	}
}
