package tag

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oapi-codegen/oapi-codegen/v2/pkg/codegen"

	"github.com/cloud104/oapi-codegen/internal/codegenstate"
)

type Domain struct {
	Tag *openapi3.Tag
}

func (d *Domain) InterfaceComment() string {
	return ""
}

func (d *Domain) InterfaceName() string {
	return ""
}

func (d *Domain) Name() string {
	return ""
}

func DomainByOperation(op codegen.OperationDefinition) []*Domain {
	return DomainByOperations([]codegen.OperationDefinition{op})
}

func DomainByOperations(ops []codegen.OperationDefinition) []*Domain {
	tags, err := codegenstate.UsedTagsByOperations(ops)
	if err != nil {
		panic(err)
	}

	domains := make([]*Domain, 0)
	for _, tag := range tags {
		domains = append(domains, &Domain{Tag: tag})
	}

	return domains
}
