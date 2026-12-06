\# Conference Ticket Booking System



\## Project Description



This project is a console-based Conference Ticket Booking System written in Go. It was created for Module 7 of CMPS360.



The program allows customers to reserve tickets for the Bison Up Conference. The conference has a maximum capacity of 50 tickets.



\## Features



\- Displays three available conference sessions.

\- Stores customer information using a Booking struct.

\- Uses a slice to maintain multiple bookings.

\- Validates first names and last names.

\- Checks email address formats.

\- Validates ticket quantities.

\- Prevents bookings that exceed available tickets.

\- Updates the remaining ticket inventory after each successful booking.

\- Displays current bookings and a final conference summary.

\- Allows customers to make multiple reservations or exit.



\## Technologies Used



\- Go programming language

\- Go standard library

\- Arrays, slices, structs, functions, and loops



\## How to Run



1\. Install Go on your computer.

2\. Open PowerShell in the project folder.

3\. Run the following command:



```powershell

go run .

```



\## How It Works



The program starts with 50 available tickets. Customers enter their first name, last name, email address, and the number of tickets they want.



The program validates the information before saving a reservation. If the information is valid, the booking is added to the booking list and the available ticket count is updated.



Customers can continue making reservations until they choose to exit or all tickets are sold.



At the end, the program displays the total number of bookings, tickets sold, and tickets remaining.



\## Project Files



\- `main.go` - Main application code.

\- `go.mod` - Go module configuration.

\- `README.md` - Project documentation.

\- `test-results.txt` - Program testing results.

