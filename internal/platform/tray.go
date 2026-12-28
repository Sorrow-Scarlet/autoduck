package platform

func NewTray(tooltip string, iconPNG []byte) (*Tray, error) {
	return newTray(tooltip, iconPNG)
}
