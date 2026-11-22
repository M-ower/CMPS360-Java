using StudentCourseApi.Models;

var builder = WebApplication.CreateBuilder(args);
var app = builder.Build();

// Serve the browser interface from wwwroot.
app.UseDefaultFiles();
app.UseStaticFiles();

// In-memory course collection with five sample courses.
var courses = new List<Course>
{
    new Course
    {
        Id = 1,
        Code = "CMPS360",
        Title = "Java Programming",
        Credits = 3,
        Instructor = "Professor Smith"
    },
    new Course
    {
        Id = 2,
        Code = "CMPS361",
        Title = "Web Programming",
        Credits = 3,
        Instructor = "Professor Johnson"
    },
    new Course
    {
        Id = 3,
        Code = "CMPS262",
        Title = "Database Management",
        Credits = 3,
        Instructor = "Professor Williams"
    },
    new Course
    {
        Id = 4,
        Code = "CMPS460",
        Title = "Mobile Application Development",
        Credits = 4,
        Instructor = "Professor Brown"
    },
    new Course
    {
        Id = 5,
        Code = "CMPS480",
        Title = "Software Engineering Capstone",
        Credits = 3,
        Instructor = "Professor Davis"
    }
};

// Validate course information.
static string? ValidateCourse(CourseRequest request)
{
    if (string.IsNullOrWhiteSpace(request.Code))
        return "Course code is required.";

    if (string.IsNullOrWhiteSpace(request.Title))
        return "Course title is required.";

    if (string.IsNullOrWhiteSpace(request.Instructor))
        return "Instructor name is required.";

    if (request.Credits < 1 || request.Credits > 6)
        return "Credits must be between 1 and 6.";

    return null;
}

// GET: Return all courses.
app.MapGet("/api/courses", () =>
{
    return Results.Ok(courses);
});

// GET: Return one course by ID.
app.MapGet("/api/courses/{id:int}", (int id) =>
{
    var course = courses.FirstOrDefault(c => c.Id == id);

    if (course == null)
        return Results.NotFound(new { message = "Course not found." });

    return Results.Ok(course);
});

// GET: Search courses by title using LINQ.
app.MapGet("/api/courses/search/{title}", (string title) =>
{
    var matchingCourses = courses
        .Where(c => c.Title.Contains(title, StringComparison.OrdinalIgnoreCase))
        .ToList();

    return Results.Ok(matchingCourses);
});

// POST: Add a new course.
app.MapPost("/api/courses", (CourseRequest request) =>
{
    var error = ValidateCourse(request);

    if (error != null)
        return Results.BadRequest(new { message = error });

    var newCourse = new Course
    {
        Id = courses.Count == 0 ? 1 : courses.Max(c => c.Id) + 1,
        Code = request.Code.Trim(),
        Title = request.Title.Trim(),
        Credits = request.Credits,
        Instructor = request.Instructor.Trim()
    };

    courses.Add(newCourse);

    return Results.Created($"/api/courses/{newCourse.Id}", newCourse);
});

// PUT: Update an existing course.
app.MapPut("/api/courses/{id:int}", (int id, CourseRequest request) =>
{
    var course = courses.FirstOrDefault(c => c.Id == id);

    if (course == null)
        return Results.NotFound(new { message = "Course not found." });

    var error = ValidateCourse(request);

    if (error != null)
        return Results.BadRequest(new { message = error });

    course.Code = request.Code.Trim();
    course.Title = request.Title.Trim();
    course.Credits = request.Credits;
    course.Instructor = request.Instructor.Trim();

    return Results.Ok(course);
});

// DELETE: Remove an existing course.
app.MapDelete("/api/courses/{id:int}", (int id) =>
{
    var course = courses.FirstOrDefault(c => c.Id == id);

    if (course == null)
        return Results.NotFound(new { message = "Course not found." });

    courses.Remove(course);

    return Results.NoContent();
});

app.Run();