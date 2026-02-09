package sqrt

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func almostEqual(v1, v2 float64) bool {
	return Abs(v1-v2) <= 0.001
}

func TestSimple(t *testing.T) {
	val, err := Sqrt(2)

	if err != nil {
		t.Fatalf("error in calculation - %s", err)
	}

	if !almostEqual(val, 1.414214) {
		t.Fatalf("bad value - %f", val)
	}

}

type testCase struct {
	value    float64
	expected float64
}

func TestMany(t *testing.T) {

	// read test cases from csv file
	testCases, err := loadSqrtCases(t)
	if err != nil {
		t.Fatalf("failed to load test cases: %s", err)
	}

	for _, tc := range testCases {

		t.Run(fmt.Sprintf("%f", tc.value), func(t *testing.T) {
			out, err := Sqrt(tc.value)
			if err != nil {
				t.Fatalf("error in calculation for value %f - %s", tc.value, err)
			}

			if !almostEqual(out, tc.expected) {
				t.Fatalf("bad value: got %f, want %f", out, tc.expected)
			}
		})
	}
}

func loadSqrtCases(t *testing.T) ([]testCase, error) {
	file, err := os.Open("sqrt_cases.csv")
	if err != nil {
		return nil, fmt.Errorf("failed to open test cases file: %w", err)
	}
	require.NoError(t, err)
	defer file.Close()

	var cases []testCase
	reader := csv.NewReader(file)

	for {
		record, err := reader.Read()

		if err == io.EOF {

			break
		}
		require.NoError(t, err)

		val, err := strconv.ParseFloat(record[0], 64)
		require.NoError(t, err)
		expected, err := strconv.ParseFloat(record[1], 64)
		require.NoError(t, err)
		tc := testCase{
			value:    val,
			expected: expected,
		}
		cases = append(cases, tc)
	}

	return cases, nil
}
