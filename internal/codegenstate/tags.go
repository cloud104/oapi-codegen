package codegenstate

import (
	"errors"
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oapi-codegen/oapi-codegen/v2/pkg/codegen"
)

func UsedTags() (openapi3.Tags, error) {
	spec := globalState.spec
	if spec == nil {
		return nil, errors.New("OpenAPI specification is not initialized")
	}

	ops, err := codegen.OperationDefinitions(spec)
	if err != nil {
		return nil, fmt.Errorf("extracting operation definitions: %w", err)
	}

	return UsedTagsByOperations(ops)
}

func UsedTagsByOperation(op codegen.OperationDefinition) (openapi3.Tags, error) {
	return UsedTagsByOperations([]codegen.OperationDefinition{op})
}

func UsedTagsByOperations(ops []codegen.OperationDefinition) (openapi3.Tags, error) {
	spec := globalState.spec
	if spec == nil {
		return nil, errors.New("OpenAPI specification is not initialized")
	}

	used := make(map[string]bool)

	for _, op := range ops {
		if op.Spec == nil {
			continue
		}

		for _, tag := range op.Spec.Tags {
			used[tag] = true
		}
	}

	tags := make(openapi3.Tags, 0, len(spec.Tags))
	for _, tag := range spec.Tags {
		if tag != nil && used[tag.Name] {
			tags = append(tags, tag)
		}
	}

	return tags, nil
}
