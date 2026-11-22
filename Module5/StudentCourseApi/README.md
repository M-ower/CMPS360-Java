# Student Course API

## Project Overview

This project is a Student Course API built with C# and ASP.NET Core using .NET 10. It allows users to view, add, update, delete, and search student courses through REST API endpoints.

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
- LINQ

## Project Setup

### Requirements

- .NET 10 SDK
- Visual Studio Code or another C# editor

### Run the Application

Open a terminal in the `StudentCourseApi` project folder and run:

```powershell
dotnet restore
dotnet build
dotnet run --urls http://localhost:5015
```

The API and browser course catalog will be available at:

`http://localhost:5015`

## Sample Courses

The application starts with five sample courses:

- CMPS360 - Java Programming
- CMPS361 - Web Programming
- CMPS262 - Database Management
- CMPS460 - Mobile Application Development
- CMPS480 - Software Engineering Capstone

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/courses` | Get all courses |
| GET | `/api/courses/{id}` | Get a course by ID |
| GET | `/api/courses/search/{title}` | Search courses by title using LINQ |
| POST | `/api/courses` | Create a new course |
| PUT | `/api/courses/{id}` | Update an existing course |
| DELETE | `/api/courses/{id}` | Delete a course |

## Search Courses

The API includes an additional GET endpoint that searches courses by title.

Example:

`http://localhost:5015/api/courses/search/Java`

The search uses LINQ and ignores capitalization. For example, searching for `database` will find `Database Management`.

If no courses match the search, the API returns an empty list.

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

## HTTP Status Codes

| Status Code | Description |
|---|---|
| 200 OK | Request completed successfully |
| 201 Created | New course created successfully |
| 204 No Content | Course deleted successfully |
| 400 Bad Request | Invalid course information |
| 404 Not Found | Requested course does not exist |

## Browser Interface

The application includes a browser-based Student Course Catalog located in `wwwroot/index.html`.

The page uses JavaScript `fetch()` to request course information from `/api/courses`. It displays each course's code, title, credits, and instructor.

## Testing and Evidence

The API was tested using PowerShell and browser testing.

The `Evidence` folder contains screenshots from project testing. The assignment evidence should demonstrate:

1. Retrieving all courses.
2. Retrieving a course by ID.
3. Creating a course successfully.
4. Updating a course successfully.
5. Deleting a course successfully.
6. Searching courses using the LINQ endpoint.
7. Receiving a 400 response for invalid course information.
8. Receiving a 404 response for a missing course.
9. Viewing the browser-based course catalog