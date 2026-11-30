package codegenstate

import (
	"errors"

	"github.com/getkin/kin-openapi/openapi3"
)

func UsedTags() (openapi3.Tags, error) {
	spec := globalState.spec
	if spec == nil {
		return nil, errors.New("OpenAPI specification is not initialized")
	}

	used := make(map[string]bool)
	if spec.Paths != nil {
		for _, path := range spec.Paths.Map() {
			if path == nil {
				continue
			}

			for _, op := range path.Operations() {
				if op == nil {
					continue
				}

				for _, tag := range op.Tags {
					used[tag] = true
				}
			}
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
