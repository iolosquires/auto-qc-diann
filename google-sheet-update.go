package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

func loadCredentials(credential_file string) ([]byte, error) {

	// Look for ANY .json file in current directory
	matches, err := filepath.Glob(credential_file)
	if err != nil {
		return nil, err
	}

	if len(matches) == 0 {
		return nil, fmt.Errorf("no .json credentials file found")
	}
	// Use the first JSON file found
	filename := matches[0]

	return os.ReadFile(filename)
}

func AppendToSheet(sheetID string, writeRange string, rows [][]string, sheet_credential string) error {

	// ----------------------
	// Convert [][]string → [][]interface{}
	// ----------------------
	values := make([][]interface{}, len(rows))
	for i, row := range rows {
		values[i] = make([]interface{}, len(row))
		for j, v := range row {
			values[i][j] = v
		}
	}

	// ----------------------
	// Create Google Sheets client
	// ----------------------
	ctx := context.Background()

	cred, err := loadCredentials(sheet_credential)

	if err != nil {
		return err
	}

	conf, err := google.JWTConfigFromJSON(cred, sheets.SpreadsheetsScope)
	if err != nil {
		return err
	}

	client := conf.Client(ctx)

	srv, err := sheets.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return err
	}

	// ----------------------
	// Append operation
	// ----------------------
	vr := &sheets.ValueRange{Values: values}

	_, err = srv.Spreadsheets.Values.Append(sheetID, writeRange, vr).
		ValueInputOption("RAW").
		InsertDataOption("INSERT_ROWS").
		Do()

	return err
}
