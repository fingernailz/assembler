package formats

import (
	"errors"
	"strconv"
	"strings"
	"fmt"

	"github.com/fingernailz/assembler/internal/isa"
	"github.com/fingernailz/assembler/internal/registers"
)

const (
	OPEN_SQUARE_BRACKET  string = "["
	CLOSE_SQUARE_BRACKET string = "]"
	UPPER_BOUND_D_FORMAT int = 256
)

/*

LDUR x1, [x2, #23]

[x2

parse these

#23]
*/

type DFormat struct {
	InstructionOP       string
	InstructionOP2      string
	DestinationRegister string
	BaseRegister        string
	ImmediateValue      string // max value is 2^8, append 0 at ehe front
}

func DFCreate(instruction string) (*DFormat, error) {

	instruction = strings.TrimSpace(instruction)

	insSlice := strings.Split(instruction, ",")

	if len(insSlice) != 3 {
		return nil, errors.New("Problem with error")
	}

	instNdDest := strings.Split(insSlice[0], " ")

	if len(instNdDest) != 2 {
		return nil, errors.New("Instruction and destination register not in form")
	}

	out, ok := isa.Instructions[strings.TrimSpace(strings.ToUpper(instNdDest[0]))]

	if !ok {
		return nil, errors.New("Error related to instruction")
	}

	form := DFormat{}

	opcode := out["op-code"]

	form.InstructionOP = opcode

	//op2 has no importance just 00 always as far as I've seen, idk fix later.

	form.InstructionOP2 = "00"

	x, ok := registers.RegistersBin[strings.TrimSpace(
		strings.ToUpper(
			instNdDest[1],
		),
	)]

	if !ok {
		return nil, errors.New("Register error, invalid error")
	}

	form.DestinationRegister = x

	// [x2 now

	if !(strings.HasPrefix(strings.TrimSpace(insSlice[1]), OPEN_SQUARE_BRACKET)) {
		return nil, errors.New("Invalid string opening and closing")
	}

	baseRegi := strings.TrimSpace(insSlice[1])

	y, ok := registers.RegistersBin[strings.ToUpper(baseRegi)]

	if !ok {
		return nil, errors.New("Invalid base register")
	}

	form.BaseRegister = y

	if m := strings.TrimSpace(insSlice[2]); 
		!(strings.HasPrefix(m, HASHTAG)) && !(strings.HasSuffix(m, CLOSE_SQUARE_BRACKET)) {
		return nil, errors.New("Error with immediate value")
		}

	m := strings.Trim(strings.Trim(strings.TrimSpace(insSlice[2]), HASHTAG), CLOSE_SQUARE_BRACKET)

	immediate, err := strconv.Atoi(m)

	if err != nil {
		return nil, errors.New("Immediate value is not integer")
	}

	// don't hardcode
	if immediate > UPPER_BOUND_D_FORMAT || immediate < LOWER_BOUND {
		return nil, errors.New("Immediate value outs of bounds")
	} 

	bitString := strconv.FormatInt(int64(immediate), BASE_2)

	// copied from iformat.go, check that for more 
	bitString = fmt.Sprintf("%s%s", strings.Repeat(ZERO_APPEND, IMMEDIATE_STRING_LENGTH-len(bitString)), bitString)

	form.ImmediateValue = bitString

	return &form, nil
}

func (df *DFormat) ConvertToBinary() string {
	binary := df.InstructionOP + df.ImmediateValue + df.InstructionOP2 + df.BaseRegister + df.DestinationRegister 

	return binary
}
