package networkmanager

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Read responde la lectura de discovered_row: la configuración manual que ya tiene el router (vista previa de importación).
// crud ya validó los argumentos, aplicó el tope de página y comprobó el permiso antes de llamarte.
func (p *DiscoveredRow) Read(a crud.CurrentUser, filter *DiscoveredRow, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	rows, err := m.Discover()
	if err != nil {
		return nil, err
	}
	list := DiscoveredRowList{}
	for i := range rows {
		list = append(list, &rows[i])
	}
	return &list, nil
}
