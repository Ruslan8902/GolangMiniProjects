package valuteConverter

import "fmt"

// Курс валют относительно 1 USD
var rates = map[string]float64{
	"USD": 1.0,   // Доллар США
	"EUR": 0.92,  // Евро
	"RUB": 90.0,  // Российский рубль
	"JPY": 157.0, // Японская иена
	"CNY": 7.25,  // Китайский юань
	"GBP": 0.78,  // Британский фунт
	"KZT": 460.0, // Казахстанский тенге
	"TRY": 32.5,  // Турецкая лира
	"INR": 83.0,  // Индийская рупия
	"BRL": 5.12,  // Бразильский реал
	"AUD": 1.50,  // Австралийский доллар
	"CAD": 1.36,  // Канадский доллар
	"CHF": 0.89,  // Швейцарский франк
	"SEK": 10.8,  // Шведская крона
	"NOK": 10.5,  // Норвежская крона
}

func ratesToList() []string {
	currencies := make([]string, 0)
	for currency := range rates {
		currencies = append(currencies, currency)
	}
	return currencies
}

func convertToCurrency(amount float64, currency string) float64 {
	return amount * rates[currency]
}

func converterStartingText(currencies []string) {
	// генерируем слайс валют для удобства
	fmt.Println("Добро пожаловать в конвертер валют!")
	fmt.Println("Доступные валюты для конвертации:")
	for i, currency := range currencies {
		fmt.Printf("%d. %s\n", i+1, currency)
	}
}

func ConvertingProgram() {
	currencies := ratesToList()
	converterStartingText(currencies)

	var amount float64
	for {
		fmt.Println()
		fmt.Print("Введите сумму в USD: ")
		fmt.Scan(&amount)

		if amount <= 0 {
			fmt.Println("Сумма должна превышать 0!")
			continue
		}
		break
	}

	var choice int
	for {
		fmt.Println("Выберите номер валюты для конвертации из списка выше:")
		fmt.Scan(&choice)

		if choice <= 0 || choice > len(currencies) {
			fmt.Println("Неправильный выбор валюты!")
			continue
		}
		break
	}

	selectedCurrency := currencies[choice-1]
	convertedAmount := convertToCurrency(amount, selectedCurrency)

	fmt.Printf("%.2f USD = %.2f %s\n", amount, convertedAmount, selectedCurrency)
}
