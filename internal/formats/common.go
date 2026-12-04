package formats

import (
	"errors"
	"strings"

	"github.com/fingernailz/assembler/internal/isa"
	"github.com/fingernailz/assembler/internal/models"
)

const (
	emptyString  string = ""
	space        string = " "
	comma        string = ","
	DOUBLE_COLON string = ":"
	HASHTAG      string = "#"
)

type NewTyep struct {
	InstructionSet []models.Instruction
	SymbolTablePtr *map[string]int
}

func CreateFormat(instructions []string, stptr *map[string]int) (*NewTyep, error) {

	if stptr == nil {
		panic("Pointer for symbol table is nil")
	}

	formatType := NewTyep{}
	formatType.SymbolTablePtr = stptr // passing for certain formats to use

	var (
		ptr models.Instruction
		err error
	)

	for _, instr := range instructions {

		// redundent but might be useful, remove idk
		instr = strings.TrimSpace(instr)

		if instr == emptyString {
			continue
		}

		instrSlice := strings.Split(instr, " ")

		mappedValue, ok := isa.Instructions[strings.ToUpper(instrSlice[0])]

		if !ok {
			return nil, errors.New("Instruction not found")
		}

		switch mappedValue["format"] {
		case isa.R_FORMAT:
			// a normal pointer satisfies models.Instruction
			ptr, err = RFCreate(instr)
		case isa.I_FORMAT:
			ptr, err = IFCreate(instr)
		case isa.D_FORMAT:
			ptr, err = DFCreate(instr)
		case isa.B_FORMAT:
			ptr, err = BFCreate(instr, formatType.SymbolTablePtr)
		case isa.CB_FORMAT:
			ptr, err = CBCreate(instr, formatType.SymbolTablePtr)
		case isa.IW_FORMAT:
			ptr, err = IWCreate(instr)
		}

		if err != nil {
			return nil, err
		}

		formatType.InstructionSet = append(formatType.InstructionSet, ptr)

	}

	return &formatType, err
}
