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

/*
	we allocate 64 bits for the label and 32 bits for normal instructiosn
*/

type Assembler struct {
	//privating this
	fileName    string //along with the extension
	SymbolTable map[string]int

	// stores the well instructions, instructionstable is a better name but lets go with something new
	// lol its just a array not a table
	StatementTable   []string // I hope this is fine, dk what else data structrue to use for fix later ig????/
	InstructionArray []string // all the lines
	finalString      string
}

func (asm *Assembler) readFile() {

	data, err := os.ReadFile(asm.fileName)

	if err != nil {
		panic(err)
	}

	stringData := string(data)

	splitStringData := strings.Split(stringData, NEW_LINE)

	asm.InstructionArray = splitStringData
}

// idk what I have to name this function as!!!!
// naming aside what does this do?
// pass 1, goes checks and creates the statement table and SymbolTable
// instruction array is used just for seperating the lines
// todo: decouple the functions
// this acutally builds the symbol table and the proper instruction array
func (asm *Assembler) syntaxChecker() {
	var locationCounter int = 0

	programArray := asm.InstructionArray

	if len(programArray) == 0 {
		panic("error with program error")
	}

	// Idk looks like black magic
	for _, line := range programArray {

		//strip the line of SPACEs first
		line = strings.TrimSpace(line)

		//idk why but doing it anyways

		if line == EMPTY_STRING {
			continue
		}

		// for having a valid label shoudl I need to follow literal naming convention or something else?
		// as of now I will just see if the label is not named after any instruction, ends with : and is not repeated again via the symbol table

		//change the hard coded value to a const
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
		panic("error: empty string and data")
	}

	return &Assembler{
		fileName:         filename,
		InstructionArray: nil,
	}
}

// same as CreateAssemblerServer but for serer
func CreateAssemblerServer(data []string) *Assembler {

	if len(data) == 0 {
		return nil
	}

	return &Assembler{
		InstructionArray: data,
		fileName:         EMPTY_STRING,
	}
}

// the main function of the assembler
// instead of file name saving file pointer is better
func (asm *Assembler) Assemble() string {

	asm.readFile() // reads the file, create a base instruction array that has not been checked
	asm.syntaxChecker() // pass 1, goes through the instruction array and verifies syntax, creates a proper instruction array along with symbol table that contains labels and other stuff
	asm.pass2() // pass 2, final pass that builds the binary output and stores it in Assembler.finalString

	return asm.finalString
}
