package internal

import (
	"engine/modules/console"
	"fmt"
	"strings"
)

type service struct {
	permanent          *strings.Builder
	previousDrawnLines int
	toPrint            string
	print              func(string)
}

func NewConsole() console.Service {
	return &service{
		permanent:          &strings.Builder{},
		previousDrawnLines: 0,
		print:              func(s string) { print(s) },
	}
}

func clearCurrentLine() string { return "\033[2K" }
func goToPreviousLine() string { return "\033[1A" }

func (console *service) Disable() {
	console.print = func(s string) {}
}
func (console *service) PrintPermanent(text string) {
	fmt.Fprintf(console.permanent, "%s\n", text)
}

func (console *service) Print(text string) {
	console.toPrint += text
}

func (console *service) Flush() {
	var builder strings.Builder
	builder.WriteString(clearCurrentLine())
	for i := 0; i < console.previousDrawnLines; i++ {
		builder.WriteString(goToPreviousLine() + clearCurrentLine())
	}
	flushed := builder.String()
	console.print(flushed + console.permanent.String() + console.toPrint)
	console.permanent.Reset()
	console.previousDrawnLines = strings.Count(console.toPrint, "\n")
	console.toPrint = ""
}
