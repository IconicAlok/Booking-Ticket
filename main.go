package main

import (
	"fmt"
	"strconv"
	"strings"
)

const confernceTicket int = 50

var remainingTickets uint = 50

var confernceName = "Go Conference"
var bookings = make([]map[string]string, 0)

func main() {

	// remainingTickets = -1
	// fmt.Printf("ConfernceTickets is %T , remainingTicket is %T , conferenceName is %T\n", confernceTicket, remainingTickets, confernceName)
	// fmt.Println("Welcome to", confernceName, "booking application")
	// fmt.Println("We have total of", confernceTicket, "tickets and", remainingTickets, "are still available.")

	greetUsers()

	for {
		firstName, lastName, email, userTickets := getUserInput()
		isValidName, isValidEmail, isValidTicketNumber := validateUserInput(firstName, lastName, email, userTickets)
		if isValidName && isValidEmail && isValidTicketNumber {
			bookTickets(userTickets, firstName, lastName, email)

			firstNames := getFirstNames()
			fmt.Printf("The firstName of bookings are: %v\n", firstNames)

			if remainingTickets == 0 {
				//end program
				fmt.Println("Our conference is booked out. Come back next year.")
				break
			}
		} else {
			// fmt.Printf("We only have %v tickets remaining tickets. So you can't book %v tickets\n", remainingTickets, userTickets)

			if !isValidName {
				fmt.Println("firstname or lastname your entered is too short")
			}
			if !isValidEmail {
				fmt.Println("email address you entered doesn't contain @ sign")
			}
			if !isValidTicketNumber {
				fmt.Println("number of ticket you entered is invalid")
			}
			fmt.Println("Your user data is invalid, try again")
		}
	}
}

func greetUsers() {
	fmt.Printf("Welcome to Go %v booking application\n", confernceName)
	fmt.Printf("We have total of %v tickets and %v are still available\n", confernceTicket, remainingTickets)
	fmt.Println("Gets your tickets here to attend")
}

func getFirstNames() []string {
	firstNames := []string{}
	for _, booking := range bookings {
		firstNames = append(firstNames, booking["firstName"])
	}
	return firstNames
}

func validateUserInput(firstName string, lastName string, email string, userTickets uint) (bool, bool, bool) {
	isValidName := len(firstName) >= 2 && len(lastName) >= 2
	isValidEmail := strings.Contains(email, "@")
	isValidTicketNumber := userTickets > 0 && userTickets <= remainingTickets
	return isValidName, isValidEmail, isValidTicketNumber
}

func getUserInput() (string, string, string, uint) {
	var firstName string
	var lastName string
	var email string
	var userTickets uint
	//ask user for their name
	fmt.Println("Enter your first name: ")
	fmt.Scan(&firstName)

	fmt.Println("Enter your last name: ")
	fmt.Scan(&lastName)

	fmt.Println("Enter your email: ")
	fmt.Scan(&email)

	fmt.Println("Enter your number of tickets: ")
	fmt.Scan(&userTickets)

	return firstName, lastName, email, userTickets
}
func bookTickets(userTickets uint, firstName string, lastName string, email string) {
	remainingTickets = remainingTickets - userTickets
	//create a map for a user.
	var userData = make(map[string]string)
	userData["firstName"] = firstName
	userData["lastName"] = lastName
	userData["numberOfTickets"] = strconv.FormatUint(uint64(userTickets), 10)

	bookings = append(bookings, userData)
	fmt.Printf("List of bookings is %v\n", bookings)
	fmt.Printf("Thank you %v %v for booking %v tickets. You will receive a confirmation email at %v\n", firstName, lastName, userTickets, email)
	fmt.Printf("%v tickets remaining for %v\n", remainingTickets, confernceName)
}
