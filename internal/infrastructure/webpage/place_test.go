package webpage

import "testing"

func TestPlaceOf(t *testing.T) {
	delft := `"jobLocation": {"@type": "Place", "address": {"@type": "PostalAddress", "addressLocality": "Delft", "addressCountry": "NL"}}`
	for name, tt := range map[string]struct{ html, want string }{
		"a town and a country":      {`{` + delft + `}`, "Netherlands, Delft"},
		"the same place twice":      {`{` + delft + `}, {` + delft + `}`, "Netherlands, Delft"},
		"several places of one job": {`{"jobLocation": [{"address": {"addressLocality": "Delft"}}, {"address": {"addressLocality": "Ghent"}}]}`, "Delft, Ghent"},
		"a country with a name":     {`{"jobLocation": {"address": {"addressCountry": {"@type": "Country", "name": "Belgium"}}}}`, "Belgium"},
		"an address in one line":    {`{"jobLocation": {"address": "Main Street 1, Delft"}}`, "Main Street 1, Delft"},
		"without the company":       {`{"jobLocation": {"address": {"addressLocality": "Ghent"}}, "hiringOrganization": {"address": {"addressLocality": "Delft"}}}`, "Ghent"},
		"a list of jobs":            {`{` + delft + `}, {"jobLocation": {"address": {"addressLocality": "Ghent"}}}`, ""},
		"data that is broken":       {`{"jobLocation": {"address": `, ""},
		"no place":                  {`<p>Delft</p>`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			if got := PlaceOf(&Page{HTML: tt.html}); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
