\# Module 3 – Spring Boot Application



\## Project Overview



For this module, I cloned the Spring Boot project from Jeff Seaman's GitHub repository and used the initial project as my starting point.



I modified the HelloController.java file to create four different URL paths. Each path displays a different message related to a car parts store.



\## Four URL Paths



1\. `/` – Displays a welcome message.

2\. `/about` – Provides information about the car parts store.

3\. `/cars` – Displays a list of available car parts.

4\. `/status` – Displays whether the store is open or closed.



\## Conditional Statements



I added an if/else conditional statement to the `/status` path.



The program checks the currentHour variable:

\- If the hour is between 9 AM and 5 PM, the store displays OPEN.

\- Otherwise, the store displays CLOSED.



I tested both conditions by changing the currentHour value to 14 and 20. Both results worked correctly.



\## Technologies Used



\- Java 17

\- Spring Boot 3.2.0

\- Maven

\- Spring Web

\- Visual Studio Code

\- Git and GitHub



\## Testing



I ran the application on port 8081 and tested all four URL paths using a web browser.



All four paths displayed their expected messages, and both conditional outcomes worked successfully.



\## Original Repository



https://github.com/jeffreyjseamanppu/gs-spring-boot.git



\## Author



Ghaith Al-Darwash

