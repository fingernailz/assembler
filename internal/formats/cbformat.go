package formats

import "strings"

type CBFormat struct {
	Opcode string	
	Location string
	Register string
}

func CBCreate(instruction string, labelTable *map[string]int) /*(*CBFormat, error)*/ {
	instruction = strings.TrimSpace(instruction)
}
