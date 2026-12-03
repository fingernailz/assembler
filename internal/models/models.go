package models

type ISA map[string]map[string]string // bad romance
type Registers map[string]string

// this is for all the formats
type Instruction interface {
	ConvertToBinary() string
}
