package main

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oapi-codegen/oapi-codegen/v2/pkg/util"
)

// LoadSwaggerWithOverlay loads an OpenAPI specification, applies the optional
// overlay, and internalizes external references before code generation.
//
// As a workaround for https://github.com/oapi-codegen/oapi-codegen/issues/2700,
// external references are bundled into the specification's components using
// kin-openapi's InternalizeRefs. This allows schemas shared across multiple
// operations to generate reusable Go types instead of operation-specific
// duplicates, without requiring an external bundling tool or an intermediate
// specification file.
//
// For references to entire external files, component names are derived from
// their filenames without extensions. References containing URI fragments
// use kin-openapi's default naming strategy.
func LoadSwaggerWithOverlay(filePath string, opts util.LoadSwaggerWithOverlayOpts) (*openapi3.T, error) {
	swagger, err := util.LoadSwaggerWithOverlay(filePath, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to load OpenAPI specification %q with optional overlay: %w", filePath, err)
	}

	swagger.InternalizeRefs(context.Background(), refNameResolver)

	return swagger, nil
}

// refNameResolver derives component names from the filenames of fragmentless
// external references (e.g., Status.yaml becomes Status) and delegates all
// other references to kin-openapi's default resolver.
func refNameResolver(doc *openapi3.T, ref openapi3.ComponentRef) string {
	if uri := ref.RefPath(); uri != nil && uri.Fragment == "" {
		name := path.Base(uri.Path)
		return strings.TrimSuffix(name, path.Ext(name))
	}

	return openapi3.DefaultRefNameResolver(doc, ref)
}
