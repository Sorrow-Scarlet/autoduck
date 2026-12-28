package platform

func GetAccentColor() (r, g, b uint8, err error) {
	return getAccentColor()
}

func GetThemeState() (isDarkMode bool, err error) {
	return getThemeState()
}

func FindSystemFont(name string) (fontPath string, err error) {
	return findSystemFont(name)
}

func SetThemeState(wantDark bool) error {
	return setThemeState(wantDark)
}

func TrimProcessMemory() {
	trimProcessMemory()
}
