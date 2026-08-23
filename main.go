// Command debye-pl is the Debye shielding calculator: it evaluates
// the electron Debye length, the plasma frequency and the particle
// count inside a Debye sphere from a temperature, a density and an
// ion charge. It ships as a small CLI plus an HTTP console.
//
// CLI:
//
//	debye-pl -calc example/glow-1e16.json      evaluate one case
//	debye-pl -scan example/scan.json           density sweep
//	debye-pl -compare base.json chg.json       scaling comparison
//	debye-pl -http :8080                        serve the Web console
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"

	"debye-pl/internal/plasma"
	"debye-pl/internal/scan"
	"debye-pl/internal/server"
)

//go:embed web
var webFS embed.FS

//go:embed example/glow-1e16.json
var glowExample []byte

// caseFile is the JSON layout accepted by the CLI calc mode; it
// mirrors the API request so a saved API body works unchanged.
type caseFile struct {
	ElectronTemperature *float64 `json:"electron_temperature"`
	Density             *float64 `json:"density"`
	IonCharge           *int     `json:"ion_charge,omitempty"`
}

// scanFile is the JSON layout accepted by the CLI scan mode.
type scanFile struct {
	DensityStart        *float64 `json:"density_start"`
	DensityEnd          *float64 `json:"density_end"`
	ElectronTemperature *float64 `json:"electron_temperature"`
	Samples             *int     `json:"samples"`
}

func main() {
	httpAddr := flag.String("http", "", "serve the Web console on this address (e.g. :8080)")
	calcFile := flag.String("calc", "", "evaluate a case JSON file and print the result")
	scanPath := flag.String("scan", "", "run a density sweep described by a JSON file")
	comparePath := flag.String("compare", "", "compare two case files and show scaling ratios")
	doCheck := flag.Bool("check", false, "run the model self-check invariants")
	flag.Parse()

	if *doCheck {
		if err := runCheck(); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	if *httpAddr != "" {
		if err := serveHTTP(*httpAddr); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *calcFile != "" {
		if err := runCalc(*calcFile); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	if *scanPath != "" {
		if err := runScan(*scanPath); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	if *comparePath != "" {
		// compare expects two paths; the second one is the next
		// positional argument.
		rest := flag.Args()
		if len(rest) != 1 {
			fmt.Fprintln(os.Stderr, "usage: debye-pl -compare base.json chg.json")
			os.Exit(2)
		}
		if err := runCompare(*comparePath, rest[0]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	flag.Usage()
	os.Exit(2)
}

// serveHTTP starts the embedded web console.
func serveHTTP(addr string) error {
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		return err
	}
	s := server.New(http.FS(sub), glowExample)
	return s.ListenAndServe(addr)
}

// runCheck runs the physical invariants and reports the outcome.
func runCheck() error {
	bad := plasma.SelfCheck()
	if len(bad) == 0 {
		fmt.Println("self check: all invariants hold")
		return nil
	}
	for _, v := range bad {
		fmt.Fprintln(os.Stderr, "violation:", v)
	}
	return fmt.Errorf("%d invariant(s) failed", len(bad))
}

// runCalc loads a case file, evaluates it and prints the text result.
func runCalc(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var cf caseFile
	if err := json.Unmarshal(data, &cf); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	in, err := toInput(cf)
	if err != nil {
		return err
	}
	res := plasma.Evaluate(in)
	fmt.Fprint(os.Stdout, res.String())
	return nil
}

// toInput converts a case file into a validated Input.
func toInput(cf caseFile) (plasma.Input, error) {
	if cf.ElectronTemperature == nil {
		return plasma.Input{}, fmt.Errorf("missing electron_temperature")
	}
	if cf.Density == nil {
		return plasma.Input{}, fmt.Errorf("missing density")
	}
	z := plasma.DefaultIonCharge
	if cf.IonCharge != nil {
		z = *cf.IonCharge
	}
	return plasma.ParseInput(*cf.ElectronTemperature, *cf.Density, z)
}

// runScan loads a scan description, runs the sweep and prints the
// summary with the fitted slope.
func runScan(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var sf scanFile
	if err := json.Unmarshal(data, &sf); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	scanner, err := scan.New(sf.toOptions())
	if err != nil {
		return err
	}
	res, stats, err := scanner.RunSummarised()
	if err != nil {
		return err
	}
	fmt.Fprint(os.Stdout, scan.Summary(res, stats))
	return nil
}

// runCompare loads two case files and prints the scaling table.
func runCompare(basePath, chgPath string) error {
	base, err := loadInput(basePath)
	if err != nil {
		return err
	}
	chg, err := loadInput(chgPath)
	if err != nil {
		return err
	}
	fmt.Fprint(os.Stdout, plasma.CompareText(base, chg))
	return nil
}

// loadInput reads a case file into a validated Input.
func loadInput(path string) (plasma.Input, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return plasma.Input{}, err
	}
	var cf caseFile
	if err := json.Unmarshal(data, &cf); err != nil {
		return plasma.Input{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return toInput(cf)
}

// toOptions maps a scan file onto scan options with defaults.
func (sf scanFile) toOptions() scan.Options {
	o := scan.Options{}
	if sf.DensityStart != nil {
		o.DensityStart = *sf.DensityStart
	}
	if sf.DensityEnd != nil {
		o.DensityEnd = *sf.DensityEnd
	}
	if sf.ElectronTemperature != nil {
		o.ElectronTemperature = *sf.ElectronTemperature
	}
	if sf.Samples != nil {
		o.Samples = *sf.Samples
	}
	o.ApplyDefaults()
	return o
}
