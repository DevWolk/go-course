package main

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
)

type Entry struct {
	Date        string // "Y-m-d"
	Description string
	Change      int // in cents
}

func FormatLedger(currency, locale string, entries []Entry) (string, error) {
	symbol, found := currencySymbols[currency]
	if !found {
		return "", fmt.Errorf("invalid or unknown currency %q", currency)
	}
	locInfo, found := locales[locale]
	if !found {
		return "", fmt.Errorf("invalid or unknown locale %q", locale)
	}
	entriesCopy := slices.Clone(entries)
	slices.SortFunc(entriesCopy, func(a, b Entry) int {
		// ISO dates sort nicely
		return cmp.Or(strings.Compare(a.Date, b.Date), strings.Compare(a.Description, b.Description), cmp.Compare(a.Change, b.Change))
	})
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%-10s | %-25s | %-13s\n",
		locInfo.translations["date"],
		locInfo.translations["descr"],
		locInfo.translations["change"])
	for _, entry := range entriesCopy {
		date, err := time.Parse("2006-01-02", entry.Date)
		if err != nil {
			return "", err
		}
		description := entry.Description
		if len(description) > 25 {
			description = description[:22] + "..."
		}
		fmt.Fprintf(&buf, "%-10s | %-25s | %13s\n",
			locInfo.dateString(date),
			description,
			locInfo.currencyString(symbol, entry.Change))
	}
	return buf.String(), nil
}

var currencySymbols = map[string]string{
	"USD": "$",
	"EUR": "€",
}

type localeInfo struct {
	currency     func(symbol string, cents int, negative bool) string
	dateFormat   string
	translations map[string]string
}

func (f localeInfo) currencyString(symbol string, cents int) string {
	negative := false
	if cents < 0 {
		cents *= -1
		negative = true
	}
	return f.currency(symbol, cents, negative)
}

func (f localeInfo) dateString(t time.Time) string {
	return t.Format(f.dateFormat)
}

var locales = map[string]localeInfo{
	"nl-NL": {
		currency:   dutchCurrencyFormat,
		dateFormat: "02-01-2006",
		translations: map[string]string{
			"date":   "Datum",
			"descr":  "Omschrijving",
			"change": "Verandering",
		},
	},
	"en-US": {
		currency:   americanCurrencyFormat,
		dateFormat: "01/02/2006",
		translations: map[string]string{
			"date":   "Date",
			"descr":  "Description",
			"change": "Change",
		},
	},
}

// The sign and amount are passed in separately to simplify some logic.
func dutchCurrencyFormat(symbol string, cents int, negative bool) string {
	var buf bytes.Buffer
	buf.WriteString(symbol)
	buf.WriteRune(' ')
	if negative {
		buf.WriteRune('-')
	}
	buf.WriteString(moneyToString(cents, ".", ","))
	buf.WriteRune(' ') // To keep alignment in report
	return buf.String()
}

func americanCurrencyFormat(symbol string, cents int, negative bool) string {
	var buf bytes.Buffer
	if negative {
		buf.WriteRune('(')
	}
	buf.WriteString(symbol)
	buf.WriteString(moneyToString(cents, ",", "."))
	if negative {
		buf.WriteRune(')')
	} else {
		buf.WriteRune(' ') // To keep alignment in report
	}
	return buf.String()
}

// Precondition: cents is not negative
func moneyToString(cents int, thousandsSep, decimalSep string) string {
	centsStr := fmt.Sprintf("%03d", cents) // Pad to 3 digits
	centsPart := centsStr[len(centsStr)-2:]
	rest := centsStr[:len(centsStr)-2]
	var parts []string
	for len(rest) > 3 {
		parts = append(parts, rest[len(rest)-3:])
		rest = rest[:len(rest)-3]
	}
	if len(rest) > 0 {
		parts = append(parts, rest)
	}
	revParts := make([]string, 0, len(parts))
	for _, part := range slices.Backward(parts) {
		revParts = append(revParts, part)
	}
	var buf bytes.Buffer
	buf.WriteString(strings.Join(revParts, thousandsSep))
	buf.WriteString(decimalSep)
	buf.WriteString(centsPart)
	return buf.String()
}
