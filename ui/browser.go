package ui

import (
	networkmanager "github.com/veltylabs/network_manager"
	"webtyp.com/icons/network"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
)

// ID es la identidad de la pantalla: ruta del menú en el navegador.
const ID = "network_manager"

// Label es el nombre de la pantalla en el menú (clave en inglés, traducida).
const Label lang.Text = "Network settings"

const descSettings lang.Text = "How the router serves this site: DHCP server, address pool, filtering DNS and what to do with unregistered devices."

// Screens declara las pantallas que este módulo ofrece al menú de la app.
//
// Ejemplo: screens := ui.Screens(caller)
func Screens(caller router.Caller) []view.Screen {
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: networkmanager.ModelName},
		func() model.TableSlice { return &networkmanager.NetworkSettingList{} })
	return []view.Screen{{
		ID:         ID,
		Label:      Label,
		Icon:       network.Ref.ID(),
		Permission: model.ResourceOf(&networkmanager.NetworkSettingModel),
		Presenter:  view.New(lister, &networkmanager.NetworkSetting{}, view.WithDescription(descSettings)),
	}}
}
