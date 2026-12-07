package networkmanager

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/time"
)

// Create es la regla de negocio de crear network_setting: el inquilino tiene una sola configuración de red, así que
// una segunda se rechaza y se edita la que existe. El almacén pone tenant_id.
// crud ya validó el esquema, los campos solo del servidor, los límites y el permiso antes de llamarte.
func (p *NetworkSetting) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	_, err := m.GetSetting(m.tenantID)
	if err == nil {
		return crud.RuleAnswer{}, ErrConfigured
	}
	if model.KindOf(err) != model.ErrorNotFound {
		return crud.RuleAnswer{}, err
	}
	p.UpdatedAt = time.NowNano()
	return crud.ApplyAndPublish(), nil
}
