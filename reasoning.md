# Reasoning and Approach
## What was the task
The task was to build a backend API in Go to manage users with their name and date of birth.  
The important requirement was that the user’s age should not be stored in the database, but should be calculated dynamically whenever user details are fetched.
## How I approached the problem
I first understood that date of birth is permanent data, but age changes every year.  
So I decided to store only the DOB in the database and calculate the age at runtime using Go’s time package.
To keep the project organized and easy to understand, I followed a simple layered structure instead of writing everything in one file.
## Project structure and why I used it
- `cmd/server/main.go`  
  This is the entry point of the application. The server starts from here.
- `handler`  
  This layer handles HTTP requests and responses. It does not contain business logic.
- `service`  
  This layer contains business logic, such as calculating the user’s age.
- `repository`  
  This layer is responsible for database operations. It communicates with the database using SQLC-generated code.
- `models`  
  This folder contains data structures used across the application.
- `routes`  
  All API routes are defined in one place to keep routing clean.
This separation makes the code easier to read, debug, and extend later.
## Why age is calculated dynamically
Age is not stored in the database because:
- Age changes with time
- Stored age would become incorrect after a year
- Calculating age dynamically always gives the correct result
I calculate age using the current date and the user’s date of birth whenever data is returned.
## Technologies used and reasons
- **Go**: Simple, fast, and well suited for backend services.
- **Fiber**: Lightweight and easy framework for building REST APIs.
- **PostgreSQL**: Reliable relational database.
- **SQLC**: Generates type-safe Go code from SQL queries, reducing runtime SQL errors.
- **Validator**: Ensures request data is valid.
- **Zap**: Used for structured logging instead of print statements.
## How the system works end to end
1. A client sends a request to an API endpoint.
2. The request reaches the handler.
3. The handler validates input and calls the service layer.
4. The service layer applies business logic like age calculation.
5. The repository layer interacts with the database.
6. The response is sent back as JSON.
## Final thoughts
This project focuses on correctness, clarity, and maintainability rather than over-complex design.  
The structure allows easy future improvements such as pagination, authentication, or additional fields.
Overall, the solution meets the requirements and follows clean backend development practices.
