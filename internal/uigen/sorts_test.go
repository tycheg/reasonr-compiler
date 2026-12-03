package uigen_test

import (
	"testing"
	"testing/fstest"

	"github.com/tycheg/reasonr-compiler/internal/model"
	"github.com/tycheg/reasonr-compiler/internal/uigen"
)

// TestSortArg: the parameter of a query's @sorts enumeration is marked in a
// table's binding (a column header chooses the order); the page is not.
func TestSortArg(t *testing.T) {
	m := load(t, fstest.MapFS{
		"contexts/Geo/city.rr": {Data: []byte(`role clerk

value CityRow
  name string
  code string

aggregate City
  id uuid
  name string
  code string

  index byName(name)
  index byCode(code)

  @sorts(name: [name], nameDesc: [desc(name)], code: [code])
  query(clerk) Cities(order CityCitiesSort?, page PageRequest) page<CityRow>
    return [City]
      .sort(order)
      .page(page)
      .select(CityRow(name: name, code: code))
`)},
		"contexts/Geo/ui.rr": {Data: []byte(`@title("Cities")
screen Cities
  Table(City.Cities)
    Columns
      name
      code
`)},
		"apps/Office/app.rr": {Data: []byte(`@title("Office") @language(en)
app(clerk) Office
  Menu
    Cities
`)},
	})
	var found *model.UIBind
	for _, app := range uigen.Generate(m.Info).Screens {
		var walk func([]model.UINode)
		walk = func(list []model.UINode) {
			for i := range list {
				if b := list[i].Bind; b != nil && b.Method == "Cities" {
					found = b
				}
				walk(list[i].Children)
			}
		}
		walk(app.Nodes)
	}
	if found == nil {
		t.Fatal("no binding of City.Cities")
	}
	for _, a := range found.Args {
		if a.Sort != (a.Name == "order") {
			t.Errorf("%s: sort %v", a.Name, a.Sort)
		}
	}
}
