\# Student Grade Analyzer



\## Project Description

This is a command-line Go program that asks the user to enter five student grades between 0 and 100. It calculates the average, highest grade, lowest grade, and final letter grade.



\## Features

\- Accepts five valid grades.

\- Rejects invalid, negative, and above-100 grades.

\- Calculates the average grade.

\- Finds the highest and lowest grades.

\- Assigns a letter grade based on the average.

\- Displays a formatted report.



\## Letter Grade Scale

\- A: 90–100

\- B: 80–89.99

\- C: 70–79.99

\- D: 60–69.99

\- F: Below 60



\## Functions

\- `calculateAverage()` calculates the average.

\- `findHighest()` finds the highest grade.

\- `findLowest()` finds the lowest grade.

\- `getLetterGrade()` determines the letter grade.



\## How to Run

1\. Install Go.

2\. Open PowerShell in the StudentGradeAnalyzer folder.

3\. Run:



```powershell

go run .

```



4\. Enter five grades between 0 and 100.

5\. Review the Student Grade Report.



\## Requirements

\- Go programming language.

\- Go module initialized with `go.mod`.



\## Testing

The program was tested with:

\- Regular grades.

\- Five zeros.

\- Five hundreds.

\- An exact letter-grade boundary.

\- Negative input.

\- Nonnumeric input.</Writing

