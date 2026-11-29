package main

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestConfigureDecimalJSONEncodesNumbers(t *testing.T) {
	previous := decimal.MarshalJSONWithoutQuotes
	t.Cleanup(func() { decimal.MarshalJSONWithoutQuotes = previous })

	decimal.MarshalJSONWithoutQuotes = false
	configureDecimalJSON()

	if !decimal.MarshalJSONWithoutQuotes {
		t.Fatal("configureDecimalJSON() did not enable numeric decimal JSON")
	}
}
