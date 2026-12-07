package buildassets

import (
	"github.com/veltylabs/alert_manager/ui"
	"webtyp.com/svg/sprite"
)

// bellPath es el dibujo que comparten los iconos: una campana.
const bellPath = "M8 1.5a4 4 0 0 0-4 4V9l-1.5 2.5h11L12 9V5.5a4 4 0 0 0-4-4zM6.5 13a1.5 1.5 0 0 0 3 0h-3z"

// IconSvg lo ejecuta sitec al construir: nada de esto llega al navegador.
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(
		sprite.Define(ui.IconAlert, "0 0 16 16", sprite.Path(bellPath)),
		sprite.Define(ui.IconAlerts, "0 0 16 16", sprite.Path(bellPath)),
		sprite.Define(ui.IconChannels, "0 0 16 16", sprite.Path(bellPath)),
		sprite.Define(ui.IconSettings, "0 0 16 16", sprite.Path(bellPath)),
		sprite.Define(ui.IconRules, "0 0 16 16", sprite.Path(bellPath)),
		sprite.Define(ui.IconAssignments, "0 0 16 16", sprite.Path(bellPath)),
		sprite.Define(ui.IconDeliveries, "0 0 16 16", sprite.Path(bellPath)),
	)
}
