package tests

import (
	"testing"

	networkmanager "github.com/veltylabs/network_manager"
	"webtyp.com/crud"
	"webtyp.com/model"
)

func TestImport_CreateQueuesTheImportCall(t *testing.T) {
	mod, q := setupMod(t, &mockGateway{})
	if err := call(mod, q, "network_import", model.Create, &crud.CreateArgs{Records: []model.Model{&networkmanager.NetworkImport{Id: "i1"}}}, nil); err != nil {
		t.Fatalf("create import: %v", err)
	}
	if len(q.added) != 1 {
		t.Fatalf("got %d queued calls, want the RunImport call", len(q.added))
	}
}

func TestImport_CountsStored(t *testing.T) {
	mod, _ := setupMod(t, &mockGateway{})
	row := &networkmanager.NetworkImport{Status: "pending"}
	fields, err := row.RunImport(crud.CurrentUser{UserID: "u1"}, mod, "k")
	if err != nil {
		t.Fatalf("RunImport: %v", err)
	}
	if row.Imported != 3 || row.Skipped != 1 || row.Status != "done" || len(fields) != 3 {
		t.Errorf("got %d imported, %d skipped, status %q, fields %v; want 3, 1, done, [status imported skipped]", row.Imported, row.Skipped, row.Status, fields)
	}
}
