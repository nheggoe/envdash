package client

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"slices"
	"strings"
	"testing"

	"envdash/internal/model"
	"envdash/internal/util"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type StubCountryClient struct{}

func (s StubCountryClient) GetByCode(ctx context.Context, code string) (_ model.Country, err error) {
	countries, err := s.GetByCodeBatch(ctx, code)
	if err != nil {
		return
	}
	if len(countries) == 0 {
		panic("illegal state")
	}
	return countries[0], nil
}

func (s StubCountryClient) GetByName(ctx context.Context, name string) (model.Country, error) {
	all, err := s.GetByCodeBatch(ctx, "no", "se", "nl")
	if err != nil {
		return model.Country{}, err
	}
	for _, c := range all {
		if strings.EqualFold(c.Name.Common, name) {
			return c, nil
		}
	}
	return model.Country{}, fmt.Errorf("%w: %q", ErrCountryNotFound, name)
}

func (s StubCountryClient) GetByCodeBatch(ctx context.Context, codes ...string) (_ []model.Country, err error) {
	var jsonText string
	codes = util.Map(codes, strings.ToLower)
	slices.Sort(codes)
	switch strings.Join(codes, ",") {
	case "se,no":
		jsonText = `[{"name":{"common":"Sweden","official":"Kingdom of Sweden","nativeName":{"swe":{"official":"Konungariket Sverige","common":"Sverige"}}},"tld":[".se"],"cca2":"SE","ccn3":"752","cca3":"SWE","cioc":"SWE","independent":true,"status":"officially-assigned","unMember":true,"currencies":{"SEK":{"name":"Swedish krona","symbol":"kr"}},"idd":{"root":"+4","suffixes":["6"]},"capital":["Stockholm"],"altSpellings":["SE","Kingdom of Sweden","Konungariket Sverige"],"region":"Europe","subregion":"Northern Europe","languages":{"swe":"Swedish"},"translations":{"ara":{"official":"مملكة السويد","common":"السويد"},"bre":{"official":"Rouantelezh Sveden","common":"Sveden"},"ces":{"official":"Švédské království","common":"Švédsko"},"cym":{"official":"Kingdom of Sweden","common":"Sweden"},"deu":{"official":"Königreich Schweden","common":"Schweden"},"est":{"official":"Rootsi Kuningriik","common":"Rootsi"},"fin":{"official":"Ruotsin kuningaskunta","common":"Ruotsi"},"fra":{"official":"Royaume de Suède","common":"Suède"},"hrv":{"official":"Kraljevina Švedska","common":"Švedska"},"hun":{"official":"Svéd Királyság","common":"Svédország"},"ita":{"official":"Regno di Svezia","common":"Svezia"},"jpn":{"official":"スウェーデン王国","common":"スウェーデン"},"kor":{"official":"스웨덴 왕국","common":"스웨덴"},"nld":{"official":"Koninkrijk Zweden","common":"Zweden"},"per":{"official":"پادشاهی سوئد","common":"سوئد"},"pol":{"official":"Królestwo Szwecji","common":"Szwecja"},"por":{"official":"Reino da Suécia","common":"Suécia"},"rus":{"official":"Королевство Швеция","common":"Швеция"},"slk":{"official":"Švédske kráľovstvo","common":"Švédsko"},"spa":{"official":"Reino de Suecia","common":"Suecia"},"srp":{"official":"Краљевина Шведска","common":"Шведска"},"swe":{"official":"Konungariket Sverige","common":"Sverige"},"tur":{"official":"İsveç Krallığı","common":"İsveç"},"urd":{"official":"مملکتِ سویڈن","common":"سویڈن"},"zho":{"official":"瑞典王国","common":"瑞典"}},"latlng":[62.0,15.0],"landlocked":false,"borders":["FIN","NOR"],"area":450295.0,"demonyms":{"eng":{"f":"Swedish","m":"Swedish"},"fra":{"f":"Suédoise","m":"Suédois"}},"flag":"\uD83C\uDDF8\uD83C\uDDEA","maps":{"googleMaps":"https://goo.gl/maps/iqygE491ADVgnBW39","openStreetMaps":"https://www.openstreetmap.org/relation/52822"},"population":10353442,"gini":{"2018":30.0},"fifa":"SWE","car":{"signs":["S"],"side":"right"},"timezones":["UTC+01:00"],"continents":["Europe"],"flags":{"png":"https://flagcdn.com/w320/se.png","svg":"https://flagcdn.com/se.svg","alt":"The flag of Sweden has a blue field with a large golden-yellow cross that extend to the edges of the field. The vertical part of this cross is offset towards the hoist side."},"coatOfArms":{"png":"https://mainfacts.com/media/images/coats_of_arms/se.png","svg":"https://mainfacts.com/media/images/coats_of_arms/se.svg"},"startOfWeek":"monday","capitalInfo":{"latlng":[59.33,18.05]},"postalCode":{"format":"SE-### ##","regex":"^(?:SE)*(\\d{5})$"}},{"name":{"common":"Norway","official":"Kingdom of Norway","nativeName":{"nno":{"official":"Kongeriket Noreg","common":"Noreg"},"nob":{"official":"Kongeriket Norge","common":"Norge"},"smi":{"official":"Norgga gonagasriika","common":"Norgga"}}},"tld":[".no"],"cca2":"NO","ccn3":"578","cca3":"NOR","cioc":"NOR","independent":true,"status":"officially-assigned","unMember":true,"currencies":{"NOK":{"name":"Norwegian krone","symbol":"kr"}},"idd":{"root":"+4","suffixes":["7"]},"capital":["Oslo"],"altSpellings":["NO","Norge","Noreg","Kingdom of Norway","Kongeriket Norge","Kongeriket Noreg"],"region":"Europe","subregion":"Northern Europe","languages":{"nno":"Norwegian Nynorsk","nob":"Norwegian Bokmål","smi":"Sami"},"translations":{"ara":{"official":"مملكة النرويج","common":"النرويج"},"bre":{"official":"Rouantelezh Norvegia","common":"Norvegia"},"ces":{"official":"Norské království","common":"Norsko"},"cym":{"official":"Kingdom of Norway","common":"Norway"},"deu":{"official":"Königreich Norwegen","common":"Norwegen"},"est":{"official":"Norra Kuningriik","common":"Norra"},"fin":{"official":"Norjan kuningaskunta","common":"Norja"},"fra":{"official":"Royaume de Norvège","common":"Norvège"},"hrv":{"official":"Kraljevina Norveška","common":"Norveška"},"hun":{"official":"Norvég Királyság","common":"Norvégia"},"ita":{"official":"Regno di Norvegia","common":"Norvegia"},"jpn":{"official":"ノルウェー王国","common":"ノルウェー"},"kor":{"official":"노르웨이 왕국","common":"노르웨이"},"nld":{"official":"Koninkrijk Noorwegen","common":"Noorwegen"},"per":{"official":"پادشاهی نروژ","common":"نروژ"},"pol":{"official":"Królestwo Norwegii","common":"Norwegia"},"por":{"official":"Reino da Noruega","common":"Noruega"},"rus":{"official":"Королевство Норвегия","common":"Норвегия"},"slk":{"official":"Nórske kráľovstvo","common":"Nórsko"},"spa":{"official":"Reino de Noruega","common":"Noruega"},"srp":{"official":"Краљевина Норвешка","common":"Норвешка"},"swe":{"official":"Konungariket Norge","common":"Norge"},"tur":{"official":"Norveç Krallığı","common":"Norveç"},"urd":{"official":"مملکتِ ناروے","common":"ناروے"},"zho":{"official":"挪威王国","common":"挪威"}},"latlng":[62.0,10.0],"landlocked":false,"borders":["FIN","SWE","RUS"],"area":323802.0,"demonyms":{"eng":{"f":"Norwegian","m":"Norwegian"},"fra":{"f":"Norvégienne","m":"Norvégien"}},"flag":"\uD83C\uDDF3\uD83C\uDDF4","maps":{"googleMaps":"https://goo.gl/maps/htWRrphA7vNgQNdSA","openStreetMaps":"https://www.openstreetmap.org/relation/2978650"},"population":5379475,"gini":{"2018":27.6},"fifa":"NOR","car":{"signs":["N"],"side":"right"},"timezones":["UTC+01:00"],"continents":["Europe"],"flags":{"png":"https://flagcdn.com/w320/no.png","svg":"https://flagcdn.com/no.svg","alt":"The flag of Norway has a red field with a large white-edged navy blue cross that extends to the edges of the field. The vertical part of this cross is offset towards the hoist side."},"coatOfArms":{"png":"https://mainfacts.com/media/images/coats_of_arms/no.png","svg":"https://mainfacts.com/media/images/coats_of_arms/no.svg"},"startOfWeek":"monday","capitalInfo":{"latlng":[59.92,10.75]},"postalCode":{"format":"####","regex":"^(\\d{4})$"}}]`
	case "no":
		jsonText = `[{"name":{"common":"Norway","official":"Kingdom of Norway","nativeName":{"nno":{"official":"Kongeriket Noreg","common":"Noreg"},"nob":{"official":"Kongeriket Norge","common":"Norge"},"smi":{"official":"Norgga gonagasriika","common":"Norgga"}}},"tld":[".no"],"cca2":"NO","ccn3":"578","cca3":"NOR","cioc":"NOR","independent":true,"status":"officially-assigned","unMember":true,"currencies":{"NOK":{"name":"Norwegian krone","symbol":"kr"}},"idd":{"root":"+4","suffixes":["7"]},"capital":["Oslo"],"altSpellings":["NO","Norge","Noreg","Kingdom of Norway","Kongeriket Norge","Kongeriket Noreg"],"region":"Europe","subregion":"Northern Europe","languages":{"nno":"Norwegian Nynorsk","nob":"Norwegian Bokmål","smi":"Sami"},"translations":{"ara":{"official":"مملكة النرويج","common":"النرويج"},"bre":{"official":"Rouantelezh Norvegia","common":"Norvegia"},"ces":{"official":"Norské království","common":"Norsko"},"cym":{"official":"Kingdom of Norway","common":"Norway"},"deu":{"official":"Königreich Norwegen","common":"Norwegen"},"est":{"official":"Norra Kuningriik","common":"Norra"},"fin":{"official":"Norjan kuningaskunta","common":"Norja"},"fra":{"official":"Royaume de Norvège","common":"Norvège"},"hrv":{"official":"Kraljevina Norveška","common":"Norveška"},"hun":{"official":"Norvég Királyság","common":"Norvégia"},"ita":{"official":"Regno di Norvegia","common":"Norvegia"},"jpn":{"official":"ノルウェー王国","common":"ノルウェー"},"kor":{"official":"노르웨이 왕국","common":"노르웨이"},"nld":{"official":"Koninkrijk Noorwegen","common":"Noorwegen"},"per":{"official":"پادشاهی نروژ","common":"نروژ"},"pol":{"official":"Królestwo Norwegii","common":"Norwegia"},"por":{"official":"Reino da Noruega","common":"Noruega"},"rus":{"official":"Королевство Норвегия","common":"Норвегия"},"slk":{"official":"Nórske kráľovstvo","common":"Nórsko"},"spa":{"official":"Reino de Noruega","common":"Noruega"},"srp":{"official":"Краљевина Норвешка","common":"Норвешка"},"swe":{"official":"Konungariket Norge","common":"Norge"},"tur":{"official":"Norveç Krallığı","common":"Norveç"},"urd":{"official":"مملکتِ ناروے","common":"ناروے"},"zho":{"official":"挪威王国","common":"挪威"}},"latlng":[62.0,10.0],"landlocked":false,"borders":["FIN","SWE","RUS"],"area":323802.0,"demonyms":{"eng":{"f":"Norwegian","m":"Norwegian"},"fra":{"f":"Norvégienne","m":"Norvégien"}},"flag":"\uD83C\uDDF3\uD83C\uDDF4","maps":{"googleMaps":"https://goo.gl/maps/htWRrphA7vNgQNdSA","openStreetMaps":"https://www.openstreetmap.org/relation/2978650"},"population":5379475,"gini":{"2018":27.6},"fifa":"NOR","car":{"signs":["N"],"side":"right"},"timezones":["UTC+01:00"],"continents":["Europe"],"flags":{"png":"https://flagcdn.com/w320/no.png","svg":"https://flagcdn.com/no.svg","alt":"The flag of Norway has a red field with a large white-edged navy blue cross that extends to the edges of the field. The vertical part of this cross is offset towards the hoist side."},"coatOfArms":{"png":"https://mainfacts.com/media/images/coats_of_arms/no.png","svg":"https://mainfacts.com/media/images/coats_of_arms/no.svg"},"startOfWeek":"monday","capitalInfo":{"latlng":[59.92,10.75]},"postalCode":{"format":"####","regex":"^(\\d{4})$"}}]`
	case "se":
		jsonText = `[{"name":{"common":"Sweden","official":"Kingdom of Sweden","nativeName":{"swe":{"official":"Konungariket Sverige","common":"Sverige"}}},"tld":[".se"],"cca2":"SE","ccn3":"752","cca3":"SWE","cioc":"SWE","independent":true,"status":"officially-assigned","unMember":true,"currencies":{"SEK":{"name":"Swedish krona","symbol":"kr"}},"idd":{"root":"+4","suffixes":["6"]},"capital":["Stockholm"],"altSpellings":["SE","Kingdom of Sweden","Konungariket Sverige"],"region":"Europe","subregion":"Northern Europe","languages":{"swe":"Swedish"},"translations":{"ara":{"official":"مملكة السويد","common":"السويد"},"bre":{"official":"Rouantelezh Sveden","common":"Sveden"},"ces":{"official":"Švédské království","common":"Švédsko"},"cym":{"official":"Kingdom of Sweden","common":"Sweden"},"deu":{"official":"Königreich Schweden","common":"Schweden"},"est":{"official":"Rootsi Kuningriik","common":"Rootsi"},"fin":{"official":"Ruotsin kuningaskunta","common":"Ruotsi"},"fra":{"official":"Royaume de Suède","common":"Suède"},"hrv":{"official":"Kraljevina Švedska","common":"Švedska"},"hun":{"official":"Svéd Királyság","common":"Svédország"},"ita":{"official":"Regno di Svezia","common":"Svezia"},"jpn":{"official":"スウェーデン王国","common":"スウェーデン"},"kor":{"official":"스웨덴 왕국","common":"스웨덴"},"nld":{"official":"Koninkrijk Zweden","common":"Zweden"},"per":{"official":"پادشاهی سوئد","common":"سوئد"},"pol":{"official":"Królestwo Szwecji","common":"Szwecja"},"por":{"official":"Reino da Suécia","common":"Suécia"},"rus":{"official":"Королевство Швеция","common":"Швеция"},"slk":{"official":"Švédske kráľovstvo","common":"Švédsko"},"spa":{"official":"Reino de Suecia","common":"Suecia"},"srp":{"official":"Краљевина Шведска","common":"Шведска"},"swe":{"official":"Konungariket Sverige","common":"Sverige"},"tur":{"official":"İsveç Krallığı","common":"İsveç"},"urd":{"official":"مملکتِ سویڈن","common":"سویڈن"},"zho":{"official":"瑞典王国","common":"瑞典"}},"latlng":[62.0,15.0],"landlocked":false,"borders":["FIN","NOR"],"area":450295.0,"demonyms":{"eng":{"f":"Swedish","m":"Swedish"},"fra":{"f":"Suédoise","m":"Suédois"}},"flag":"\uD83C\uDDF8\uD83C\uDDEA","maps":{"googleMaps":"https://goo.gl/maps/iqygE491ADVgnBW39","openStreetMaps":"https://www.openstreetmap.org/relation/52822"},"population":10353442,"gini":{"2018":30.0},"fifa":"SWE","car":{"signs":["S"],"side":"right"},"timezones":["UTC+01:00"],"continents":["Europe"],"flags":{"png":"https://flagcdn.com/w320/se.png","svg":"https://flagcdn.com/se.svg","alt":"The flag of Sweden has a blue field with a large golden-yellow cross that extend to the edges of the field. The vertical part of this cross is offset towards the hoist side."},"coatOfArms":{"png":"https://mainfacts.com/media/images/coats_of_arms/se.png","svg":"https://mainfacts.com/media/images/coats_of_arms/se.svg"},"startOfWeek":"monday","capitalInfo":{"latlng":[59.33,18.05]},"postalCode":{"format":"SE-### ##","regex":"^(?:SE)*(\\d{5})$"}}]`
	case "nl":
		jsonText = `[{"name":{"common":"Netherlands","official":"Kingdom of the Netherlands","nativeName":{"nld":{"official":"Koninkrijk der Nederlanden","common":"Nederland"}}},"tld":[".nl"],"cca2":"NL","ccn3":"528","cca3":"NLD","cioc":"NED","independent":true,"status":"officially-assigned","unMember":true,"currencies":{"EUR":{"name":"Euro","symbol":"€"}},"idd":{"root":"+3","suffixes":["1"]},"capital":["Amsterdam"],"altSpellings":["NL","Holland","Nederland","The Netherlands"],"region":"Europe","subregion":"Western Europe","languages":{"nld":"Dutch"},"translations":{"ara":{"official":"مملكة هولندا","common":"هولندا"},"bre":{"official":"Rouantelezh an Izelvroioù","common":"Izelvroioù"},"ces":{"official":"Nizozemské království","common":"Nizozemsko"},"cym":{"official":"Kingdom of the Netherlands","common":"Netherlands"},"deu":{"official":"Niederlande","common":"Niederlande"},"est":{"official":"Madalmaade Kuningriik","common":"Holland"},"fin":{"official":"Alankomaat","common":"Alankomaat"},"fra":{"official":"Pays-Bas","common":"Pays-Bas"},"hrv":{"official":"Holandija","common":"Nizozemska"},"hun":{"official":"Holland Királyság","common":"Hollandia"},"ita":{"official":"Paesi Bassi","common":"Paesi Bassi"},"jpn":{"official":"オランダ","common":"オランダ"},"kor":{"official":"네덜란드 왕국","common":"네덜란드"},"nld":{"official":"Nederland","common":"Nederland"},"per":{"official":"هلند","common":"هلند"},"pol":{"official":"Królestwo Niderlandów","common":"Holandia"},"por":{"official":"Holanda","common":"Holanda"},"rus":{"official":"Нидерланды","common":"Нидерланды"},"slk":{"official":"Holandské kráľovstvo","common":"Holansko"},"spa":{"official":"Países Bajos","common":"Países Bajos"},"srp":{"official":"Краљевина Холандија","common":"Холандија"},"swe":{"official":"Nederländerna","common":"Nederländerna"},"tur":{"official":"Hollanda","common":"Hollanda"},"urd":{"official":"مملکتِ نیدرلینڈز","common":"نیدرلینڈز"},"zho":{"official":"荷兰","common":"荷兰"}},"latlng":[52.5,5.75],"landlocked":false,"borders":["BEL","DEU"],"area":41850.0,"demonyms":{"eng":{"f":"Dutch","m":"Dutch"},"fra":{"f":"Néerlandaise","m":"Néerlandais"}},"flag":"\uD83C\uDDF3\uD83C\uDDF1","maps":{"googleMaps":"https://goo.gl/maps/Hv6zQswGhFxoVVBm6","openStreetMaps":"https://www.openstreetmap.org/relation/47796"},"population":16655799,"gini":{"2018":28.1},"fifa":"NED","car":{"signs":["NL"],"side":"right"},"timezones":["UTC-04:00","UTC+01:00"],"continents":["Europe"],"flags":{"png":"https://flagcdn.com/w320/nl.png","svg":"https://flagcdn.com/nl.svg","alt":"The flag of the Netherlands is composed of three equal horizontal bands of red, white and blue."},"coatOfArms":{"png":"https://mainfacts.com/media/images/coats_of_arms/nl.png","svg":"https://mainfacts.com/media/images/coats_of_arms/nl.svg"},"startOfWeek":"monday","capitalInfo":{"latlng":[52.35,4.92]},"postalCode":{"format":"#### @@","regex":"^(\\d{4}[A-Z]{2})$"}}]`
	default:
		log.Printf("unexpected argument: %q", codes)
	}
	var countries []model.Country
	err = json.Unmarshal([]byte(jsonText), &countries)
	if err != nil {
		return
	}
	return countries, nil
}

