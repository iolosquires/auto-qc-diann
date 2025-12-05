package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/ini.v1"
)

func BuildDiannCommandArgs(files []string, outDir, fasta string) []string {
	args := []string{}

	// add each --f
	for _, f := range files {
		args = append(args, "--f", f)
	}

	// the rest of your DIA-NN arguments
	args = append(args,
		"--lib", "",
		"--threads", "64",
		"--verbose", "1",
		"--out", outDir+"\\report.parquet",
		"--qvalue", "0.01",
		"--matrices",
		"--out-lib", outDir+"\\report-lib.parquet",
		"--gen-spec-lib",
		"--fasta", fasta,
		"--fasta-search",
		"--met-excision",
		"--min-pep-len", "7",
		"--max-pep-len", "30",
		"--min-pr-mz", "300",
		"--max-pr-mz", "1800",
		"--min-pr-charge", "1",
		"--max-pr-charge", "4",
		"--min-fr-mz", "200",
		"--max-fr-mz", "1800",
		"--cut", "K*,R*",
		"--missed-cleavages", "1",
		"--unimod4",
		"--rt-profiling",
		"--temp", outDir,
	)

	return args
}

func ReadDiannStatsOuput(report_path string, qc_amount string, method string, note string) ([][]string, error) {

	f, err := os.Open(report_path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// 2. Configure TSV reader
	reader := csv.NewReader(f)
	reader.Comma = '\t' // TSV delimiter

	// 3. Read all rows
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var selected [][]string
	re := regexp.MustCompile(`\d{8}`)

	for idx, row := range rows {

		if idx == 0 {
			continue
		}

		// extract date from row[0] if needed
		dateStr := re.FindString(row[0])
		row[0] = dateStr

		newRow := append(
			row[:1],
			append([]string{note, qc_amount, method}, row[1:]...)...,
		)
		selected = append(selected, newRow)
	}
	return selected, nil
}

type Config struct {
	run_search       bool
	search_root      string
	search_pattern   string
	diann_path       string
	output_path      string
	fasta_path       string
	qc_amount        string
	method           string
	note             string
	sheet_credential string
}

func LoadConfig() (*Config, error) {

	cfg, err := ini.Load("config.ini")
	if err != nil {
		return nil, err
	}

	config := &Config{
		run_search:     cfg.Section("search parameters").Key("run_search").MustBool(false),
		search_root:    cfg.Section("search parameters").Key("search_root").String(),
		search_pattern: cfg.Section("search parameters").Key("search_pattern").String(),

		qc_amount: cfg.Section("qc parameters").Key("qc_amount").String(),
		method:    cfg.Section("qc parameters").Key("method").String(),
		note:      cfg.Section("qc parameters").Key("note").String(),

		diann_path:       cfg.Section("paths").Key("diann_path").String(),
		output_path:      cfg.Section("paths").Key("output_path").String(),
		fasta_path:       cfg.Section("paths").Key("fasta_path").String(),
		sheet_credential: cfg.Section("paths").Key("sheet_credential").String(),
	}

	return config, nil
}

func DetectMachine(searchRoot string) string {
	if strings.Contains(strings.ToLower(searchRoot), "astral") {
		return "Astral"
	}
	if strings.Contains(strings.ToLower(searchRoot), "bstral") {
		return "Bstral"
	}
	return ""
}

func findRawFiles(root string, pattern string) ([]string, error) {
	var found []string

	re, err := regexp.Compile(pattern)
	if err != nil {
		log.Fatalf("Invalid regex pattern: %v", err)
	}

	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			log.Printf("Skipping %s", path)
			return nil
		}

		// Skip directories — but still traverse them
		if d.IsDir() {
			return nil
		}

		if re.MatchString(d.Name()) {

			found = append(found, path)
		}

		return nil
	})

	if err != nil {
		log.Fatalf("Error walking directory: %v", err)
	}

	return found, err
}

func CheckDirectoryExists(dir string) {

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		fmt.Println(dir, "does not exist")
		os.Exit(1)

	} else {
		fmt.Println("The provided directory named", dir, "exists")

	}
}

func main() {

	config, err := LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	CheckDirectoryExists(config.diann_path)
	CheckDirectoryExists(config.fasta_path)
	CheckDirectoryExists(config.output_path)
	CheckDirectoryExists(config.search_root)

	// Run below if run_search is true in config.ini
	if config.run_search {

		fmt.Println("run_search is set to true in config.ini. Running Search....")

		raw_files, err := findRawFiles(config.search_root, config.search_pattern)
		if err != nil {
			log.Fatalf("Error finding raw files: %v", err)
		}

		fmt.Printf("Found %d raw files matching pattern '%s'\n", len(raw_files), config.search_pattern)

		//function to make Diann command.
		// from your WalkDir search

		raw_files_copy := make([]string, 0, len(raw_files))

		for _, raw_file := range raw_files {

			fmt.Printf("Moving %s to output_path", raw_file)
			//windows copy command.
			copy_cmd := exec.Command("cmd", "/C", "copy", raw_file, config.output_path)
			copy_cmd.Stdout = os.Stdout
			copy_cmd.Stderr = os.Stderr
			err = copy_cmd.Run()
			if err != nil {
				log.Fatalf("Failed to copy: %s", raw_file)
			}

			//Create new filename for copied raw file.
			filename := filepath.Base(raw_file)
			newPath := filepath.Join(config.output_path, filename)
			raw_files_copy = append(raw_files_copy, newPath)

		}

		args := BuildDiannCommandArgs(raw_files_copy, config.output_path, config.fasta_path)

		cmd := exec.Command(config.diann_path, args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		err = cmd.Run()
		if err != nil {
			log.Fatalf("Failed to run DIA-NN: %v", err)
		}

	}
	var selectedAll [][]string

	selectedAll, err = ReadDiannStatsOuput(filepath.Join(config.output_path, "report.stats.tsv"), config.qc_amount, config.method, config.note)
	if err != nil {
		log.Fatalf("Failed reading DIA-NN stats output: %v", err)
	}

	// Upload to Google Sheet

	machine := DetectMachine(config.search_root)

	err = AppendToSheet(
		"1nJXlpnj8b0jO9WeNu1c5WFrh84iBy-CoG1a3fUsoyoM",
		machine+"!A:A",
		selectedAll,
		config.sheet_credential,
	)

	if err != nil {
		log.Fatalf("Failed uploading to Google Sheet: %v", err)
	}

	fmt.Println("Upload complete:", len(selectedAll), "rows uploaded.")

}
