// Command torpconverter converts timescripts between Fleshlight Launch,
// A10 Piston SA, and A10 Cyclone SA formats.
//
// Usage:
//
//	torpconverter --from <type> --to <type> <input_file> [--output <file>]
//
// Supported types: fll, a10piston, a10cyclone
// A10 Piston SA ↔ A10 Cyclone SA conversions use an intermediate FLL temp file.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	torpc "github.com/tin9tt/torpconverter-go"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("torpconverter", flag.ContinueOnError)
	from := fs.String("from", "", "source format: fll | a10piston | a10cyclone")
	to := fs.String("to", "", "target format: fll | a10piston | a10cyclone")
	output := fs.String("output", "", "output file path (default: <input>_converted.<ext>)")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if *from == "" || *to == "" {
		fs.Usage()
		return fmt.Errorf("--from and --to are required")
	}
	if fs.NArg() == 0 {
		return fmt.Errorf("input file is required")
	}

	inputPath := fs.Arg(0)

	// Determine output path.
	outPath := *output
	if outPath == "" {
		outPath = defaultOutputPath(inputPath, *to)
	}

	// Open input.
	inFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer inFile.Close()

	// Open output.
	outFile, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	defer outFile.Close()

	// Convert.
	if err := convert(*from, *to, inFile, outFile); err != nil {
		return err
	}

	fmt.Printf("converted %s → %s\n", inputPath, outPath)
	return nil
}

func convert(from, to string, in *os.File, out *os.File) error {
	switch strings.ToLower(from) + "_" + strings.ToLower(to) {
	case "fll_a10piston":
		sheet, err := torpc.ReadFLL(in)
		if err != nil {
			return err
		}
		return torpc.WriteA10Piston(out, torpc.FLLToA10Piston(sheet))

	case "a10piston_fll":
		rows, err := torpc.ReadA10Piston(in)
		if err != nil {
			return err
		}
		return torpc.WriteFLL(out, torpc.A10PistonToFLL(rows))

	case "fll_a10cyclone":
		sheet, err := torpc.ReadFLL(in)
		if err != nil {
			return err
		}
		return torpc.WriteA10Cyclone(out, torpc.FLLToA10Cyclone(sheet))

	case "a10cyclone_fll":
		rows, err := torpc.ReadA10Cyclone(in)
		if err != nil {
			return err
		}
		return torpc.WriteFLL(out, torpc.A10CycloneToFLL(rows))

	case "a10piston_a10cyclone":
		rows, err := torpc.ReadA10Piston(in)
		if err != nil {
			return err
		}
		return torpc.WriteA10Cyclone(out, torpc.A10PistonToA10Cyclone(rows))

	case "a10cyclone_a10piston":
		rows, err := torpc.ReadA10Cyclone(in)
		if err != nil {
			return err
		}
		return torpc.WriteA10Piston(out, torpc.A10CycloneToA10Piston(rows))

	default:
		return fmt.Errorf("unsupported conversion: %s → %s", from, to)
	}
}

// defaultOutputPath derives an output file path from the input path and target format.
func defaultOutputPath(input, toFormat string) string {
	ext := extensionForFormat(toFormat)
	base := strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
	dir := filepath.Dir(input)
	return filepath.Join(dir, base+"_converted"+ext)
}

func extensionForFormat(format string) string {
	switch strings.ToLower(format) {
	case "fll":
		return ".funscript"
	case "a10piston", "a10cyclone":
		return ".csv"
	default:
		return ".out"
	}
}
