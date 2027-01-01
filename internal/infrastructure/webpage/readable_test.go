package webpage

import (
	"strings"
	"testing"
)

var long = strings.TrimSpace(strings.Repeat("You test things. ", 30))

func TestJobText(t *testing.T) {
	for name, tt := range map[string]struct{ html, want string }{
		"each paragraph on its own line":   {"<p>We <b>test</b> things</p><p>" + long + "</p>", "We test things\n" + long},
		"without menus and programs":       {"<nav>Home</nav><script>run()</script><p>" + long + "</p><footer>Contact</footer>", long},
		"only the main part":               {"<div>Other jobs</div><main><p>" + long + "</p></main>", long},
		"from the data for search engines": {`<script type="application/ld+json">{"@type": "JobPosting", "description": "&lt;p&gt;` + long + `&lt;/p&gt;"}</script><p>Loading</p>`, long},
		"other data":                       {`<script type="application/ld+json">{"@type": "Organization", "description": "` + long + `"}</script><p>Loading</p>`, ""},
		"too little":                       {"<p>This page needs JavaScript</p>", ""},
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := JobText(parse(t, tt.html)); err != nil || got != tt.want {
				t.Errorf("got %q and %v, want %q", got, err, tt.want)
			}
		})
	}
}
