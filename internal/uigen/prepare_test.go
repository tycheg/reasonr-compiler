package uigen_test

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/tycheg/reasonr-compiler/internal/uigen"
)

// TestPreparedHidden: the parameter _prepared of a command with prepare is
// the engine's (plan 0026): a form has no field for it, written or automatic.
func TestPreparedHidden(t *testing.T) {
	m := load(t, fstest.MapFS{
		"contexts/Geo/city.rr": {Data: []byte(`role clerk

value Taken
  taken bool

aggregate City
  id uuid
  name string

  query takenOf(cityName string) Taken
    return Taken(taken: false)

  @create
  command(clerk) Add(cityName string)
    prepare
      let t Taken = City.takenOf(cityName: cityName)
    if t.taken
      return
    added(cityName: cityName)

  event added(cityName string)
    name = cityName
`)},
		"contexts/Geo/ui.rr": {Data: []byte(`@title("Cities")
screen Cities
  Toolbar
    Edit(City.Add, label: "Add")
`)},
		"apps/Office/app.rr": {Data: []byte(`@title("Office") @language(en)
app(clerk) Office
  Menu
    Cities
`)},
		"apps/Auto/app.rr": {Data: []byte(`@title("Auto") @language(en) @auto
app(clerk) Auto
`)},
	})
	data, err := json.Marshal(uigen.Generate(m.Info))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "_prepared") {
		t.Errorf("the UI program has the parameter _prepared:\n%s", data)
	}
}
