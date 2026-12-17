package seed

import (
	networkmanager "github.com/veltylabs/network_manager"
	"github.com/veltylabs/network_manager/migrate"
	"github.com/veltylabs/network_manager/ui"
	"webtyp.com/crud"
	"webtyp.com/ddl"
	"webtyp.com/network"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

const demoTenantID = "demo"

// demoInventory es el inventario de la demo: dos equipos registrados.
type demoInventory struct{}

func (demoInventory) Hosts() ([]network.Host, error) {
	return []network.Host{
		{Name: "Recepción", MAC: "AA:BB:CC:00:00:01", IP: "192.168.88.10"},
		{Name: "Box 1", MAC: "AA:BB:CC:00:00:02", IP: "192.168.88.11"},
	}, nil
}

func (demoInventory) ImportHosts(found []network.Discovered) (network.ImportResult, error) {
	return network.ImportResult{Created: len(found)}, nil
}

// demoRouter es el router de la demo: no tiene nada que cambiar.
type demoRouter struct{}

func (demoRouter) Plan(network.Desired) (network.Plan, error) { return network.Plan{}, nil }
func (demoRouter) Apply(network.Desired, network.Fingerprint) (network.Plan, error) {
	return network.Plan{}, nil
}
func (demoRouter) Connections() ([]network.Connection, error) { return nil, nil }
func (demoRouter) Discover() ([]network.Discovered, error)    { return nil, nil }

// Demo crea una demostración ejecutable del módulo sobre una base en memoria, con un inventario y un router de mentira.
//
// Ejemplo: demo, err := seed.Demo()
func Demo() (view.Demo, error) {
	ids, err := unixid.NewUnixID()
	if err != nil {
		return view.Demo{}, err
	}
	mod, err := networkmanager.New(orm.New(mem.New()), networkmanager.Deps{
		IDs:      ids,
		Hosts:    demoInventory{},
		Importer: demoInventory{},
		Gateway:  demoRouter{},
		TenantID: demoTenantID,
	})
	if err != nil {
		return view.Demo{}, err
	}
	return view.Demo{
		Label:      string(ui.Label),
		Timezone:   "America/Santiago",
		Cases:      []view.DemoCase{{ActingAs: "u1"}},
		Modules:    []crud.Module{mod},
		Migrations: []ddl.Step{{Name: networkmanager.ModelName, Run: migrate.Migrate}},
		Screens: func(d view.BrowserDeps) []view.Screen {
			return ui.Screens(d.Caller)
		},
	}, nil
}
