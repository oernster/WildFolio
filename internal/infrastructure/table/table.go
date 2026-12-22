// Package table writes the journal's copy: a CSV file whole or not at all.
package table

import (
	"bytes"
	"encoding/csv"

	"remarkablepro-common/infrastructure/atomic"
)

// File is where a copy is written, one taking the place of the last.
type File string

// Copy writes rows and answers where they are.
func (f File) Copy(rows [][]string) (string, error) {
	var out bytes.Buffer
	if err := csv.NewWriter(&out).WriteAll(rows); err != nil {
		return "", err
	}
	return string(f), atomic.Write(string(f), out.Bytes())
}
