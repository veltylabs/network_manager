package tests

import (
	"errors"
	"testing"

	networkmanager "github.com/veltylabs/network_manager"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/network"
	"webtyp.com/orm"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
)

var errGatewayDown = errors.New("gateway down")

// mockGateway es una puerta de enlace cuyo plan tiene la huella "current"; err hace fallar Apply.
type mockGateway struct {
	plan network.Plan
	err  error
}

func (g *mockGateway) Plan(network.Desired) (network.Plan, error) { return g.plan, nil }
func (g *mockGateway) Apply(network.Desired, network.Fingerprint) (network.Plan, error) {
	return g.plan, g.err
}
func (g *mockGateway) Connections() ([]network.Connection, error) { return nil, nil }
func (g *mockGateway) Discover() ([]network.Discovered, error)    { return nil, nil }

type mockHosts struct{}

func (mockHosts) Hosts() ([]network.Host, error) { return nil, nil }
func (mockHosts) ImportHosts([]network.Discovered) (network.ImportResult, error) {
	return network.ImportResult{Created: 3, Skipped: []network.Skipped{{}}}, nil
}

type mockIDs struct{}

func (mockIDs) NewID() string { return "id" }

func setupMod(t *testing.T, g network.Gateway) (*networkmanager.Module, *callQueue) {
	t.Helper()
	mod, err := networkmanager.New(orm.New(mem.New()), networkmanager.Deps{
		IDs: mockIDs{}, Hosts: mockHosts{}, Importer: mockHosts{}, Gateway: g, TenantID: "tenant",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return mod, &callQueue{}
}

// call hace una operación de network_manager como u1, con la cola de llamadas externas q.
func call(mod *networkmanager.Module, q *callQueue, entity string, action model.Action, args model.Encodable, into model.Decodable) error {
	var callErr error
	crud.LoopbackActingAsWithQueue(nil, "u1", q, mod).Call(
		router.Operation{Module: networkmanager.ModelName, Entity: entity, Action: action},
		args, into, func(err error) { callErr = err })
	return callErr
}

func validSetting() *networkmanager.NetworkSetting {
	return &networkmanager.NetworkSetting{Id: "s1", DhcpServer: "dhcp LAN", FilterDns: "10.0.0.1", Unregistered: network.UnregisteredLocalName}
}

func configure(t *testing.T, mod *networkmanager.Module, q *callQueue) {
	t.Helper()
	if err := call(mod, q, "network_setting", model.Create, &crud.CreateArgs{Records: []model.Model{validSetting()}}, nil); err != nil {
		t.Fatalf("configure: %v", err)
	}
}

func TestSetting_CreateStoresTheTenantsOnlySetting(t *testing.T) {
	mod, q := setupMod(t, &mockGateway{})
	configure(t, mod, q)
	s, err := mod.GetSetting("tenant")
	if err != nil {
		t.Fatalf("GetSetting: %v", err)
	}
	if s.TenantId != "tenant" || s.DhcpServer != "dhcp LAN" || s.UpdatedAt == 0 {
		t.Errorf("got %+v, want the tenant's setting with dhcp LAN and updated_at set", s)
	}
}

func TestSetting_SecondCreateIsRefused(t *testing.T) {
	mod, q := setupMod(t, &mockGateway{})
	configure(t, mod, q)
	second := validSetting()
	second.Id = "s2"
	err := call(mod, q, "network_setting", model.Create, &crud.CreateArgs{Records: []model.Model{second}}, nil)
	if model.KindOf(err) != model.ErrorConflict {
		t.Fatalf("a second setting must be a conflict, got %v", err)
	}
}

func TestSetting_UpdateChangesTheEditableFields(t *testing.T) {
	mod, q := setupMod(t, &mockGateway{})
	configure(t, mod, q)
	before, _ := mod.GetSetting("tenant")
	err := call(mod, q, "network_setting", model.Update, &crud.UpdateArgs{IDs: []string{before.Id}, Fields: []string{"filter_dns"}, Record: &networkmanager.NetworkSetting{FilterDns: "10.0.0.2"}}, nil)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	after, _ := mod.GetSetting("tenant")
	if after.FilterDns != "10.0.0.2" || after.DhcpServer != "dhcp LAN" {
		t.Errorf("got %+v, want filter_dns 10.0.0.2 and dhcp_server untouched", after)
	}
}

func TestApply_UpdateIsNotOffered(t *testing.T) {
	mod, q := setupMod(t, &mockGateway{})
	for _, entity := range []string{"network_apply", "network_import"} {
		err := call(mod, q, entity, model.Update, &crud.UpdateArgs{IDs: []string{"x"}, Fields: []string{"status"}, Record: &networkmanager.NetworkApply{}}, nil)
		if err == nil {
			t.Errorf("%s: an update must be refused (only its external call writes the result)", entity)
		}
	}
}

func TestApply_StaleFingerprintRejected(t *testing.T) {
	mod, q := setupMod(t, &mockGateway{plan: network.Plan{Fingerprint: "current"}})
	configure(t, mod, q)
	err := call(mod, q, "network_apply", model.Create, &crud.CreateArgs{Records: []model.Model{&networkmanager.NetworkApply{Id: "a1", Fingerprint: "old"}}}, nil)
	if f, ok := err.(interface{ FailedField() string }); !ok || f.FailedField() != "fingerprint" {
		t.Fatalf("a stale fingerprint must fail on fingerprint, got %v", err)
	}
	if len(q.added) != 0 {
		t.Errorf("no gateway call may be queued, got %d", len(q.added))
	}
}

func TestApply_CurrentFingerprintQueuesTheGatewayCall(t *testing.T) {
	mod, q := setupMod(t, &mockGateway{plan: network.Plan{Fingerprint: "current"}})
	configure(t, mod, q)
	err := call(mod, q, "network_apply", model.Create, &crud.CreateArgs{Records: []model.Model{&networkmanager.NetworkApply{Id: "a1", Fingerprint: "current"}}}, nil)
	if err != nil {
		t.Fatalf("create apply: %v", err)
	}
	if len(q.added) != 1 {
		t.Fatalf("got %d queued calls, want the ApplyGateway call", len(q.added))
	}
}

func TestApply_GatewayResultIsSaved(t *testing.T) {
	g := &mockGateway{plan: network.Plan{Fingerprint: "current", Changes: []network.Change{{Kind: network.ChangeAdd}, {Kind: network.ChangeRemove}}}}
	mod, q := setupMod(t, g)
	configure(t, mod, q)
	a := &networkmanager.NetworkApply{Fingerprint: "current", Status: "pending"}
	fields, err := a.ApplyGateway(crud.CurrentUser{UserID: "u1"}, mod, "k")
	if err != nil {
		t.Fatalf("ApplyGateway: %v", err)
	}
	if a.Status != "done" || a.Changes != 2 || len(fields) != 2 {
		t.Errorf("got status %q, changes %d, fields %v; want done, 2, [status changes]", a.Status, a.Changes, fields)
	}
}

func TestApply_GatewayFailureKeepsPending(t *testing.T) {
	mod, q := setupMod(t, &mockGateway{plan: network.Plan{Fingerprint: "current"}, err: errGatewayDown})
	configure(t, mod, q)
	a := &networkmanager.NetworkApply{Fingerprint: "current", Status: "pending"}
	if _, err := a.ApplyGateway(crud.CurrentUser{UserID: "u1"}, mod, "k"); !errors.Is(err, errGatewayDown) {
		t.Fatalf("got %v, want the gateway error (crud retries it)", err)
	}
	if a.Status != "pending" {
		t.Errorf("status %q, want pending", a.Status)
	}
}