func (s StubCountryClient) Probe(ctx context.Context) (int, error) {
	return 200, nil
}

func TestCountriesClient_GetByCode(t *testing.T) {
	tests := []struct {
		name        string
		countryCode string
		expected    model.Country
	}{
		{
			name:        "Sweden by code",
			countryCode: "se",
			expected: model.Country{
				Name: struct {
					Common string `json:"common"`
				}{Common: "Sweden"},
				CCA2:       "SE",
				LatLng:     []float64{62, 15},
				Capital:    []string{"Stockholm"},
				Population: 10353442,
				Area:       450295,
				Currencies: map[string]struct {
					Name   string `json:"name"`
					Symbol string `json:"symbol"`
				}{"SEK": {Name: "Swedish krona", Symbol: "kr"}},
			},
		},
		{
			name:        "Norway by code",
			countryCode: "no",
			expected: model.Country{
				Name: struct {
					Common string `json:"common"`
				}{Common: "Norway"},
				CCA2:       "NO",
				LatLng:     []float64{62.0, 10.0},
				Capital:    []string{"Oslo"},
				Population: 5379475,
				Area:       323802,
				Currencies: map[string]struct {
					Name   string `json:"name"`
					Symbol string `json:"symbol"`
				}{"NOK": {Name: "Norwegian krone", Symbol: "kr"}},
			},
		},
	}
	service := StubCountryClient{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := service.GetByCode(t.Context(), tt.countryCode)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, actual)
		})
	}
}
