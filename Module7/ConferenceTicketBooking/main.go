package main

import (
	"bufio"
	"fmt"
	"net/mail"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const conferenceCapacity = 50

// Booking stores information about a conference reservation.
type Booking struct {
	FirstName string
	LastName  string
	Email     string
	Tickets   int
}

// validateEmail checks whether an email address has a valid format.
func validateEmail(email string) bool {
	emailPattern := regexp.MustCompile(`^[A-Za-z0-9.!#$%&'*+/=?^_{}|~-]+@[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)

	parsedEmail, err := mail.ParseAddress(email)

	return err == nil && parsedEmail.Address == email &&
		emailPattern.MatchString(email)

}

// getRequiredInput asks for a value and rejects blank input.
func getRequiredInput(scanner *bufio.Scanner, prompt string) (string, bool) {
	for {
		fmt.Print(prompt)

		if !scanner.Scan() {
			return "", false
		}

		input := strings.TrimSpace(scanner.Text())

		if input == "" {
			fmt.Println("This field cannot be blank. Please try again.")
			continue
		}

		return input, true
	}

}

// getValidEmail asks for an email address and validates its format.
func getValidEmail(scanner *bufio.Scanner) (string, bool) {
	for {
		email, ok := getRequiredInput(scanner, "Enter your email: ")

		if !ok {
			return "", false
		}

		if !validateEmail(email) {
			fmt.Println("Invalid email address. Please enter a valid email.")
			continue
		}

		return email, true
	}

}

// getTicketQuantity validates the requested number of tickets.
func getTicketQuantity(scanner *bufio.Scanner, available int) (int, bool) {
	for {
		input, ok := getRequiredInput(scanner, "Enter number of tickets: ")

		if !ok {
			return 0, false
		}

		tickets, err := strconv.Atoi(input)

		if err != nil {
			fmt.Println("Invalid input. Please enter a whole number.")
			continue
		}

		if tickets <= 0 {
			fmt.Println("Ticket quantity must be greater than zero.")
			continue
		}

		if tickets > available {
			fmt.Printf("Only %d tickets are available. Please try again.\n", available)
			continue
		}

		return tickets, true
	}

}

// displayBookings displays all current customer bookings.
func displayBookings(bookings []Booking) {
	fmt.Println("\nCurrent bookings:")

	if len(bookings) == 0 {
		fmt.Println("No bookings have been made yet.")
		return
	}

	for i, booking := range bookings {
		fmt.Printf("%d. %s %s - %d tickets (%s)\n",
			i+1,
			booking.FirstName,
			booking.LastName,
			booking.Tickets,
			booking.Email)
	}

}

// askAnotherBooking asks whether the user wants another reservation.
func askAnotherBooking(scanner *bufio.Scanner) bool {
	for {
		answer, ok := getRequiredInput(scanner, "\nBook another reservation? (y/n): ")

		if !ok {
			return false
		}

		answer = strings.ToLower(answer)

		if answer == "y" {
			return true
		}

		if answer == "n" {
			return false
		}

		fmt.Println("Please enter y or n.")
	}

}

// displayFinalSummary displays the final booking and inventory totals.
func displayFinalSummary(bookings []Booking, remaining int) {
	totalTicketsSold := 0

	for _, booking := range bookings {
		totalTicketsSold += booking.Tickets
	}

	fmt.Println("\n========== Conference Summary ==========")
	fmt.Printf("Total bookings: %d\n", len(bookings))
	fmt.Printf("Tickets sold: %d\n", totalTicketsSold)
	fmt.Printf("Tickets remaining: %d\n", remaining)
	fmt.Println("=========================================")

}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	// Fixed array containing the three conference sessions.
	sessions := [3]string{
		"Opening Keynote",
		"Technology and Innovation",
		"Future of Software Development",
	}

	// Slice stores all valid conference bookings.
	bookings := []Booking{}

	remainingTickets := conferenceCapacity

	fmt.Println("Welcome to the Bison Up Conference!")
	fmt.Println("\nAvailable conference sessions:")

	for i, session := range sessions {
		fmt.Printf("%d. %s\n", i+1, session)
	}

	fmt.Printf("\nAvailable tickets: %d\n", remainingTickets)

	// Continue accepting bookings until the user exits or tickets sell out.
	for remainingTickets > 0 {
		fmt.Println("\n--- New Reservation ---")

		firstName, ok := getRequiredInput(scanner, "Enter your first name: ")
		if !ok {
			break
		}

		lastName, ok := getRequiredInput(scanner, "Enter your last name: ")
		if !ok {
			break
		}

		email, ok := getValidEmail(scanner)
		if !ok {
			break
		}

		tickets, ok := getTicketQuantity(scanner, remainingTickets)
		if !ok {
			break
		}

		// Save the valid booking and update available inventory.
		newBooking := Booking{
			FirstName: firstName,
			LastName:  lastName,
			Email:     email,
			Tickets:   tickets,
		}

		bookings = append(bookings, newBooking)
		remainingTickets -= tickets

		// Display booking confirmation.
		fmt.Printf("\nThanks %s %s for booking %d tickets.\n",
			firstName, lastName, tickets)
		fmt.Printf("Confirmation email address: %s\n", email)
		fmt.Printf("%d tickets remaining for Bison Up Conference.\n",
			remainingTickets)

		displayBookings(bookings)

		// Stop when all tickets have been sold.
		if remainingTickets == 0 {
			fmt.Println("\nAll conference tickets have been sold!")
			break
		}

		// Ask whether the user wants to make another reservation.
		if !askAnotherBooking(scanner) {
			break
		}
	}

	// Display final booking and ticket totals.
	displayFinalSummary(bookings, remainingTickets)

}
