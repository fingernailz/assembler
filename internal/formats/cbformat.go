package formats

import (
	"strings"

	"github.com/fingernailz/assembler/internal/isa"
	"github.com/fingernailz/assembler/internal/registers"
)

type CBFormat struct {
	Opcode   string
	Location string
	Register string
}

func CBCreate(instruction string, labelTable *map[string]int) (*CBFormat, error) {
	instruction = strings.TrimSpace(instruction)

	insSlice := strings.Split(instruction, space)

	if len(insSlice) > 3 || len(insSlice) < 2 {
		panic("error with instruction")
	}

	ins, ok := isa.Instructions[strings.TrimSpace(strings.ToUpper(insSlice[0]))]

	if !ok {
		panic("error")
	}

	args := insSlice[1]
	argsSlice := strings.Split(strings.TrimSpace(args), comma)
	// 0 -> reg, 1 -> label

	// somehting some thing
	if len(argsSlice) != 2 && len(insSlice) != 3 || len(argsSlice) < 2 || len(argsSlice) > 2 {
		panic("error with instruction")
	}

	regis, ok := registers.RegistersBin[strings.ToUpper(string(args[0]))]

	if !ok {
		panic("invalid register")
	}

	label, ok := (*labelTable)[string(args[1])]

	if !ok {
		panic("invalid label")
	}

	form := CBFormat{
		Opcode:   ins["op-code"],
		Location: string(label),
		Register: regis,
	}

	return &form, nil

}

func (cbf *CBFormat) ConvertToBinary() string {
	binary := cbf.Opcode + cbf.Location + cbf.Register
	return binary
}
