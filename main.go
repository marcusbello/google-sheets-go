package main

import (
	"context"
	"log"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

func main() {
	// Set up Google Sheets API client
	options := []option.ClientOption{
		option.WithCredentialsFile("./config/config.json"),
		option.WithScopes(sheets.SpreadsheetsScope),
	}

	ctx := context.Background()
    // Create a new Sheets service
	srv, err := sheets.NewService(ctx, options...)
    if err != nil {
        log.Fatalf("Unable to create Sheets service: %v", err)
    }

	sheet, err := srv.Spreadsheets.Create(&sheets.Spreadsheet{
		Properties: &sheets.SpreadsheetProperties{
			Title: "Financial Data",
		},
	}).Do()
	if err != nil {
		log.Fatalf("Unable to create spreadsheet: %v", err)
	}

	log.Printf("Created spreadsheet with ID: %s", sheet.SpreadsheetId)

	// Access a specific spreadsheet
	spreadsheetId := "11_M38Xl9iGgWhcL8WIIxi3gRJWC7j6997BuuobzNs90"
	readRange := "Sheet1!A1:G1"
	// Sample financial data
	var totalAnnualIncome float64 = 2000000.00
	var annualRent float64 = 500000.00
	var taxAmount float64 = 20000.00
	var deductions float64 = 150000.00
	// Calculations
	etr := (taxAmount / totalAnnualIncome) * 100
	monthlyTaxAmount := taxAmount / 12
	monthlyRent := annualRent / 12
	// Append data to the spreadsheet
	_, err = srv.Spreadsheets.Values.Append(spreadsheetId, readRange, &sheets.ValueRange{
		Values: [][]interface{}{
			{totalAnnualIncome, annualRent, deductions, taxAmount, etr, monthlyTaxAmount, monthlyRent},
		},
	}).ValueInputOption("RAW").Do()
	if err != nil {
		log.Fatalf("Unable to append data to sheet: %v", err)
	}
	// Log the results
	log.Printf("ETR: %.2f%%, Monthly Tax: %.2f, Monthly Rent: %.2f", etr, monthlyTaxAmount, monthlyRent)
}