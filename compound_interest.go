package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// CompoundInterest calculates compound interest using math.Pow
func CompoundInterest(principal float64, rate float64, years int, timesPerYear int) float64 {
	n := float64(timesPerYear)
	t := float64(years)
	amount := principal * math.Pow(1+(rate/n), n*t)
	return amount
}

func main() {
	// Remove old file only once at the start
	os.Remove("result_of_interest_calculation.txt")

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Compound Interest Calculator Program")

	for {
		principal := readFloat(reader, "Enter principal amount: ")
		rate := readFloat(reader, "Enter annual interest rate (e.g., 5 for 5%): ") / 100
		years := int(readFloat(reader, "Enter number of years to deposit: "))
		fmt.Println(">>> 1 = once per year, 2 = twice per year, 4 = quarterly, 12 = monthly, 365 = daily <<<")
		timesPerYear := int(readFloat(reader, "Enter number of times interest is compounded per year: "))

		amount := CompoundInterest(principal, rate, years, timesPerYear)

		// Display results in console
		fmt.Printf("Total amount after %d years: %.2f\n", years, amount)
		var message string
		if amount >= 2*principal {
			message = ">>> Total amount has more than doubled the principal! <<<"
		} else if amount > principal {
			message = ">>> Total amount has increased from the principal <<<"
		} else {
			message = ">>> Total amount did not increase from the principal <<<"
		}
		fmt.Println(message)

		// Save results to file
		saveResult(principal, rate, years, timesPerYear, amount, message)

		// Ask user whether to calculate again or exit
		fmt.Print("\nDo you want to calculate again? (y/n): ")
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))

		if answer != "y" && answer != "yes" {
			fmt.Println("Thank you for using the program!")
			break
		}

		fmt.Println("\n--- Starting a new calculation ---")
	}
}

func readFloat(reader *bufio.Reader, prompt string) float64 {
	for {
		fmt.Print(prompt)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		value, err := strconv.ParseFloat(input, 64)
		if err != nil {
			fmt.Println("Please enter a valid number")
			continue
		}
		return value
	}
}

// Save results to file
func saveResult(principal, rate float64, years, timesPerYear int, amount float64, message string) {
	// Open file in append mode
	file, err := os.OpenFile("result_of_interest_calculation.txt", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println("Unable to open file:", err)
		return
	}
	defer file.Close()

	text := fmt.Sprintf(
		"Principal: %.2f, Interest Rate: %.2f%%, Years: %d, Compounds per year: %d, Total Amount: %.2f, Status: %s\n",
		principal, rate*100, years, timesPerYear, amount, message,
	)

	_, err = file.WriteString(text)
	if err != nil {
		fmt.Println("Unable to write to file:", err)
	}
}
