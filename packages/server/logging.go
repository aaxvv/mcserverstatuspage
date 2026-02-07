package server

import (
	"fmt"
	"os"
	"time"

	"github.com/fatih/color"
)

func Log(formatStr string, args ...any) {
	fmt.Fprintf(os.Stderr, "%s | %s\n", color.MagentaString(time.Now().Format(time.DateTime)), fmt.Sprintf(formatStr, args...))
}

func LogErr(formatStr string, args ...any) {
	fmt.Fprintf(os.Stderr, "%s | %s\n", color.MagentaString(time.Now().Format(time.DateTime)), color.RedString(formatStr, args...))
}
