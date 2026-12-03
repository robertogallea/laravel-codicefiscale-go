package sources

import "github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"

// The fixed list of retired birthplace codes no downloadable source carries
// (ADR-0004), copied from the PHP package's RetiredBirthPlaces (3.3.0) in the
// same order. It is a closed set of historical facts: an entry leaves the list
// once a source carries its code.
//
// Country codes follow ADR-0005: a retired code of a country that still exists
// takes that country's current code; a ceased entity with its own former ISO
// alpha-3 code takes that code; otherwise the code of the state the territory
// belongs to today. Foreign eras are maximally wide from 1900-01-01, domestic
// eras from 1861-03-17, both open-ended, so every entry is always attributable.

// retiredDomestic is code, name, province.
var retiredDomestic = [...]struct{ code, name, province string }{
	{"B930", "CA' SANTO SPIRITO DELLA BAINSIZZA", "GO"},
	{"G380", "PAUGNANO", "PL"},
	{"H237", "RUPINGRANDE", "TS"},
	{"M306", "COLLE ISARCO", "BZ"},
	{"F554", "MONTEMAGGIORE", "PU"},
	{"M222", "CANALE", "CN"},
	{"M219", "BONO", "SS"},
	{"A362", "ARCAGNANO", "MI"},
	{"M205", "ZUNICO", "MI"},
	{"I149", "SAN SAVINO", "CR"},
	{"C026", "CASCINE", "CR"},
	{"D904", "GANDINI", "CR"},
	{"D979", "GERE DEL PESCE", "CR"},
	{"I966", "STRACONDOLO", "CR"},
	{"M224", "CASANOVA DEL MORBASCO", "CR"},
	{"M252", "CREDERA CON ROVERETO", "CR"},
	{"C042", "CASTAGNATE OLONA", "VA"},
	{"E383", "JERAGO", "VA"},
	{"E384", "JERAGO CON BESNATE", "VA"},
	{"F684", "MONTONATE", "VA"},
	{"G501", "PESSANO", "MI"},
	{"D129", "CRANA", "VB"},
	{"D178", "CRODO MOZZIO", "VB"},
	{"H051", "PRESTINONE", "VB"},
	{"I366", "SANTO STEFANO AL MARE CON CASTELLARO", "IM"},
	{"L600", "VALLECROSIA CON SAN BIAGIO DELLA CIMA", "IM"},
	{"E005", "GHILARZA-ABBASANTA", "OR"},
	{"E097", "GORIANO VALLI", "AQ"},
	{"I055", "SAN NICANDRO D'AQUILA", "AQ"},
	{"D687", "FOPPA", "PV"},
	{"M215", "BALBIDO", "TN"},
	{"M216", "BALLINO", "TN"},
	{"M217", "BARCESINO", "TN"},
	{"M218", "BONDONE STORO", "TN"},
	{"M220", "BRANCOLINO", "TN"},
	{"M221", "BRUSINO", "TN"},
	{"M223", "CARES", "TN"},
	{"M225", "CASTELPIETRA", "TN"},
	{"M226", "CAVRASTO", "TN"},
	{"M227", "COMIGHELLO", "TN"},
	{"M228", "DASINDO", "TN"},
	{"M229", "DUVREDO", "TN"},
	{"M230", "FAVRIO", "TN"},
	{"M231", "GODENZO", "TN"},
	{"M232", "LAGUNA MUSTE'", "TN"},
	{"M233", "LARIDO", "TN"},
	{"M234", "LASES", "TN"},
	{"M235", "LONA", "TN"},
	{"M236", "MADICE", "TN"},
	{"M237", "MALA", "TN"},
	{"M238", "MENAS", "TN"},
	{"M239", "MONTEVACCINO", "TN"},
	{"M240", "ORTISE'", "TN"},
	{"M241", "POIA", "TN"},
	{"M242", "RANGO", "TN"},
	{"M243", "RONCHI DI ALA", "TN"},
	{"M244", "SACCO", "TN"},
	{"M245", "SAVIGNANO", "TN"},
	{"M246", "STRAVINO", "TN"},
	{"M247", "TIGNERONE", "TN"},
	{"M248", "VARANO", "TN"},
	{"M249", "VIGO CAVEDINE", "TN"},
	{"M250", "VIGO LOMASO", "TN"},
	{"M251", "VILLAMONTAGNA", "TN"},
	{"A141", "ALBARO VESCOVA", "PL"},
	{"H993", "SAN MARTINO IN VALLE", "PL"},
	{"D507", "FASANA", "PL"},
	{"M296", "PIEMONTE D'ISTRIA", "PL"},
	{"M293", "VEGLIA", "FU"},
	{"M310", "SEBENICO", "ZA"},
}

