package sources_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale/sources"
)

func asSourceError(err error, target **sources.SourceError) bool { return errors.As(err, target) }

func TestANPRSkipsRowsWithAnUnparseableCode(t *testing.T) {
	csv := "ID,DATAISTITUZIONE,DATACESSAZIONE,CODISTAT,CODCATASTALE,DENOMINAZIONE_IT,SIGLAPROVINCIA\n" +
		"1,1861-03-17,9999-12-31,058091,H501,Roma,RM\n" +
		"2,1861-03-17,9999-12-31,000000,ND,Nowhere,XX\n" +
		"3,1861-03-17,1928-01-01,000001,A001,Gone,AA\n"
	places, err := sources.ParseANPRComuni([]byte(csv))
	if err != nil {
		t.Fatal(err)
	}
	if len(places) != 2 {
		t.Fatalf("got %d places, want 2", len(places))
	}
	if _, open := places[0].ValidTo(); open {
		t.Error("H501 should be open-ended")
	}
	if to, ok := places[1].ValidTo(); !ok || to != (codicefiscale.Date{Year: 1928, Month: 1, Day: 2}) {
		t.Errorf("A001 ValidTo = %v, %v; want the day after the last valid day", to, ok)
	}
}

func TestANPRMissingColumnFails(t *testing.T) {
	_, err := sources.ParseANPRComuni([]byte("ID,CODCATASTALE\n1,H501\n"))
	var se *sources.SourceError
	if !errors.As(err, &se) || !strings.Contains(se.Reason, "DATAISTITUZIONE") {
		t.Fatalf("err = %v", err)
	}
}

func TestISTATSuppressedFirstRowPerCodeWinsAndBadRowsAreSkipped(t *testing.T) {
	page1 := `{"resultset":[
	 {"COD_CATASTO":"A156","COMUNE":"Albiano Magra","SIGLA_UTS":"MS","PRO_COM_T":"045001","DATA_INIZIO_AMMINISTRATIVA":"1923-01-01T00:00:00Z"},
	 {"COD_CATASTO":"A156","COMUNE":"Second","SIGLA_UTS":"MS","PRO_COM_T":"045002","DATA_INIZIO_AMMINISTRATIVA":"1923-01-01T00:00:00Z"},
	 {"COD_CATASTO":"bad","COMUNE":"X","DATA_INIZIO_AMMINISTRATIVA":"1923-01-01T00:00:00Z"},
	 {"COD_CATASTO":"A073","COMUNE":"Nodate","DATA_INIZIO_AMMINISTRATIVA":"soon"}]}`
	page2 := `{"resultset":[{"COD_CATASTO":"A073 ","COMUNE":"Agliate","SIGLA_UTS":"MB","PRO_COM_T":"","DATA_INIZIO_AMMINISTRATIVA":"1869-01-01T00:00:00Z"}]}`
	places, err := sources.ParseISTATSuppressedComuni([]byte(page1), []byte(page2))
	if err != nil {
		t.Fatal(err)
	}
	if len(places) != 2 || places[0].Name() != "Albiano Magra" || places[1].Name() != "Agliate" {
		t.Fatalf("places = %v", places)
	}
	if _, ok := places[1].(codicefiscale.DomesticBirthPlace).ISTATCode(); ok {
		t.Error("an empty PRO_COM_T should mean no ISTAT code")
	}
}

func TestISTATCountriesSplitsHistoricalAndSkipsBadRows(t *testing.T) {
	doc := `{"resultset":[
	 {"COD_AT":"Z113","ISO_3166_ALPHA3":"GIB","DENOMINAZIONE_IT":"Gibilterra","TIPO_PAESE":"Territorio"},
	 {"COD_AT":"Z135","ISO_3166_ALPHA3":"SUN","DENOMINAZIONE_IT":"URSS","TIPO_PAESE":"Stato storico"},
	 {"COD_AT":"","ISO_3166_ALPHA3":"XXX","DENOMINAZIONE_IT":"No code","TIPO_PAESE":"Stato"},
	 {"COD_AT":"Z999","ISO_3166_ALPHA3":"","DENOMINAZIONE_IT":"No iso","TIPO_PAESE":"Stato"}]}`
	c, err := sources.ParseISTATHistoricalCountries([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Current) != 1 || len(c.Historical) != 1 || c.Historical[0].Code().String() != "Z135" {
		t.Fatalf("got %v", c)
	}
}

func TestRetiredListSize(t *testing.T) {
	var domestic, foreign int
	for _, p := range sources.RetiredBirthPlaces() {
		if _, ok := p.(codicefiscale.DomesticBirthPlace); ok {
			domestic++
		} else {
			foreign++
		}
	}
	if domestic != 70 || foreign != 45 {
		t.Fatalf("domestic %d, foreign %d; want 70 and 45", domestic, foreign)
	}
}

func TestANPRSkipsAByteOrderMark(t *testing.T) {
	csv := "\xef\xbb\xbfDATAISTITUZIONE,DATACESSAZIONE,CODISTAT,CODCATASTALE,DENOMINAZIONE_IT,SIGLAPROVINCIA\n1861-03-17,9999-12-31,058091,H501,Roma,RM\n"
	places, err := sources.ParseANPRComuni([]byte(csv))
	if err != nil || len(places) != 1 {
		t.Fatalf("places = %v, err = %v", places, err)
	}
}
