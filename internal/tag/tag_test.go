package tag

import (
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oapi-codegen/oapi-codegen/v2/pkg/codegen"

	"github.com/cloud104/oapi-codegen/internal/codegenstate"
)

func TestClient_MethodComment(t *testing.T) {
	client := &Client{
		Tag: &openapi3.Tag{
			Name:        "users",
			Description: "User operations.",
		},
	}

	want := "// User returns the client for user operations."
	if got := client.MethodComment(); got != want {
		t.Errorf("MethodComment() = %q, want %q", got, want)
	}
}

func TestClient_MethodName(t *testing.T) {
	client := &Client{Tag: &openapi3.Tag{Name: "users"}}

	want := "User"
	if got := client.MethodName(); got != want {
		t.Errorf("MethodName() = %q, want %q", got, want)
	}
}

func TestClient_TypeComment(t *testing.T) {
	client := &Client{
		Tag: &openapi3.Tag{
			Name:        "users",
			Description: "User operations.",
		},
	}

	want := "// UserClient defines the interface for user operations."
	if got := client.TypeComment(); got != want {
		t.Errorf("TypeComment() = %q, want %q", got, want)
	}
}

func TestClient_TypeName(t *testing.T) {
	client := &Client{Tag: &openapi3.Tag{Name: "users"}}

	want := "UserClient"
	if got := client.TypeName(); got != want {
		t.Errorf("TypeName() = %q, want %q", got, want)
	}
}

func TestClientsForOperation(t *testing.T) {
	ops := loadOperations(t)

	i := slices.IndexFunc(ops, func(op codegen.OperationDefinition) bool {
		return op.OperationId == "ListUsers"
	})
	if i == -1 {
		t.Fatal("operation ListUsers not found")
	}

	clients := ClientsForOperation(ops[i])

	if len(clients) != 1 {
		t.Fatalf("got %d clients, want 1", len(clients))
	}

	if got := clients[0].TypeName(); got != "UserClient" {
		t.Errorf("got %q, want %q", got, "UserClient")
	}
}

func TestClientsForOperations(t *testing.T) {
	ops := loadOperations(t)
	clients := ClientsForOperations(ops)

	var got = make([]string, 0, len(clients))
	for _, client := range clients {
		got = append(got, client.TypeName())
	}

	want := []string{"ProductClient", "UserClient"}
	if !slices.Equal(got, want) {
		t.Errorf("ClientsForOperations() = %v, want %v", got, want)
	}
}

func loadOperations(t *testing.T) []codegen.OperationDefinition {
	t.Helper()

	spec, err := openapi3.NewLoader().LoadFromFile("testdata/openapi.yaml")
	if err != nil {
		t.Fatalf("failed to load OpenAPI spec: %v", err)
	}

	config := codegen.Configuration{
		PackageName: "testapi",
		Generate: codegen.GenerateOptions{
			Client: true,
			Models: true,
		},
	}

	if _, err := codegen.Generate(spec, config); err != nil {
		t.Fatalf("failed to generate code: %v", err)
	}

	ops, err := codegenstate.Operations()
	if err != nil {
		t.Fatalf("failed to get operations: %v", err)
	}

	return ops
}
