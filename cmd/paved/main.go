package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/tony-nyagah/paved/internal/render"
	"github.com/tony-nyagah/paved/internal/spec"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "render":
		fs := flag.NewFlagSet("render", flag.ExitOnError)
		file := fs.String("f", "app.yaml", "app spec file")
		out := fs.String("o", "build", "output directory")
		_ = fs.Parse(os.Args[2:])

		s, err := spec.LoadFile(*file)
		if err != nil {
			fail(err)
		}
		files, err := render.Render(s, *out)
		if err != nil {
			fail(err)
		}
		fmt.Printf("rendered %d manifests for %s to %s\n", len(files), s.Name, *out)
	case "version":
		fmt.Println("paved", version)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func usage() {
	fmt.Fprint(os.Stderr, `paved is a small golden-path platform for k3s.

Usage:
  paved render -f app.yaml -o build/<app>
  paved version

Render writes Kubernetes manifests for one app: namespace, deployment, service,
ingress, optional Postgres, and a backup CronJob with restore verification.
`)
}
