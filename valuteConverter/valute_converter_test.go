package valuteConverter

import (
	"testing"
)

func TestValuteConverter(t *testing.T) {
	t.Run("Test USD convertion to Rubles", func(t *testing.T) {
		got := convertToCurrency(1000, "RUB")
		want := 90000.00
		assertCorrectMessage(t, got, want)
	})

	t.Run("Test USD convertion to USD", func(t *testing.T) {
		got := convertToCurrency(1000, "USD")
		want := 1000.00
		assertCorrectMessage(t, got, want)
	})

	t.Run("Test USD convertion to CHF", func(t *testing.T) {
		got := convertToCurrency(1000, "CHF")
		want := 890.00
		assertCorrectMessage(t, got, want)
	})
}

func assertCorrectMessage(t testing.TB, got, want float64) {
	t.Helper()
	if got != want {
		t.Errorf("got %f want %f", got, want)
	}
}
