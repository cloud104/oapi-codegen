package tag

import (
	"slices"

	"github.com/oapi-codegen/oapi-codegen/v2/pkg/codegen"
)

type Domain struct {
	Name string
}

func (d *Domain) InterfaceName() string {
	return ""
}

func (d *Domain) InterfaceComment() string {
	return ""
}

func DomainByTag(tag string) Domain {
	return Domain{}
}

func TagsByOperations(ops []codegen.OperationDefinition) []string {
	tags := make([]string, 0)
	for _, op := range ops {
		tags = append(tags, op.Spec.Tags...)
	}

	slices.Sort(tags)

	return slices.Compact(tags)
}
