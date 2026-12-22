package sources

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"wildfolio/internal/domain"
)

// PlantAtlas is where Plant Atlas 2020 publishes its months, with the SHA-256
// of the file the guide is made from.
const (
	PlantAtlas    = "https://zenodo.org/api/records/11092846/files/PA2020_PhenologyData.zip/content"
	PlantAtlasSum = "f93eb437407602b2b43381461d94ba0f083b00dce6efac8f5beab4defbb3eeea"
)

const (
	namesFile  = "PA2020_PhenologyData/nameLookup.csv"
	monthsFile = "PA2020_PhenologyData/phenology.csv"
	notGiven   = "NA"
)

// ErrPlants is a Plant Atlas file that is not the one the guide is made from.
var ErrPlants = errors.New("the Plant Atlas file")

// PlantMonths are when a plant flowers and is in leaf.
type PlantMonths struct{ Flowering, Leaf domain.Months }

// ReadPlants reads the months of every plant by scientific name from the
// archive, whose SHA-256 must be sum.
func ReadPlants(archive []byte, sum string) (map[string]PlantMonths, error) {
	if got := sha256.Sum256(archive); hex.EncodeToString(got[:]) != sum {
		return nil, fmt.Errorf("%w: its SHA-256 is %x, not %s", ErrPlants, got, sum)
	}
	z, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrPlants, err)
	}
	named, err := table(z, namesFile, "ddbidOrig", "canonical")
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, row := range named {
		names[row[0]] = row[1]
	}
	rows, err := table(z, monthsFile, "ddbid", "phenFlowerStart", "phenFlowerEnd", "phenLeafStart", "phenLeafEnd")
	if err != nil {
		return nil, err
	}
	out := map[string]PlantMonths{}
	for _, row := range rows {
		flowering, err := span(row[1], row[2])
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %v", ErrPlants, names[row[0]], err)
		}
		leaf, err := span(row[3], row[4])
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %v", ErrPlants, names[row[0]], err)
		}
		out[names[row[0]]] = PlantMonths{Flowering: flowering, Leaf: leaf}
	}
	return out, nil
}

func span(first, last string) (domain.Months, error) {
	if first == notGiven || last == notGiven {
		return domain.Months{}, nil
	}
	month := func(s string) (domain.Month, error) {
		m, err := strconv.Atoi(s)
		if err == nil && (m < 1 || m > domain.Year) {
			err = fmt.Errorf("%q is no month", s)
		}
		return domain.Month(m - 1), err
	}
	from, err := month(first)
	if err != nil {
		return domain.Months{}, err
	}
	to, err := month(last)
	if err != nil {
		return domain.Months{}, err
	}
	return domain.Span(from, to), nil
}

// table is the named columns of every row of a file.
func table(z *zip.Reader, name string, columns ...string) ([][]string, error) {
	f, err := z.Open(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrPlants, err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil || len(rows) == 0 {
		return nil, fmt.Errorf("%w: %s: %d rows, %v", ErrPlants, name, len(rows), err)
	}
	places := make([]int, len(columns))
	for i, c := range columns {
		if places[i] = slices.Index(rows[0], c); places[i] < 0 {
			return nil, fmt.Errorf("%w: %s has no column %s", ErrPlants, name, c)
		}
	}
	out := make([][]string, len(rows)-1)
	for i, row := range rows[1:] {
		for _, p := range places {
			out[i] = append(out[i], row[p])
		}
	}
	return out, nil
}
