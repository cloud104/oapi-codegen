package tag

import (
	"slices"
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
	prefix := c.MethodName() + " returns the client for "
	fallback := c.Tag.Name + " operations"

	return c.comment(prefix, fallback)
}

func (c *Client) MethodName() string {
	return naming.Pascal(naming.Singular(c.Tag.Name))
}

func (c *Client) TypeComment() string {
	prefix := c.TypeName() + " defines the interface for "
	fallback := "performing " + c.Tag.Name + " operations"

	return c.comment(prefix, fallback)
}

func (c *Client) TypeName() string {
	return c.MethodName() + "Client"
}

func (c *Client) comment(prefix, fallback string) string {
	desc := strings.TrimSpace(c.Tag.Description)
	if desc == "" {
		desc = fallback
	} else {
		desc = xstrings.FirstRuneToLower(desc)
	}

	desc = strings.TrimSuffix(desc, ".") + "."

	lines := strings.Split(desc, "\n")
	lines[0] = prefix + strings.TrimSpace(lines[0])

	for i, line := range lines {
		lines[i] = strings.TrimSpace("// " + strings.TrimSpace(line))
	}

	return strings.Join(lines, "\n")
}

func ClientsForOperation(op codegen.OperationDefinition) []*Client {
	return ClientsForOperations([]codegen.OperationDefinition{op})
}

func ClientsForOperations(ops []codegen.OperationDefinition) []*Client {
	tags, err := codegenstate.UsedTagsByOperations(ops)
	if err != nil {
		panic(err)
	}

	clients := make([]*Client, 0, len(tags))
	for _, tag := range tags {
		clients = append(clients, &Client{Tag: tag})
	}

	// Preserve deterministic alphabetical ordering.
	slices.SortFunc(clients, func(a, b *Client) int {
		return strings.Compare(a.Tag.Name, b.Tag.Name)
	})

	return clients
}
