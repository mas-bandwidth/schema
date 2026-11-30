package compiler

import (
	"fmt"

	"github.com/mas-bandwidth/schema/v3/ir"
)

func (c *Compiler) Testgen(_ *ir.Unit, target string) (map[string][]byte, error) {
	return nil, fmt.Errorf("target %q refuses testgen", target)
}
