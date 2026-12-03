package codicefiscale_test

import (
	"encoding/json"
	"errors"
	"testing"

	cf "github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

func mustParse(t *testing.T, s string) cf.CodiceFiscale {
	t.Helper()
	c, err := cf.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestJSONRoundTripOfValueTypes(t *testing.T) {
	type doc struct {
		CF      cf.CodiceFiscale  `json:"cf"`
		Place   cf.BirthPlaceCode `json:"place"`
		Country cf.CountryCode    `json:"country"`
		Date    cf.Date           `json:"date"`
		Gender  cf.Gender         `json:"gender"`
	}
	place, _ := cf.ParseBirthPlaceCode("H501")
	country, _ := cf.ParseCountryCode("FRA")
	in := doc{mustParse(t, "RSSMRA80A01H501U"), place, country, cf.Date{Year: 1980, Month: 1, Day: 1}, cf.Female}
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"cf":"RSSMRA80A01H501U","place":"H501","country":"FRA","date":"1980-01-01","gender":"F"}`
	if string(data) != want {
		t.Fatalf("got %s\nwant %s", data, want)
	}
	var out doc
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if out != in {
		t.Fatalf("round trip: got %+v, want %+v", out, in)
	}
}

func TestUnmarshalNormalizesLikeParse(t *testing.T) {
	var c cf.CodiceFiscale
	if err := json.Unmarshal([]byte(`" rssmra80a01h501u "`), &c); err != nil {
		t.Fatal(err)
	}
	if c.String() != "RSSMRA80A01H501U" {
		t.Fatalf("got %q", c)
	}
}

func TestUnmarshalRejectsInvalidInput(t *testing.T) {
	var c cf.CodiceFiscale
	if err := json.Unmarshal([]byte(`"NOTACODE"`), &c); !errors.Is(err, cf.ErrInvalidCodiceFiscale) {
		t.Fatalf("codice fiscale: %v", err)
	}
	if err := json.Unmarshal([]byte(`42`), &c); err == nil {
		t.Fatal("a number must be rejected")
	}
	if c != (cf.CodiceFiscale{}) {
		t.Fatal("failed decode must leave the value unchanged")
	}
	var p cf.BirthPlaceCode
	if err := json.Unmarshal([]byte(`"HH01"`), &p); !errors.Is(err, cf.ErrInvalidBirthPlaceCode) {
		t.Fatalf("birthplace code: %v", err)
	}
	var k cf.CountryCode
	if err := json.Unmarshal([]byte(`"FR"`), &k); !errors.Is(err, cf.ErrInvalidCountryCode) {
		t.Fatalf("country code: %v", err)
	}
	var d cf.Date
	if err := json.Unmarshal([]byte(`"1980-02-30"`), &d); err == nil {
		t.Fatal("impossible date must be rejected")
	}
	var g cf.Gender
	if err := json.Unmarshal([]byte(`"X"`), &g); err == nil {
		t.Fatal("unknown gender must be rejected")
	}
}

func TestMarshalRefusesZeroValues(t *testing.T) {
	for name, v := range map[string]any{
		"CodiceFiscale": cf.CodiceFiscale{}, "BirthPlaceCode": cf.BirthPlaceCode{},
		"CountryCode": cf.CountryCode{}, "Gender": cf.Gender(0), "Date": cf.Date{},
	} {
		if _, err := json.Marshal(v); err == nil {
			t.Errorf("%s: zero value was encoded", name)
		}
	}
}

func TestBirthPlaceJSONShapeMatchesRust(t *testing.T) {
	code, _ := cf.ParseBirthPlaceCode("H501")
	to := cf.Date{Year: 2000, Month: 2, Day: 3}
	dom, err := cf.NewDomesticBirthPlace(code, "ROMA", "RM", "058091", cf.Date{Year: 1992, Month: 4, Day: 4}, nil)
	if err != nil {
		t.Fatal(err)
	}
	fcode, _ := cf.ParseBirthPlaceCode("Z110")
	country, _ := cf.ParseCountryCode("FRA")
	foreign, err := cf.NewForeignBirthPlace(fcode, "FRANCIA <&>", country, cf.Date{Year: 1900, Month: 1, Day: 1}, &to)
	if err != nil {
		t.Fatal(err)
	}
	old, _ := cf.NewDomesticBirthPlaceWithoutISTAT(code, "X", "RM", cf.Date{Year: 1900, Month: 1, Day: 1}, nil)

	cases := []struct {
		place cf.BirthPlace
		want  string
	}{
		{dom, `{"type":"domestic","code":"H501","name":"ROMA","province":"RM","istat_code":"058091","valid_from":"1992-04-04","valid_to":null}`},
		{foreign, `{"type":"foreign","code":"Z110","name":"FRANCIA <&>","country_code":"FRA","valid_from":"1900-01-01","valid_to":"2000-02-03"}`},
		{old, `{"type":"domestic","code":"H501","name":"X","province":"RM","istat_code":null,"valid_from":"1900-01-01","valid_to":null}`},
	}
	for _, c := range cases {
		// MarshalJSON is called directly: json.Marshal would additionally
		// HTML-escape the output, which is the same document in other bytes.
		data, err := c.place.(json.Marshaler).MarshalJSON()
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != c.want {
			t.Errorf("got  %s\nwant %s", data, c.want)
		}
		back, err := cf.UnmarshalBirthPlace(data)
		if err != nil {
			t.Fatal(err)
		}
		if back != c.place {
			t.Errorf("round trip: got %+v, want %+v", back, c.place)
		}
	}
}

func TestBirthPlaceJSONRejectsInvalidRecords(t *testing.T) {
	bad := []string{
		`{"type":"island","code":"H501"}`,
		`{"code":"H501","name":"X","province":"RM","valid_from":"1900-01-01"}`,
		`{"type":"domestic","code":"nope","name":"X","province":"RM","valid_from":"1900-01-01"}`,
		`{"type":"domestic","code":"H501","name":"X","province":"RM","valid_from":"1900-13-01"}`,
		`{"type":"foreign","code":"Z110","name":"X","valid_from":"1900-01-01"}`,
		`{"type":"foreign","code":"Z110","name":"X","country_code":"","valid_from":"1900-01-01"}`,
		`[]`,
	}
	for _, s := range bad {
		if _, err := cf.UnmarshalBirthPlace([]byte(s)); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
	var f cf.ForeignBirthPlace
	if err := json.Unmarshal([]byte(`{"type":"domestic","code":"H501","name":"X","province":"RM","valid_from":"1900-01-01"}`), &f); err == nil {
		t.Error("a domestic record decoded into a ForeignBirthPlace")
	}
}

func TestLenientJSON(t *testing.T) {
	var l cf.Lenient
	if err := json.Unmarshal([]byte(`"RSSMRA80A01H501U"`), &l); err != nil || !l.Valid {
		t.Fatalf("valid: %+v %v", l, err)
	}
	if data, _ := json.Marshal(l); string(data) != `"RSSMRA80A01H501U"` {
		t.Fatalf("got %s", data)
	}
	if err := json.Unmarshal([]byte(`null`), &l); err != nil || l.Valid {
		t.Fatalf("null: %+v %v", l, err)
	}
	if data, _ := json.Marshal(l); string(data) != `null` {
		t.Fatalf("got %s", data)
	}
	if err := json.Unmarshal([]byte(`"bad"`), &l); err == nil {
		t.Fatal("an invalid string must be rejected")
	}
}

func TestMarshalRefusesDatesOutsideFourDigitYears(t *testing.T) {
	for _, d := range []cf.Date{
		{Year: 10000, Month: 1, Day: 1},
		{Year: -1, Month: 1, Day: 1},
	} {
		if data, err := json.Marshal(d); err == nil {
			t.Errorf("%+v was encoded as %s", d, data)
		}
	}
	if data, err := json.Marshal(cf.Date{Year: 9999, Month: 12, Day: 31}); err != nil || string(data) != `"9999-12-31"` {
		t.Errorf("9999-12-31: got %s, %v", data, err)
	}
}

func TestBirthPlaceRecordsRefuseToMarshalWhenZero(t *testing.T) {
	for name, v := range map[string]json.Marshaler{
		"DomesticBirthPlace": cf.DomesticBirthPlace{},
		"ForeignBirthPlace":  cf.ForeignBirthPlace{},
	} {
		if _, err := v.MarshalJSON(); !errors.Is(err, cf.ErrZeroValue) {
			t.Errorf("%s: got %v, want ErrZeroValue", name, err)
		}
	}
}

func TestBirthPlaceJSONTypeTagMustMatchTheTarget(t *testing.T) {
	foreign := `{"type":"foreign","code":"Z110","name":"X","province":"RM","valid_from":"1900-01-01"}`
	var d cf.DomesticBirthPlace
	if err := json.Unmarshal([]byte(foreign), &d); err == nil {
		t.Error("a foreign record decoded into a DomesticBirthPlace")
	}
}
