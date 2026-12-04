package formats

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/fingernailz/assembler/internal/registers"
)

var (
	LOCATION_STRING_LENGTH = 26
)

/*
B exec
*/

type BFormat struct {
	Opcode string // 6 bits
	Location string // 26 bits
}

func BFCreate(instruction string, labelTable *map[string]int) (*BFormat, error) {
	instruction = strings.TrimSpace(instruction)

	insSlice := strings.Split(instruction, ",")

	if len(insSlice) != 2 {
		return nil, errors.New("Syntax error")		
	}	

	val, ok := (*labelTable)[strings.TrimSpace(insSlice[1])]

	if !ok {
		return nil, errors.New("Invalid label")
	}

	reg, ok := registers.RegistersBin[strings.TrimSpace(insSlice[0])]

	if !ok {
		return nil, errors.New("Invalid instruction")
	}
	
	loc := strconv.FormatInt(int64(val), 2) // convert to binary (base 2)


	loc = fmt.Sprintf("%s%s%s",reg,  strings.Repeat(ZERO_APPEND, LOCATION_STRING_LENGTH - len(loc)), loc)

	form := BFormat{
		Opcode: reg,
		Location: loc,
	}

	return &form, nil
}

func (bf *BFormat) ConvertToBinary() string {
	binary := bf.Opcode + bf.Location

	return binary
}
