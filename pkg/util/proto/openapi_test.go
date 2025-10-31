/*
Copyright 2017 The Kubernetes Authors.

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

package proto_test

import (
	"path/filepath"
	"testing"

	openapi_v3 "github.com/google/gnostic-models/openapiv3"
	. "github.com/onsi/gomega"

	"k8s.io/kube-openapi/pkg/util/proto"
	utiltesting "k8s.io/kube-openapi/pkg/util/proto/testing"
)

var fakeSchema = utiltesting.Fake{Path: filepath.Join("testdata", "swagger.json")}
var fakeSchemaNext = utiltesting.Fake{Path: filepath.Join("testdata", "swagger_next.json")}
var fakeSchemaV300 = utiltesting.FakeV3{Path: filepath.Join("testdata", "openapi_v3_0_0")}

// it mirrors the previous usage of ginkgo.It by logging the string and then
// executing the callback. It does *not* use a sub-test because the individual
// steps below sometimes depend on the previous one and thus can only be
// executed together.
func it(tb testing.TB, step string, cb func()) {
	tb.Helper()
	tb.Log(step)
	cb()
}

// Reading apps/v1beta1/Deployment from v1.8 openAPIData
func TestReading18(t *testing.T) {
	g := NewWithT(t)

	s, err := fakeSchema.OpenAPISchema()
	g.Expect(err).To(BeNil())
	models, err := proto.NewOpenAPIData(s)
	g.Expect(err).To(BeNil())

	model := "io.k8s.api.apps.v1beta1.Deployment"
	var schema proto.Schema
	it(t, "should lookup the Schema by its model name", func() {
		schema = models.LookupModel(model)
		g.Expect(schema).ToNot(BeNil())
	})

	var deployment *proto.Kind
	it(t, "should be a Kind", func() {
		deployment = schema.(*proto.Kind)
		g.Expect(deployment).ToNot(BeNil())
	})

	it(t, "should have a path", func() {
		g.Expect(deployment.GetPath().Get()).To(Equal([]string{"io.k8s.api.apps.v1beta1.Deployment"}))
	})

	it(t, "should have a kind key of type string", func() {
		g.Expect(deployment.Fields).To(HaveKey("kind"))
		key := deployment.Fields["kind"].(*proto.Primitive)
		g.Expect(key).ToNot(BeNil())
		g.Expect(key.Type).To(Equal("string"))
		g.Expect(key.GetPath().Get()).To(Equal([]string{"io.k8s.api.apps.v1beta1.Deployment", ".kind"}))
	})

	it(t, "should have a apiVersion key of type string", func() {
		g.Expect(deployment.Fields).To(HaveKey("apiVersion"))
		key := deployment.Fields["apiVersion"].(*proto.Primitive)
		g.Expect(key).ToNot(BeNil())
		g.Expect(key.Type).To(Equal("string"))
		g.Expect(key.GetPath().Get()).To(Equal([]string{"io.k8s.api.apps.v1beta1.Deployment", ".apiVersion"}))
	})

	it(t, "should have a metadata key of type Reference", func() {
		g.Expect(deployment.Fields).To(HaveKey("metadata"))
		key := deployment.Fields["metadata"].(proto.Reference)
		g.Expect(key).ToNot(BeNil())
		g.Expect(key.Reference()).To(Equal("io.k8s.apimachinery.pkg.apis.meta.v1.ObjectMeta"))
		subSchema := key.SubSchema().(*proto.Kind)
		g.Expect(subSchema).ToNot(BeNil())
	})

	var status *proto.Kind
	it(t, "should have a status key of type Reference", func() {
		g.Expect(deployment.Fields).To(HaveKey("status"))
		key := deployment.Fields["status"].(proto.Reference)
		g.Expect(key).ToNot(BeNil())
		g.Expect(key.Reference()).To(Equal("io.k8s.api.apps.v1beta1.DeploymentStatus"))
		status = key.SubSchema().(*proto.Kind)
		g.Expect(status).ToNot(BeNil())
	})

	it(t, "should have a valid DeploymentStatus", func() {
		t.Log("having availableReplicas key")
		g.Expect(status.Fields).To(HaveKey("availableReplicas"))
		replicas := status.Fields["availableReplicas"].(*proto.Primitive)
		g.Expect(replicas).ToNot(BeNil())
		g.Expect(replicas.Type).To(Equal("integer"))

		t.Log("having conditions key")
		g.Expect(status.Fields).To(HaveKey("conditions"))
		conditions := status.Fields["conditions"].(*proto.Array)
		g.Expect(conditions).ToNot(BeNil())
		g.Expect(conditions.GetName()).To(Equal(`Array of Reference to "io.k8s.api.apps.v1beta1.DeploymentCondition"`))
		g.Expect(conditions.GetExtensions()).To(Equal(map[string]interface{}{
			"x-kubernetes-patch-merge-key": "type",
			"x-kubernetes-patch-strategy":  "merge",
		}))
		condition := conditions.SubType.(proto.Reference)
		g.Expect(condition.Reference()).To(Equal("io.k8s.api.apps.v1beta1.DeploymentCondition"))
	})

	var spec *proto.Kind
	it(t, "should have a spec key of type Reference", func() {
		g.Expect(deployment.Fields).To(HaveKey("spec"))
		key := deployment.Fields["spec"].(proto.Reference)
		g.Expect(key).ToNot(BeNil())
		g.Expect(key.Reference()).To(Equal("io.k8s.api.apps.v1beta1.DeploymentSpec"))
		spec = key.SubSchema().(*proto.Kind)
		g.Expect(spec).ToNot(BeNil())
	})

	it(t, "should have a spec with no gvk", func() {
		_, found := spec.GetExtensions()["x-kubernetes-group-version-kind"]
		g.Expect(found).To(BeFalse())
	})

	it(t, "should have a spec with a PodTemplateSpec sub-field", func() {
		g.Expect(spec.Fields).To(HaveKey("template"))
		key := spec.Fields["template"].(proto.Reference)
		g.Expect(key).ToNot(BeNil())
		g.Expect(key.Reference()).To(Equal("io.k8s.api.core.v1.PodTemplateSpec"))
	})
}

// Reading apps/v1beta1/Deployment from v1.11 openAPIData
func TestReadingDeployment111(t *testing.T) {
	g := NewWithT(t)

	s, err := fakeSchemaNext.OpenAPISchema()
	g.Expect(err).To(BeNil())
	models, err := proto.NewOpenAPIData(s)
	g.Expect(err).To(BeNil())

	model := "io.k8s.api.apps.v1beta1.Deployment"
	var schema proto.Schema
	it(t, "should lookup the Schema by its model name", func() {
		schema = models.LookupModel(model)
		g.Expect(schema).ToNot(BeNil())
	})

	var deployment *proto.Kind
	it(t, "should be a Kind", func() {
		deployment = schema.(*proto.Kind)
		g.Expect(deployment).ToNot(BeNil())
	})
}

// Reading apps/v1beta1/ControllerRevision from v1.11 openAPIData
func TestReadingControllerRevision111(t *testing.T) {
	g := NewWithT(t)

	s, err := fakeSchemaNext.OpenAPISchema()
	g.Expect(err).To(BeNil())
	models, err := proto.NewOpenAPIData(s)
	g.Expect(err).To(BeNil())

	model := "io.k8s.api.apps.v1beta1.ControllerRevision"
	var schema proto.Schema
	it(t, "should lookup the Schema by its model name", func() {
		schema = models.LookupModel(model)
		g.Expect(schema).ToNot(BeNil())
	})

	var cr *proto.Kind
	it(t, "data property should be map[string]Arbitrary", func() {
		cr = schema.(*proto.Kind)
		g.Expect(cr).ToNot(BeNil())
		g.Expect(cr.Fields).To(HaveKey("data"))

		data := cr.Fields["data"].(*proto.Map)
		g.Expect(data).ToNot(BeNil())
		g.Expect(data.GetName()).To(Equal("Map of Arbitrary value (primitive, object or array)"))
		g.Expect(data.GetPath().Get()).To(Equal([]string{"io.k8s.api.apps.v1beta1.ControllerRevision", ".data"}))

		arbitrary := data.SubType.(*proto.Arbitrary)
		g.Expect(arbitrary).ToNot(BeNil())
		g.Expect(arbitrary.GetName()).To(Equal("Arbitrary value (primitive, object or array)"))
		g.Expect(arbitrary.GetPath().Get()).To(Equal([]string{"io.k8s.api.apps.v1beta1.ControllerRevision", ".data"}))
	})
}

// Reading authorization.k8s.io/v1/SubjectAccessReview from openAPIData
func TestReadingSubjectAccessReview(t *testing.T) {
	g := NewWithT(t)

	s, err := fakeSchema.OpenAPISchema()
	g.Expect(err).To(BeNil())
	models, err := proto.NewOpenAPIData(s)
	g.Expect(err).To(BeNil())

	model := "io.k8s.api.authorization.v1.LocalSubjectAccessReview"
	var schema proto.Schema
	it(t, "should lookup the Schema by its model", func() {
		schema = models.LookupModel(model)
		g.Expect(schema).ToNot(BeNil())
	})

	var sarspec *proto.Kind
	it(t, "should be a Kind and have a spec", func() {
		sar := schema.(*proto.Kind)
		g.Expect(sar).ToNot(BeNil())
		g.Expect(sar.Fields).To(HaveKey("spec"))
		specRef := sar.Fields["spec"].(proto.Reference)
		g.Expect(specRef).ToNot(BeNil())
		g.Expect(specRef.Reference()).To(Equal("io.k8s.api.authorization.v1.SubjectAccessReviewSpec"))
		sarspec = specRef.SubSchema().(*proto.Kind)
		g.Expect(sarspec).ToNot(BeNil())
	})

	it(t, "should have a valid SubjectAccessReviewSpec", func() {
		g.Expect(sarspec.Fields).To(HaveKey("extra"))
		extra := sarspec.Fields["extra"].(*proto.Map)
		g.Expect(extra).ToNot(BeNil())
		g.Expect(extra.GetName()).To(Equal("Map of Array of string"))
		g.Expect(extra.GetPath().Get()).To(Equal([]string{"io.k8s.api.authorization.v1.SubjectAccessReviewSpec", ".extra"}))
		array := extra.SubType.(*proto.Array)
		g.Expect(array).ToNot(BeNil())
		g.Expect(array.GetName()).To(Equal("Array of string"))
		g.Expect(array.GetPath().Get()).To(Equal([]string{"io.k8s.api.authorization.v1.SubjectAccessReviewSpec", ".extra"}))
		str := array.SubType.(*proto.Primitive)
		g.Expect(str).ToNot(BeNil())
		g.Expect(str.Type).To(Equal("string"))
		g.Expect(str.GetName()).To(Equal("string"))
		g.Expect(str.GetPath().Get()).To(Equal([]string{"io.k8s.api.authorization.v1.SubjectAccessReviewSpec", ".extra"}))
	})
}

func TestPath(t *testing.T) {
	g := NewWithT(t)

	it(t, "can be created by NewPath", func() {
		path := proto.NewPath("key")
		g.Expect(path.String()).To(Equal("key"))
	})
	it(t, "can create and print complex paths", func() {
		key := proto.NewPath("key")
		array := key.ArrayPath(12)
		field := array.FieldPath("subKey")

		g.Expect(field.String()).To(Equal("key[12].subKey"))
	})
	it(t, "has a length", func() {
		key := proto.NewPath("key")
		array := key.ArrayPath(12)
		field := array.FieldPath("subKey")

		g.Expect(field.Len()).To(Equal(3))
	})
	it(t, "can look like an array", func() {
		key := proto.NewPath("key")
		array := key.ArrayPath(12)
		field := array.FieldPath("subKey")

		g.Expect(field.Get()).To(Equal([]string{"key", "[12]", ".subKey"}))
	})
}

// Reading apps/v1/Deployment from v3.0.0 openAPIData
func TestDeployment300(t *testing.T) {
	g := NewWithT(t)

	s, schemaErr := fakeSchemaV300.OpenAPIV3Schema("apps/v1")
	models, modelsErr := proto.NewOpenAPIV3Data(s)

	g.Expect(schemaErr).To(BeNil())
	g.Expect(modelsErr).To(BeNil())

	model := "io.k8s.api.apps.v1.Deployment"
	schema := models.LookupModel(model)
	g.Expect(schema).ToNot(BeNil())

	deployment := schema.(*proto.Kind)
	g.Expect(deployment).ToNot(BeNil())

	it(t, "should have a path", func() {
		g.Expect(deployment.GetPath().Get()).To(Equal([]string{"io.k8s.api.apps.v1.Deployment"}))
	})

	it(t, "should have a kind key of type string", func() {
		g.Expect(deployment.Fields).To(HaveKey("kind"))
		key := deployment.Fields["kind"].(*proto.Primitive)
		g.Expect(key).ToNot(BeNil())
		g.Expect(key.Type).To(Equal("string"))
		g.Expect(key.GetPath().Get()).To(Equal([]string{"io.k8s.api.apps.v1.Deployment", ".kind"}))
	})

	it(t, "should have a apiVersion key of type string", func() {
		g.Expect(deployment.Fields).To(HaveKey("apiVersion"))
		key := deployment.Fields["apiVersion"].(*proto.Primitive)
		g.Expect(key).ToNot(BeNil())
		g.Expect(key.Type).To(Equal("string"))
		g.Expect(key.GetPath().Get()).To(Equal([]string{"io.k8s.api.apps.v1.Deployment", ".apiVersion"}))
	})

	it(t, "should have a metadata key of type Reference", func() {
		g.Expect(deployment.Fields).To(HaveKey("metadata"))
		key := deployment.Fields["metadata"].(proto.Reference)
		g.Expect(key).ToNot(BeNil())
		g.Expect(key.Reference()).To(Equal("io.k8s.apimachinery.pkg.apis.meta.v1.ObjectMeta"))
		subSchema := key.SubSchema().(*proto.Kind)
		g.Expect(subSchema).ToNot(BeNil())
	})

	it(t, "status", func() {
		g.Expect(deployment.Fields).To(HaveKey("status"))
		key := deployment.Fields["status"].(proto.Reference)
		g.Expect(key).ToNot(BeNil())
		g.Expect(key.Reference()).To(Equal("io.k8s.api.apps.v1.DeploymentStatus"))
		status := key.SubSchema().(*proto.Kind)
		g.Expect(status).ToNot(BeNil())

		it(t, "should have a valid DeploymentStatus", func() {
			t.Log("having availableReplicas key")
			g.Expect(status.Fields).To(HaveKey("availableReplicas"))
			replicas := status.Fields["availableReplicas"].(*proto.Primitive)
			g.Expect(replicas).ToNot(BeNil())
			g.Expect(replicas.Type).To(Equal("integer"))

			t.Log("having conditions key")
			g.Expect(status.Fields).To(HaveKey("conditions"))
			conditions := status.Fields["conditions"].(*proto.Array)
			g.Expect(conditions).ToNot(BeNil())
			g.Expect(conditions.GetName()).To(Equal(`Array of Reference to "io.k8s.api.apps.v1.DeploymentCondition"`))
			g.Expect(conditions.GetExtensions()).To(Equal(map[string]interface{}{
				"x-kubernetes-patch-merge-key": "type",
				"x-kubernetes-patch-strategy":  "merge",
			}))
			condition := conditions.SubType.(proto.Reference)
			g.Expect(condition.Reference()).To(Equal("io.k8s.api.apps.v1.DeploymentCondition"))
		})
	})

	it(t, "spec subschema", func() {
		g.Expect(deployment.Fields).To(HaveKey("spec"))
		key, _ := deployment.Fields["spec"].(proto.Reference)
		g.Expect(key).ToNot(BeNil())
		g.Expect(key.Reference()).To(Equal("io.k8s.api.apps.v1.DeploymentSpec"))
		spec := key.SubSchema().(*proto.Kind)
		g.Expect(spec).ToNot(BeNil())

		it(t, "should have a spec with no gvk", func() {
			_, found := spec.GetExtensions()["x-kubernetes-group-version-kind"]
			g.Expect(found).To(BeFalse())
		})

		it(t, "should have a spec with a PodTemplateSpec sub-field", func() {
			g.Expect(spec.Fields).To(HaveKey("template"))
			key := spec.Fields["template"].(proto.Reference)
			g.Expect(key).ToNot(BeNil())
			g.Expect(key.Reference()).To(Equal("io.k8s.api.core.v1.PodTemplateSpec"))
		})
	})
}

// Reading v3 OpenAPI spec with x-kubernetes-group-version-kind
func TestReadingV2WithX(t *testing.T) {
	g := NewWithT(t)

	spec := []byte(`{
	"openapi": "3.0.0",
	"info": {
		"title": "Kubernetes",
		"version": "v1.24.0"
	},
	"paths": {
		"/foo": {
			"get": {
				"responses": {
					"200": {
						"description": "OK",
						"content": {
							"application/json": {
								"schema": {
									"$ref": "#/components/schemas/Foo"
								}
							}
						}
					}
				}
			}
		}
	},
	"components": {
		"schemas": {
			"Foo": {
				"type": "object",
				"properties": {},
				"x-kubernetes-group-version-kind": [
					{
						"group": "foo",
						"kind": "Foo",
						"version": "v1"
					}
				]
			}
		}
	}
}`)
	document, err := openapi_v3.ParseDocument(spec)
	g.Expect(err).To(BeNil())

	models, modelsErr := proto.NewOpenAPIV3Data(document)
	g.Expect(modelsErr).To(BeNil())

	model := "Foo"
	schema := models.LookupModel(model)
	g.Expect(schema).ToNot(BeNil())

	it(t, "should have an extension with gvk", func() {
		_, found := schema.GetExtensions()["x-kubernetes-group-version-kind"]
		g.Expect(found).To(BeTrue())
	})

	it(t, "should convert to proto.Kind type", func() {
		foo, ok := schema.(*proto.Kind)
		g.Expect(ok).To(BeTrue())
		g.Expect(foo).ToNot(BeNil())
	})
}
