# Student Course API Reflection

Working on this project helped me understand how to build a REST API using C# and ASP.NET Core. Before this assignment, I had more experience working with JavaScript and Node.js, so it was interesting to see how similar the process is in C#. I learned how to create API endpoints, work with HTTP methods, validate user input, and return the correct status codes.

One issue I ran into was testing the invalid POST request in PowerShell. When the API returned a 400 Bad Request response, PowerShell handled it as an error instead of displaying the response normally. I used a try/catch block to capture the HTTP status code and confirm that the API validation was working correctly.

I also learned how the frontend and backend communicate. I created a simple HTML page with JavaScript that uses the Fetch API to request course information from the ASP.NET Core backend. The browser then displays the courses, including their codes, titles, credits, and instructors. This helped me understand how an API can provide data to a user interface.

Overall, this assignment gave me more practice with C#, ASP.NET Core, and building applications that connect a backend API with a frontend.
