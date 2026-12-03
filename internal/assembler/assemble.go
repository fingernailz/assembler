package assembler

import (
	"os"
	"strings"

	"github.com/fingernailz/assembler/internal/formats"
	"github.com/fingernailz/assembler/internal/isa"
)

// todo: convert the constants to upper case
const (
	LABLE_SUFFIX string = ":"
	NEW_LINE     string = "\n"
	SPACE        string = " "
	EMPTY_STRING string = ""
)

type Assembler struct {
	SymbolTable map[string]int // contains label and other useful symbols
	InstructionArray []string  // contains the first split codebase that has not been checked
	StatementTable   []string  // the lines that were checked for syntax errors
	finalString      string // final binary output
}

// builds the symbol table and checks for syntax errors
func (asm *Assembler) syntaxChecker() {
	var locationCounter int = 0

	programArray := asm.InstructionArray

	if len(programArray) == 0 {
		panic("error with program error")
	}

	for _, line := range programArray {

		//strip the line of SPACEs first
		line = strings.TrimSpace(line)

		// not sure if this does anything
		if line == EMPTY_STRING {
			continue
		}

		// for having a valid label shoudl I need to follow literal naming convention or something else?
		// as of now I will just see if the label is not named after any instruction, ends with : and is not repeated again via the symbol table

		if !strings.HasSuffix(line, LABLE_SUFFIX) {
			asm.StatementTable = append(asm.StatementTable, line)
			locationCounter++
			continue
		}

		// redundency label
		if _, ok := asm.SymbolTable[line]; /*isnt this supposed to be ok not !ok?*/ !ok {
			panic("same label has been ridden twice")
		}

		// something like "asd DFdf:" should throw error and "adf :" should not idk how to do this, lets rawdog this
		if xs := strings.Split(line, SPACE); len(xs) != 1 && xs[1] != LABLE_SUFFIX {
			panic("errors name that I couldnt explain")
		}

		//checks if the word is an instruction from the isa package
		label := strings.TrimRight(line, LABLE_SUFFIX)

		if _, ok := isa.Instructions[label]; ok {
			panic("The label is an instruction")
		}

		// the label will point towards the next insturction but we don't update the locationcounter itself if we find a valid label
		asm.SymbolTable[label] = locationCounter + 1

	}

}

//labels are not encoded in machine code, we go to the next insturction present in the label
// for jumps. fix this in the function

// again lol find perfect or smoewhat perfect name
// aside from naming it pass2, right now it implies the second pass that creates the final binary
func (asm *Assembler) pass2() {
	// creatformats returns a new type that holds all the instructions's pointer sturct
	// prob wrong, not sure whats happening, we are passing the symbol table's pointer
	// the same pointer is saved in NewTyep
	// new type has []models.Instruction that has ConvertToBinary function so makes snese
	// there is no need for passing the symbol table,
	// symtb is for formats that need labels, those are stored there
	finalIns, err := formats.CreateFormats(asm.StatementTable, &asm.SymbolTable)

	if err != nil {
		panic(err)
	}

	var outputBinary strings.Builder
	var temp string

	for _, y := range finalIns.InstructionSet {
		temp = y.ConvertToBinary()
		outputBinary.WriteString(temp) // for loop wrt += is inefficient itseems idk chekc later
	}

	// removing the return type and storing the binary in Assembler
	asm.finalString = outputBinary.String()
}

// Run this to create an assembler
func NewAssember(filename string) *Assembler {

	if filename == EMPTY_STRING {
		panic("Empty file name")
	}

	data, err := os.ReadFile(filename) // reads the complete thing and closes the file

	if err != nil {
		panic(err)
	}

	// []byte to string
	splitStringData := strings.Split(string(data), NEW_LINE)

	asm := Assembler{}
	asm.InstructionArray = splitStringData

	return &asm
}

// same as CreateAssemblerServer but for serer
/*
func CreateAssemblerServer(data []string) *Assembler {

	if len(data) == 0 {
		return nil
	}

	return &Assembler{
		InstructionArray: data,
		fileName:         EMPTY_STRING,
	}
}
*/
// the main function of the assembler
// instead of file name saving file pointer is better
func (asm *Assembler) Assemble() string {

	asm.syntaxChecker() // pass 1, goes through the instruction array and verifies syntax, creates a proper instruction array along with symbol table that contains labels and other stuff
	asm.pass2() // pass 2, final pass that builds the binary output and stores it in Assembler.finalString

	return asm.finalString
}
