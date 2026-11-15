
namespace StudentCourseApi.Models;

public class CourseRequest
{
    public string Code { get; set; } = string.Empty;

    public string Title { get; set; } = string.Empty;

    public int Credits { get; set; }

    public string Instructor { get; set; } = string.Empty;
}
