package tests

import (
	"testing"

	networkmanager "github.com/veltylabs/network_manager"
	"webtyp.com/crud"
	"webtyp.com/network"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
)

// rowsGateway es una puerta de enlace con un plan, conexiones y configuración manual fijos.
type rowsGateway struct {
	plan  network.Plan
	conns []network.Connection
	found []network.Discovered
}

func (g *rowsGateway) Plan(network.Desired) (network.Plan, error) { return g.plan, nil }
func (g *rowsGateway) Apply(network.Desired, network.Fingerprint) (network.Plan, error) {
	return g.plan, nil
}
func (g *rowsGateway) Connections() ([]network.Connection, error) { return g.conns, nil }
func (g *rowsGateway) Discover() ([]network.Discovered, error)    { return g.found, nil }

// knownHosts es el inventario: los equipos registrados.
type knownHosts []network.Host

func (h knownHosts) Hosts() ([]network.Host, error) { return h, nil }
func (h knownHosts) ImportHosts([]network.Discovered) (network.ImportResult, error) {
	return network.ImportResult{}, nil
}

func setupRows(t *testing.T, g *rowsGateway, hosts knownHosts) *networkmanager.Module {
	t.Helper()
	mod, err := networkmanager.New(orm.New(mem.New()), networkmanager.Deps{
		IDs: mockIDs{}, Hosts: hosts, Importer: hosts, Gateway: g, TenantID: "tenant",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return mod
}

func TestReadModel_PlanListsChangesThenConflictsThenWarnings(t *testing.T) {
	g := &rowsGateway{
		plan: network.Plan{
			Fingerprint: "fp",
			Changes:     []network.Change{{Kind: network.ChangeAdd, Object: "dhcp lease 10.0.0.5", Host: network.Host{Name: "pc", MAC: "aa"}, After: "10.0.0.5"}},
			Conflicts:   []network.Conflict{{Host: network.Host{Name: "tv", MAC: "bb"}, Reason: "ip en uso"}},
			Warnings:    []network.Warning{{Name: "cam", MAC: "cc", Reason: "sin nombre"}},
		},
		conns: []network.Connection{{MAC: "aa"}},
	}
	mod := setupRows(t, g, nil)
	configure(t, mod, &callQueue{})
	rows, err := (&networkmanager.PlanItem{}).Read(crud.CurrentUser{UserID: "u1"}, &networkmanager.PlanItem{}, crud.ReadArgs{}, mod)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	list := *rows.(*networkmanager.PlanItemList)
	if len(list) != 3 {
		t.Fatalf("got %d rows, want 3: %+v", len(list), list)
	}
	first := list[0]
	if first.Category != networkmanager.PlanItemChange || first.Kind != networkmanager.ChangeKindAdd || first.Mac != "aa" || !first.Online || first.Fingerprint != "fp" {
		t.Errorf("row 0: got %+v, want the online add change of aa with fingerprint fp", *first)
	}
	if list[1].Category != networkmanager.PlanItemConflict || list[1].Reason != "ip en uso" || list[1].Online {
		t.Errorf("row 1: got %+v, want the offline conflict of bb", *list[1])
	}
	if list[2].Category != networkmanager.PlanItemWarning || list[2].Mac != "cc" {
		t.Errorf("row 2: got %+v, want the warning of cc", *list[2])
	}
}

func TestReadModel_ConnectionsMarkTheRegisteredOnes(t *testing.T) {
	g := &rowsGateway{conns: []network.Connection{{MAC: "aa", IP: "10.0.0.5", HostName: "pc-1"}, {MAC: "zz", IP: "10.0.0.9"}}}
	mod := setupRows(t, g, knownHosts{{Name: "PC recepción", MAC: "aa"}})
	rows, err := (&networkmanager.ConnectionRow{}).Read(crud.CurrentUser{UserID: "u1"}, &networkmanager.ConnectionRow{}, crud.ReadArgs{}, mod)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	list := *rows.(*networkmanager.ConnectionRowList)
	if len(list) != 2 {
		t.Fatalf("got %d rows, want 2: %+v", len(list), list)
	}
	if !list[0].Registered || list[0].Name != "PC recepción" || list[0].Ip != "10.0.0.5" {
		t.Errorf("row 0: got %+v, want aa registered as PC recepción", *list[0])
	}
	if list[1].Registered || list[1].Name != "" {
		t.Errorf("row 1: got %+v, want zz not registered", *list[1])
	}
}

func TestReadModel_DiscoverListsTheRouterConfiguration(t *testing.T) {
	g := &rowsGateway{found: []network.Discovered{{MAC: "aa", IP: "10.0.0.5", Name: "impresora", Internet: true}}}
	mod := setupRows(t, g, nil)
	rows, err := (&networkmanager.DiscoveredRow{}).Read(crud.CurrentUser{UserID: "u1"}, &networkmanager.DiscoveredRow{}, crud.ReadArgs{}, mod)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	list := *rows.(*networkmanager.DiscoveredRowList)
	if len(list) != 1 || list[0].Mac != "aa" || list[0].Name != "impresora" || !list[0].Internet {
		t.Fatalf("got %+v, want the impresora rule of aa with Internet", list)
	}
}
