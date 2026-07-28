package utils

import (
	"context"
	"os"
	"strings"
	"time"

	"os/exec"
)

// ResultadoRespaldo es el resultado de una corrida de rsync sobre una ruta.
type ResultadoRespaldo struct {
	Salida   string
	Err      error
	Duracion time.Duration
}

// expandirRuta expande "~" al home del usuario y variables de entorno ($USER, etc)
// en rutas locales. No debe aplicarse a rutas remotas (usuario@host:ruta).
func expandirRuta(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			p = home + strings.TrimPrefix(p, "~")
		}
	}
	return os.ExpandEnv(p)
}

// Respaldar ejecuta un rsync de `ruta` (local) hacia `destino`.
// destino es "usuario@host" si esUsb es false (respaldo por ssh), o una ruta
// local/montada si esUsb es true (respaldo a usb). exclusiones es la lista de
// patrones a pasar como --exclude.
func Respaldar(ruta string, destino string, esUsb bool, exclusiones []string) ResultadoRespaldo {
	inicio := time.Now()

	args := []string{"-a", "-v"}
	for _, patron := range exclusiones {
		args = append(args, "--exclude="+patron)
	}

	rutaLocal := expandirRuta(ruta)

	if esUsb {
		args = append(args, "-z", rutaLocal, expandirRuta(destino))
	} else {
		args = append(args, "-e", "ssh", rutaLocal, destino+":"+ruta+"/..")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()

	cmd := exec.CommandContext(ctx, "rsync", args...)
	out, err := cmd.CombinedOutput()

	return ResultadoRespaldo{
		Salida:   strings.TrimSpace(string(out)),
		Err:      err,
		Duracion: time.Since(inicio),
	}
}
