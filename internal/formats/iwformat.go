package formats

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/fingernailz/assembler/internal/isa"
	"github.com/fingernailz/assembler/internal/registers"
)

type IWFormat struct {
	Opcode         string // 9
	ShiftImmediate string // 2
	MovImmediate   string // 16
	Register       string // 5
}

func IWCreate(instruction string) (*IWFormat, error) {
	instruction = strings.TrimSpace(instruction)
	ins, args, ok := strings.Cut(instruction, space)

	if !ok {
		panic("Error with instruction")
	}

	ins = strings.ToUpper(strings.TrimSpace(ins))
	insbin, ok := isa.Instructions[ins]

	if !ok {
		panic("Invalid instruction")
	}

	args = strings.ReplaceAll(args, space, "")
	argsSlice := strings.Split(args, comma)

	// lsl #4, does not include commma
	if len(argsSlice) != 3 {
		panic("Invalid set of arguemnts")
	}

	reg := strings.ToUpper(argsSlice[0])

	regbin, ok := registers.RegistersBin[reg]

	if !ok {
		panic("Error with registers")
	}

	if !strings.HasPrefix(argsSlice[1], "#") {
		panic("error")
	}

	imm := strings.Replace(argsSlice[1], "#", "", 1)
	immint, err := strconv.Atoi(imm)

	if err != nil {
		panic(err)
	}

	immbin := strconv.FormatInt(int64(immint), 2)
	immbin = fmt.Sprintf("%s%s", strings.Repeat("0", 16-len(immbin)), immbin)

	sft := argsSlice[2]

	if !strings.HasPrefix(strings.ToUpper(sft), "LSL#") {
		panic("error")
	}

	sft = strings.Replace(strings.ToUpper(sft), "LSL#", "", 1)
	sftint, err := strconv.Atoi(sft)

	if err != nil {
		panic(err)
	}

	if !(sftint == 0 || sftint == 16 || sftint == 32 || sftint == 48) {
		panic("invaid shift value")
	}

	sftstr := func() string {
		switch sftint {
		case 0:
			return "00"
		case 16:
			return "01"
		case 32:
			return "10"
		case 48:
			return "11"
		}
		return ""
	}()

	if sftstr == "" {
		panic("error with shift immidate")
	}

	form := IWFormat{
		Opcode:         insbin["op-code"],
		ShiftImmediate: sftstr,
		MovImmediate:   immbin,
		Register:       regbin,
	}

	return &form, nil
}

func (iw *IWFormat) ConvertToBinary() string {
	binary := iw.Opcode + iw.ShiftImmediate + iw.MovImmediate + iw.Register
	return binary
}
