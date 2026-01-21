package main

import (
	"flag"
	"fmt"
)

/*
	water freezing point is 273.15
	|C| = K - wfp
	|K| = C + wfp
	|F| = |C|
*/

const (	
	Celsius = "Celsius"
	Fahrenheit = "Fahrenheit"
	Kelvin = "Kelvin"
	WFP = 32.0
	KWFP = 273.15
	HELP = `
		Temperature Converter App
		Desc: You can convert between Celsius, Fahrenheit and Kelvin

		Flags:
		--from: Temperature you want to convert from e,g Celsius
		--to: Temperature you want to convert to e.g Fahrenheit
		--n: Number to convert
	`
)
func main() {
	var from string
	var to string
	var num float64

	flag.StringVar(&from, "from", Celsius, "Temperature to convert from")
	flag.StringVar(&to, "to", Fahrenheit, "Target temperature")
	flag.Float64Var(&num, "n", 0.0, "Number to convert")
	flag.Parse()
	fmt.Println("Temperature Converter!!")

	result, err := Converter(from, to, num)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Printf("%s: %.2f\n%s: %.2f\n", from, num, to, result)
}

func Converter(from, to string, n float64) (float64, error) {
	if from == Celsius && to == Fahrenheit {
		return celsiusToFahrenheit(n), nil
	} else if from == Fahrenheit && to == Celsius {
		return fahrenheitToCelsius(n), nil
	} else if from == Celsius && to == Kelvin {
		return celciusToKelvin(n), nil
	} else if from == Kelvin && to == Celsius {
		return kelvinToCelcius(n), nil
	} else if from == Fahrenheit && to == Kelvin {
		return fahrenheitToCelsius(n), nil
	} else if from == Kelvin && to == Fahrenheit {
		return kelvinToFahrenheit(n), nil
	}

	return 0.0, fmt.Errorf("unsupported conversion")
}

func celsiusToFahrenheit(celciusNumber float64) float64 {
	return (9.0/5.0) * celciusNumber + WFP
}

func fahrenheitToCelsius(fahrenheitNumber float64) float64 {
	return (5.0/9.0) * (fahrenheitNumber - WFP)
}

func kelvinToCelcius(celciusNumber float64) float64 {
	return celciusNumber - KWFP
}

func celciusToKelvin(kelvinNumber float64) float64 {
	return kelvinNumber + KWFP
}

func fahrenheitToKelvin(f float64) float64 {
	return (5.0/9.0) * (f - 32) + KWFP
}

func kelvinToFahrenheit(k float64) float64 {
	return (9.0/5.0) * (k - KWFP) + WFP
}
