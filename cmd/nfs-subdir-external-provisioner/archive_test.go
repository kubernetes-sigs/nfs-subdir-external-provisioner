/*
Copyright 2026 The Kubernetes Authors.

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

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	v1 "k8s.io/api/core/v1"
	storage "k8s.io/api/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	storagev1 "k8s.io/client-go/kubernetes/typed/storage/v1"
)

// The fakes below implement only what Delete needs: getting a StorageClass.
type fakeClient struct {
	kubernetes.Interface
	class *storage.StorageClass
}

func (c *fakeClient) StorageV1() storagev1.StorageV1Interface {
	return &fakeStorageV1{class: c.class}
}

type fakeStorageV1 struct {
	storagev1.StorageV1Interface
	class *storage.StorageClass
}

func (s *fakeStorageV1) StorageClasses() storagev1.StorageClassInterface {
	return &fakeStorageClasses{class: s.class}
}

type fakeStorageClasses struct {
	storagev1.StorageClassInterface
	class *storage.StorageClass
}

func (f *fakeStorageClasses) Get(ctx context.Context, name string, opts metav1.GetOptions) (*storage.StorageClass, error) {
	return f.class, nil
}

func TestDeleteArchivesDirectoriesWithSameName(t *testing.T) {
	oldMountPath := mountPath
	mountPath = t.TempDir()
	defer func() { mountPath = oldMountPath }()

	const exportPath = "/export"
	p := &nfsProvisioner{
		client: &fakeClient{class: &storage.StorageClass{ObjectMeta: metav1.ObjectMeta{Name: "nfs-client"}}},
		server: "nfs.example.com",
		path:   exportPath,
	}

	// Both PVs end in the same directory name, e.g. with
	// pathPattern: "${.PVC.namespace}/data".
	pvs := map[string]string{
		"pvc-1": "ns1/data",
		"pvc-2": "ns2/data",
	}
	for _, pvName := range []string{"pvc-1", "pvc-2"} {
		dir := filepath.Join(mountPath, pvs[pvName])
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "file"), []byte(pvName), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for _, pvName := range []string{"pvc-1", "pvc-2"} {
		pv := &v1.PersistentVolume{
			ObjectMeta: metav1.ObjectMeta{Name: pvName},
			Spec: v1.PersistentVolumeSpec{
				StorageClassName: "nfs-client",
				PersistentVolumeSource: v1.PersistentVolumeSource{
					NFS: &v1.NFSVolumeSource{
						Server: p.server,
						Path:   filepath.Join(exportPath, pvs[pvName]),
					},
				},
			},
		}
		if err := p.Delete(context.Background(), pv); err != nil {
			t.Fatalf("Delete(%s) returned error: %v", pvName, err)
		}
		if _, err := os.Stat(filepath.Join(mountPath, pvs[pvName])); !os.IsNotExist(err) {
			t.Errorf("Delete(%s) left %s in place", pvName, pvs[pvName])
		}
	}

	// The data of both volumes must still be on the share.
	found := map[string]bool{}
	entries, err := os.ReadDir(mountPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(mountPath, e.Name(), "file"))
		if err == nil {
			found[string(b)] = true
		}
	}
	for _, pvName := range []string{"pvc-1", "pvc-2"} {
		if !found[pvName] {
			t.Errorf("archived data of %s not found in %s", pvName, mountPath)
		}
	}
}
