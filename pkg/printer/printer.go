package printer

import (
	"fmt"
	"os"
)

// Printer STDOUTプリンター
type Printer struct {
	writer *os.File
}

// NewPrinter 新しいプリンターを作成
func NewPrinter() *Printer {
	return &Printer{
		writer: os.Stdout,
	}
}

// PrintLawNumbers 法令番号を標準出力に書き出す（1行1法令番号）
func (p *Printer) PrintLawNumbers(lawNumbers []string) error {
	for _, number := range lawNumbers {
		if _, err := fmt.Fprintln(p.writer, number); err != nil {
			return fmt.Errorf("出力エラー: %w", err)
		}
	}
	return nil
}