// retiredForeign is code, name, ISO alpha-3.
var retiredForeign = [...]struct{ code, name, country string }{
	{"Z136", "GEORGIA", "GEO"},
	{"Z137", "ARMENIA", "ARM"},
	{"Z141", "AZERBAIGIAN", "AZE"},
	{"Z142", "KIRGHIZISTAN", "KGZ"},
	{"Z143", "UZBEKISTAN", "UZB"},
	{"Z147", "TAGIKISTAN", "TJK"},
	{"Z151", "TURKMENISTAN", "TKM"},
	{"Z152", "KAZAKISTAN", "KAZ"},
	{"Z230", "MALAYSIA", "MYS"},
	{"Z239", "SIKKIM", "SKM"},
	{"Z244", "VIETNAM DEL SUD", "VNM"},
	{"Z245", "VIETNAM DEL NORD", "VDR"},
	{"Z346", "TERRITORIO FRANCESE DEGLI AFAR E DEGLI ISSA", "AFI"},
	{"Z517", "PANAMA ZONA DEL CANALE", "PCZ"},
	{"Z712", "MIDWAY (ISOLE)", "MID"},
	{"Z124", "NORMANNE (ISOLE) O ISOLE DEL CANALE", "GBR"},
	{"Z201", "ARABIA MERIDIONALE FEDERAZIONE", "YEM"},
	{"Z202", "ARABIA MERIDIONALE PROTETTORATO", "YEM"},
	{"Z218", "GAZA (TERRITORIO DI)", "PSE"},
	{"Z238", "RYUKYU (ISOLE)", "JPN"},
	{"Z303", "BASUTOLAND-SUD AFRICA BRITANNICO", "LSO"},
	{"Z304", "BECIUANIA-SUD AFRICA BRITANNICO", "BWA"},
	{"Z323", "IFNI", "MAR"},
	{"Z350", "TANGANICA", "TZA"},
	{"Z362", "SAHARA MERIDIONALE", "ESH"},
	{"Z363", "SAHARA SETTENTRIONALE", "ESH"},
	{"Z364", "BOPHUTHATSWANA", "ZAF"},
	{"Z365", "TRANSKEI", "ZAF"},
	{"Z367", "CISKEI", "ZAF"},
	{"Z500", "ANTILLE BRITANNICHE", "GBR"},
	{"Z521", "ANTILLE BRITANNICHE", "GBR"},
	{"Z701", "CAROLINE (ISOLE)", "FSM"},
	{"Z707", "IRIAN OCCIDENTALE", "IDN"},
	{"Z708", "MACQUARIE (ISOLE)", "AUS"},
	{"Z721", "ISOLE CILENE (PASQUA E SALA Y GOMEZ)", "CHL"},
	{"Z800", "DIPENDENZE CANADESI", "CAN"},
	{"Z801", "DIPENDENZE NORVEGESI ARTICHE", "NOR"},
	{"Z802", "DIPENDENZE SOVIETICHE", "RUS"},
	{"Z900", "DIPENDENZE AUSTRALIANE", "AUS"},
	{"Z901", "DIPENDENZE BRITANNICHE", "GBR"},
	{"Z902", "DIPENDENZE FRANCESI", "FRA"},
	{"Z903", "DIPENDENZE NEOZELANDESI", "NZL"},
	{"Z904", "DIPENDENZE NORVEGESI ANTARTICHE", "NOR"},
	{"Z905", "DIPENDENZE STATUNITENSI", "USA"},
	{"Z906", "DIPENDENZE SUDAFRICANE", "ZAF"},
}

// RetiredBirthPlaces returns every retired birthplace code, domestic first,
// then foreign, each in the PHP list's order. A dataset build always adds them
// (ADR-0004); a downloaded source carrying the same code wins.
func RetiredBirthPlaces() []codicefiscale.BirthPlace {
	places := make([]codicefiscale.BirthPlace, 0, len(retiredDomestic)+len(retiredForeign))
	for _, r := range retiredDomestic {
		code := mustCode(r.code)
		p, err := codicefiscale.NewDomesticBirthPlaceWithoutISTAT(code, r.name, r.province, domesticValidFrom, nil)
		if err != nil {
			panic(err) // the list holds valid codes
		}
		places = append(places, p)
	}
	for _, r := range retiredForeign {
		country, err := codicefiscale.ParseCountryCode(r.country)
		if err != nil {
			panic(err)
		}
		p, err := codicefiscale.NewForeignBirthPlace(mustCode(r.code), r.name, country, foreignValidFrom, nil)
		if err != nil {
			panic(err)
		}
		places = append(places, p)
	}
	return places
}

func mustCode(s string) codicefiscale.BirthPlaceCode {
	c, err := codicefiscale.ParseBirthPlaceCode(s)
	if err != nil {
		panic(err)
	}
	return c
}
