//go:build !wasm

package ui

import "webtyp.com/svg/sprite"

// bellPath es el dibujo que comparten los iconos: una campana.
const bellPath = "M8 1.5a4 4 0 0 0-4 4V9l-1.5 2.5h11L12 9V5.5a4 4 0 0 0-4-4zM6.5 13a1.5 1.5 0 0 0 3 0h-3z"

// Icons aloja IconSvg para que la aplicación descubra el sprite del módulo.
type Icons struct{}

// IconSvg devuelve el sprite con los iconos del módulo.
//
//	Ejemplo: `sprite := iconos.IconSvg()`
func (m *Icons) IconSvg() *sprite.Sprite {
	return sprite.NewSprite(
		sprite.Define(IconAlert, "0 0 16 16", sprite.Path(bellPath)),
		sprite.Define(IconAlerts, "0 0 16 16", sprite.Path(bellPath)),
		sprite.Define(IconChannels, "0 0 16 16", sprite.Path(bellPath)),
		sprite.Define(IconSettings, "0 0 16 16", sprite.Path(bellPath)),
		sprite.Define(IconRules, "0 0 16 16", sprite.Path(bellPath)),
		sprite.Define(IconAssignments, "0 0 16 16", sprite.Path(bellPath)),
		sprite.Define(IconDeliveries, "0 0 16 16", sprite.Path(bellPath)),
	)
}
