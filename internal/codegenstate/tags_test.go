package codegenstate

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oapi-codegen/oapi-codegen/v2/pkg/codegen"
)

func TestUsedTags(t *testing.T) {
	// Arrange
	loader := openapi3.NewLoader()

	spec, err := loader.LoadFromFile(
		filepath.Join("testdata", "openapi.yaml"),
	)
	if err != nil {
		t.Fatalf("failed to load OpenAPI spec: %v", err)
	}

	config := codegen.Configuration{
		PackageName: "testapi",
		Generate: codegen.GenerateOptions{
			ChiServer: true,
			Models:    true,
		},
	}

	_, err = codegen.Generate(spec, config)
	if err != nil {
		t.Fatalf("failed to generate code: %v", err)
	}

	want := openapi3.Tags{
		{
			Name:        "Users",
			Description: "User management operations.",
		},
		{
			Name:        "Accounts",
			Description: "Account management operations.",
		},
	}

	// Act
	got, err := UsedTags()
	if err != nil {
		t.Fatalf("failed to get used tags: %v", err)
	}

	// Assert
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unexpected tags: got %+v, want %+v", got, want)
	}
}
