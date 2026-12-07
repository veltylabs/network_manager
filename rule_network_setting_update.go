package networkmanager

import (
	"webtyp.com/crud"
	"webtyp.com/time"
)

// Update es la regla de negocio de editar network_setting: crud ya rechazó los campos solo del servidor (tenant_id,
// updated_at), así que todo campo editable se acepta; la regla marca cuándo cambió.
// crud ya validó el esquema, los límites y el permiso antes de llamarte.
func (next *NetworkSetting) Update(a crud.CurrentUser, tx crud.Tx, old *NetworkSetting, fields []string, m *Module) (crud.RuleAnswer, error) {
	next.UpdatedAt = time.NowNano()
	return crud.ApplyAndPublish(), nil
}
