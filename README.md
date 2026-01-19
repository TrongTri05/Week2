## Database
- SQL Server
- Run file `week2.sql` to create database



#Register
POST http://localhost:8080/api/register
Content-Type: application/json

{
"username": "YourName",
"email": "YourEmail",
"password": "Password"
}

#Login
POST http://localhost:8080/api/login
Content-Type: application/json

{
  "email": "YourEmail",
  "password": "Password"
}

#Created Task
POST http://localhost:8080/api/tasks
Authorization: Bearer <Get token from Login>
Content-Type: application/json

{
  "title": "Test",
  "description": "Test"
}
