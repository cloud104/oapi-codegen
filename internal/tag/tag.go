package tag

import (
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/huandu/xstrings"
	"github.com/oapi-codegen/oapi-codegen/v2/pkg/codegen"

	"github.com/cloud104/oapi-codegen/internal/codegenstate"
	"github.com/cloud104/oapi-codegen/internal/naming"
)

type Client struct {
	Tag *openapi3.Tag
}

func (c *Client) MethodComment() string {
	description := strings.TrimSpace(c.Tag.Description)
	if description == "" {
		description = c.Tag.Name + " operations"
	} else {
		description = xstrings.FirstRuneToLower(description)
	}

	description = strings.TrimSuffix(description, ".") + "."

	lines := strings.Split(description, "\n")
	lines[0] = c.MethodName() + " returns the client for " + strings.TrimSpace(lines[0])

	for i, line := range lines {
		lines[i] = strings.TrimSpace("// " + strings.TrimSpace(line))
	}

	return strings.Join(lines, "\n")
}

func (c *Client) MethodName() string {
	return naming.Pascal(naming.Singular(c.Tag.Name))
}

func (c *Client) TypeName() string {
	return c.MethodName() + "Client"
}

func ClientsForOperation(op codegen.OperationDefinition) []*Client {
	return ClientsForOperations([]codegen.OperationDefinition{op})
}

func ClientsForOperations(ops []codegen.OperationDefinition) []*Client {
	tags, err := codegenstate.UsedTagsByOperations(ops)
	if err != nil {
		panic(err)
	}

	domains := make([]*Client, 0)
	for _, tag := range tags {
		domains = append(domains, &Client{Tag: tag})
	}

	return domains
}
