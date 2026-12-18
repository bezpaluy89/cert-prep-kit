// Command progress summarizes study progress for one certification.
//
//	go run ./cmd/progress                 # text summary for the active cert
//	go run ./cmd/progress -cert ccar-f    # another cert
//	go run ./cmd/progress -html -open     # write data/<id>/dashboard.html and open it
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/bezpaluy89/cert-prep-kit/internal/progress"
)

func main() {
	var (
		kit    = flag.String("kit", ".", "path to the kit repository root")
		data   = flag.String("data", "", "path to the learner data directory (default <kit>/data)")
		cert   = flag.String("cert", "", "cert ID (default: active_cert from <data>/profile.md)")
		asHTML = flag.Bool("html", false, "write an HTML dashboard instead of printing text")
		out    = flag.String("out", "", "HTML output path (default <data>/<cert>/dashboard.html)")
		open   = flag.Bool("open", false, "open the HTML dashboard after writing it")
	)
	flag.Parse()

	if err := run(*kit, *data, *cert, *asHTML, *out, *open); err != nil {
		fmt.Fprintln(os.Stderr, "progress:", err)
		os.Exit(1)
	}
}

func run(kit, data, cert string, asHTML bool, out string, open bool) error {
	if data == "" {
		data = filepath.Join(kit, "data")
	}

	if cert == "" {
		id, err := progress.ActiveCert(filepath.Join(data, "profile.md"))
		if err != nil {
			return fmt.Errorf("%w (pass -cert)", err)
		}
		cert = id
	}

	c, err := progress.Load(kit, data, cert)
	if err != nil {
		return err
	}

	s := progress.Summarize(c, time.Now())

	if !asHTML {
		return progress.WriteText(os.Stdout, s)
	}

	if out == "" {
		out = filepath.Join(data, cert, "dashboard.html")
	}

	f, err := os.Create(out)
	if err != nil {
		return err
	}

	if err := progress.WriteHTML(f, s); err != nil {
		f.Close()

		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	fmt.Println(out)

	if open {
		return openFile(out)
	}

	return nil
}

func openFile(path string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}

	return cmd.Start()
}
