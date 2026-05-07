package main

import (
	"fmt"
	"math"
)

const inflationRate = 2.5

func main() {
	futureValue, realFutureValue := calculateInvestmentValues()
	formattedFV, formattedRFV := formatValues(futureValue, realFutureValue)

	fmt.Print(formattedFV, formattedRFV)
}

func getInvestmentInput() (float64, float64, float64) {
	var investmentAmount float64
	var expectedReturnRate float64
	var years float64

	fmt.Print("Enter the investment amount: ")
	fmt.Scan(&investmentAmount)

	fmt.Print("Enter the expected return rate: ")
	fmt.Scan(&expectedReturnRate)

	fmt.Print("Enter the number of years: ")
	fmt.Scan(&years)

	return investmentAmount, expectedReturnRate, years
}

func calculateFutureValue(investmentAmount, expectedReturnRate, years float64) float64 {
	return investmentAmount * math.Pow(1+expectedReturnRate/100, years)
}

func calculateRealFutureValue(futureValue, inflationRate, years float64) float64 {
	return futureValue / math.Pow(1+inflationRate/100, years)
}

func calculateInvestmentValues() (float64, float64) {
	investmentAmount, expectedReturnRate, years := getInvestmentInput()

	futureValue := calculateFutureValue(investmentAmount, expectedReturnRate, years)
	realFutureValue := calculateRealFutureValue(futureValue, inflationRate, years)

	return futureValue, realFutureValue
}

func formatValues(futureValue, realFutureValue float64) (string, string) {
	formattedFV := fmt.Sprintf("Future Value: %.2f\n", futureValue)
	formattedRFV := fmt.Sprintf("Real Future Value: %.2f\n", realFutureValue)

	return formattedFV, formattedRFV
}
