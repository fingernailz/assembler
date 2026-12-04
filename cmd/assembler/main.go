package main

import (
	"log"

	"github.com/fingernailz/assembler/internal/assembler"
)

// basic main
func main() {
	asm := assembler.NewAssember("what.asm")
	log.Println(asm.Assemble())
}
