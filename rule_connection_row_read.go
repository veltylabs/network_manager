package networkmanager

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Read responde la lectura de connection_row: quién está en línea ahora, marcado contra el inventario por MAC.
// crud ya validó los argumentos, aplicó el tope de página y comprobó el permiso antes de llamarte.
func (p *ConnectionRow) Read(a crud.CurrentUser, filter *ConnectionRow, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	rows, err := m.Connections()
	if err != nil {
		return nil, err
	}
	list := ConnectionRowList{}
	for i := range rows {
		list = append(list, &rows[i])
	}
	return &list, nil
}
