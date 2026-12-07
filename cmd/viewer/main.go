package main

import (
	"flag"
	"log/slog"
	"os"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/ui"
)

func main() {
	_ = flag.Bool("portable", false, "Usar preferencias junto a la aplicación")
	flag.Parse()
	exe, e := os.Executable()

	if e != nil {
		slog.Warn("Ubicación del ejecutable inaccesible")
	}
	prefs, warning := config.Open(exe)
	ui.Run(prefs, flag.Args(), warning)
}
