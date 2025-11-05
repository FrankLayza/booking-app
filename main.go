package main

import "fmt"

func main() {

	conferenceName := "GO Conference"
	const conferenceTickets int = 50
	var remainingTickets uint = 50
	//var bookings [50]string  -- format of defining arrays in Go
	var bookings []string

	fmt.Printf("Welcome to %v Booking App\n", conferenceName)
	fmt.Printf("We have total of %v tickets and %v are still available.\n", conferenceTickets, remainingTickets)
	fmt.Println("GET YOUR TICKET HERE")


	var firstName string
	var lastName string
	var email string
	var userTicket int
	// ask the user for their name
	fmt.Println("Enter your first name:")
	fmt.Scan(&firstName)

	fmt.Println("Enter your last name:")
	fmt.Scan(&lastName)

	fmt.Println("Enter your email address:")
	fmt.Scan(&email)

	fmt.Println("Enter the number of tickets:")
	fmt.Scan(&userTicket)

	bookings = append(bookings, firstName + " " + lastName)



	remainingTickets = remainingTickets - uint(userTicket)

	fmt.Printf("Thank you %v %v for booking %v tickets. You will receive a confirmation email at %v\n", firstName, lastName, userTicket, email)
	fmt.Printf("%v tickets remainig for %v\n", remainingTickets, conferenceName)
	fmt.Printf("These are all our bookings: %v\n", bookings)
}

