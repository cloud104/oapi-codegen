package codegenstate

import (
	"path/filepath"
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

	spec.Tags = openapi3.Tags{
		{Name: "Users"},
		{Name: "Unused"},
	}
	spec.Paths.Value("/users").Get.Tags = []string{"Users"}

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

	// Act
	got, err := UsedTags()
	if err != nil {
		t.Fatalf("failed to get used tags: %v", err)
	}

	// Assert
	if len(got) != 1 {
		t.Fatalf("unexpected number of tags: got %d, want 1", len(got))
	}

	if got[0].Name != "Users" {
		t.Errorf("unexpected tag: got %q, want %q", got[0].Name, "Users")
	}
}
