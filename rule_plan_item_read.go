package networkmanager

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Read responde la lectura de plan_item: el plan de la puerta de enlace del inquilino como filas (cambios, luego
// conflictos, luego advertencias), cada una marcada en línea si su MAC está conectada ahora.
// crud ya validó los argumentos, aplicó el tope de página y comprobó el permiso antes de llamarte.
func (p *PlanItem) Read(a crud.CurrentUser, filter *PlanItem, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	plan, conns, err := m.Plan(m.tenantID)
	if err != nil {
		return nil, err
	}
	items := planItems(plan, conns)
	list := PlanItemList{}
	for i := range items {
		list = append(list, &items[i])
	}
	return &list, nil
}
