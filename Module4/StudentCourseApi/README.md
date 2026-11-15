# Student Course API

## Project Overview

This project is a Student Course API built with C# and ASP.NET Core using .NET 10. It allows users to view, add, update, and delete student courses through REST API endpoints.

The project also includes a simple HTML and JavaScript page that uses the Fetch API to retrieve and display course information in a browser.

Course information is stored in an in-memory list. This means the sample data resets when the application is restarted.

## Technologies Used

- C#
- ASP.NET Core
- .NET 10
- HTML
- CSS
- JavaScript
- REST API
- JSON

## Project Setup

### Requirements

- .NET 10 SDK
- Visual Studio Code or another C# editor

### Run the Application

Open a terminal in the `StudentCourseApi` project folder and run:

```powershell
dotnet restore
dotnet build
dotnet run --urls http://localhost:5050
```

The API will be available at:

`http://localhost:5050`

The browser course catalog will be available at:

`http://localhost:5050`

## Sample Courses

The application starts with five sample courses:

- CMPS360 – Java Programming
- CMPS361 – Web Programming
- CMPS262 – Database Management
- CMPS460 – Mobile Application Development
- CMPS480 – Software Engineering Capstone

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/courses` | Get all courses |
| GET | `/api/courses/{id}` | Get a course by ID |
| POST | `/api/courses` | Create a new course |
| PUT | `/api/courses/{id}` | Update an existing course |
| DELETE | `/api/courses/{id}` | Delete a course |

## Example JSON Request

The following JSON can be used when creating or updating a course:

```json
{
  "code": "CMPS370",
  "title": "Cloud Computing",
  "credits": 3,
  "instructor": "Professor Wilson"
}
```

## Validation and Error Handling

The API checks that:

- Course code is not blank.
- Course title is not blank.
- Instructor name is not blank.
- Credits must be between 1 and 6.

Invalid course information returns HTTP 400 Bad Request.

If a requested course does not exist, the API returns HTTP 404 Not Found.

Successful creation returns HTTP 201 Created. Successful updates return HTTP 200 OK, and successful deletions return HTTP 204 No Content.

## Browser Interface

The application includes a browser-based Student Course Catalog located in `wwwroot/index.html`.

The page uses JavaScript `fetch()` to request course information from `/api/courses`. It displays each course's code, title, credits, and instructor.

## Testing and Evidence

The API was tested using PowerShell and browser testing.

The `Evidence` folder contains eight screenshots showing:

1. Retrieving all courses.
2. Retrieving a course by ID.
3. Receiving a 404 response for a missing course.
4. Creating a course successfully.
5. Receiving a 400 response for invalid course information.
6. Updating a course successfully.
7. Deleting a course successfully.
8. Viewing the browser-based course catalog.

## Important Note

This project uses in-memory storage instead of a database. Any courses added or changed during testing will reset when the application is restarted.