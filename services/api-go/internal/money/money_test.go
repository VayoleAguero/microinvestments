package money

import (
	"errors"
	"math"
	"testing"
)

func TestParseValid(t *testing.T) {
	cases := map[string]Kopecks{
		"0":               0,
		"0.01":            1,
		"0.1":             10,
		"15":              1500,
		"15.0":            1500,
		"15.00":           1500,
		"15.5":            1550,
		"1200.50":         120050,
		"1000000.00":      MaxContribution,
		"1000000000.00":   MaxGoalTarget,
		"999999999999.99": MaxFormat,
	}
	for in, want := range cases {
		got, err := Parse(in)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
}

func TestParseInvalid(t *testing.T) {
	for _, in := range []string{
		"", " ", " 1.00", "1.00 ", "01.00", "00", "1.234", "1.", ".5", "1e3", "-1", "+1",
		"1,00", "NaN", "Infinity", "0x10", "1000000000000", "1 000", "１", "1.0\n",
	} {
		if got, err := Parse(in); !errors.Is(err, ErrFormat) {
			t.Errorf("Parse(%q) = %d, %v; want ErrFormat", in, got, err)
		}
	}
}

func TestString(t *testing.T) {
	cases := map[Kopecks]string{
		0:             "0.00",
		1:             "0.01",
		10:            "0.10",
		1500:          "15.00",
		120050:        "1200.50",
		MaxFormat:     "999999999999.99",
		-5:            "-0.05",
		-120050:       "-1200.50",
		math.MinInt64: "-92233720368547758.08",
		math.MaxInt64: "92233720368547758.07",
	}
	for in, want := range cases {
		if got := in.String(); got != want {
			t.Errorf("Kopecks(%d).String() = %q; want %q", int64(in), got, want)
		}
	}
}

func TestRoundTripNormalizes(t *testing.T) {
	for in, want := range map[string]string{"15": "15.00", "15.0": "15.00", "15.5": "15.50", "0": "0.00"} {
		k, err := Parse(in)
		if err != nil {
			t.Fatal(err)
		}
		if k.String() != want {
			t.Errorf("%q -> %q; want %q", in, k.String(), want)
		}
	}
}

func TestContributionLimits(t *testing.T) {
	for in, ok := range map[string]bool{"0.00": false, "0.01": true, "1000000.00": true, "1000000.01": false} {
		k, err := Parse(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := k.InRange(MinContribution, MaxContribution); got != ok {
			t.Errorf("contribution %q in range = %v; want %v", in, got, ok)
		}
	}
	for in, ok := range map[string]bool{"0.99": false, "1.00": true, "1000000000.00": true, "1000000000.01": false} {
		k, err := Parse(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := k.InRange(MinGoalTarget, MaxGoalTarget); got != ok {
			t.Errorf("goal target %q in range = %v; want %v", in, got, ok)
		}
	}
}

func TestParseOut(t *testing.T) {
	if k, err := ParseOut("201.00"); err != nil || k != 20100 {
		t.Fatalf("ParseOut = %d, %v", k, err)
	}
	for _, in := range []string{"201", "201.0", "201.000", "-1.00", "1e2", ""} {
		if _, err := ParseOut(in); !errors.Is(err, ErrFormat) {
			t.Errorf("ParseOut(%q): want ErrFormat, got %v", in, err)
		}
	}
}

func TestParseTotal(t *testing.T) {
	for in, want := range map[string]Kopecks{"0.00": 0, "4500.00": 450000, "99999999999999.99": 9_999_999_999_999_999} {
		if got, err := ParseTotal(in); err != nil || got != want {
			t.Errorf("ParseTotal(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"0", "1.5", "", "-1.00", "100000000000000.00", "01.00"} {
		if _, err := ParseTotal(in); !errors.Is(err, ErrFormat) {
			t.Errorf("ParseTotal(%q): want ErrFormat, got %v", in, err)
		}
	}
}

func TestAddOverflow(t *testing.T) {
	if s, err := Add(100, 250); err != nil || s != 350 {
		t.Fatalf("Add = %d, %v", s, err)
	}
	if _, err := Add(math.MaxInt64, 1); !errors.Is(err, ErrOverflow) {
		t.Fatalf("want overflow, got %v", err)
	}
	if _, err := Add(math.MinInt64, -1); !errors.Is(err, ErrOverflow) {
		t.Fatalf("want overflow, got %v", err)
	}
}
