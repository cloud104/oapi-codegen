package main

import (
	"strings"

	sprig "github.com/Masterminds/sprig/v3"
	"github.com/oapi-codegen/oapi-codegen/v2/pkg/codegen"

	"github.com/cloud104/oapi-codegen/internal/codegenstate"
	"github.com/cloud104/oapi-codegen/internal/naming"
	"github.com/cloud104/oapi-codegen/internal/request"
	"github.com/cloud104/oapi-codegen/internal/response"
	"github.com/cloud104/oapi-codegen/internal/security"
	"github.com/cloud104/oapi-codegen/internal/tag"
)

func init() {
	for name, fn := range sprig.FuncMap() {
		exists := false

		for existingName := range codegen.TemplateFunctions {
			if strings.EqualFold(existingName, name) {
				exists = true
				break
			}
		}

		if !exists {
			codegen.TemplateFunctions[name] = fn
		}
	}

	// OpenAPI version and schema compatibility
	codegen.TemplateFunctions["isJSONSchemaCompatible"] = codegenstate.IsJSONSchemaCompatible

	// Naming
	codegen.TemplateFunctions["goCamelCase"] = naming.Camel
	codegen.TemplateFunctions["goPascalCase"] = naming.Pascal
	codegen.TemplateFunctions["plural"] = naming.Plural
	codegen.TemplateFunctions["singular"] = naming.Singular

	// Request / Responses bodies
	codegen.TemplateFunctions["jsonRequestBody"] = request.FindJSONBody
	codegen.TemplateFunctions["jsonRequestSchema"] = request.FindJSONSchema
	codegen.TemplateFunctions["genJSONRequestBodyArg"] = request.GenerateJSONBodyArgument
	codegen.TemplateFunctions["groupResponses"] = response.GroupResponses
	codegen.TemplateFunctions["bodyLimit"] = request.FindBodyLimit

	// Security / authentication
	codegen.TemplateFunctions["securityForOperation"] = security.ForOperation
	codegen.TemplateFunctions["securityForOperations"] = security.ForOperations

	// Tag-based clients
	codegen.TemplateFunctions["clientsForOperation"] = tag.ClientsForOperation
	codegen.TemplateFunctions["clientsForOperations"] = tag.ClientsForOperations
}
