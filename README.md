# Go-React-App

## Tech Stack

1. Golang

2. React JS

3. Database Mysql

## Step by Step Backend

1. Make Folder Project and Install Go modules

```bash
mkdir fullstack-go-react
cd fullstack-go-react
mkdir backend
cd backend
go mod init backend
```

2. Install some dependencies

```bash
go get -u github.com/gin-gonic/gin
go get -u github.com/gin-contrib/cors
go get -u gorm.io/gorm
go get -u gorm.io/driver/mysql
```

3. Setup database MySQL. Open MySQL or PhpmyAdmin and make a new database. For the database name check on database.go -> database\database.go

```sql
CREATE DATABASE goreact_db;
USE golang_react_db;
```

4. Try to run `main.go` from the backend folder. Also `GORM` is used to auto migrate so you dont need to manually make the tables. GORM has a feature called AutoMigrate which will automatically create (or update) tables based on your model structs.

```bash
cd backend
go run main.go
```

4.1 if you want to `migrate:fresh` or reset the database, you can use add a function on `database.go` to reset the database and call it in main.go. This is not a product app just a dev app which is safe and the purpose is for studying.

5. You can check all the endpoints by using postman or thunder client.

   1. GET ALL USERS : http://localhost:8080/api/users

   2. GET USERS BY ID http://localhost:8080/api/users/:id

   3. POST OR ADD USERS : http://localhost:8080/api/users

   4. PUT OR UPDATE USERS : http://localhost:8080/api/users/:id

   5. DELETE USERS : http://localhost:8080/api/users/:id

## Step By Step Frontend

1. Make a react app or a frontend folder. Install Axios

```bash
cd ..
npx create-react-app frontend
cd frontend
npm install axios
```

2. Try to run frontend and backend :

```bash
# backend
cd backend
go run main.go

# frontend
cd frontend
npm start
```

## Some Notes Part 2

### 1. GORM

ORM (Object Relational Mapper) untuk Golang

Fungsinya: biar kita gak perlu nulis query SQL mentah (SELECT \* FROM users ...) terus-menerus.

Kita cukup pakai struct di Go, nanti GORM yang translate jadi SQL.

Misalnya:

```go
// Model
type User struct {
  ID    uint
  Name  string
  Email string
}

// Insert data
database.DB.Create(&User{Name: "Vanya", Email: "vanya@example.com"})

// Ambil data
var users []User
database.DB.Find(&users)
```

### 2. GIN for Golang

- Web framework untuk bikin REST API

- Fungsinya: bikin server HTTP dengan cepat dan ringan.

- Kita bisa bikin endpoint (route) kayak `/api/users` untuk diakses dari frontend.

Contoh:

```go
r := gin.Default()

r.GET("/users", func(c *gin.Context) {
  c.JSON(200, gin.H{"message": "Hello Vanya"})
})

r.Run(":8080")
```

- GIN itu sebagai jembatan frontend dan backend ya.

- Frontend (React) manggil API ke GIN → GIN proses → ambil data dari DB pakai GORM → balikin hasil ke frontend.

### 3. Axios (React)

- Library HTTP Client di JavaScript

- Fungsinya: dipakai React untuk manggil API backend.

- Misalnya frontend React butuh data user → Axios kirim request ke backend GIN.

```javascript
import axios from "axios";

axios.get("http://localhost:8080/api/users")
  .then(response => {
    console.log(response.data);
  })
  .catch(error => {
    console.error("Error:", error);
  });
```

- Jadi Axios itu kayak kurir yang ambil/kirim data dari React ke backend (GIN).

**Hubungannya kayak gini:**

- GORM → ngobrol sama database

- GIN → bikin API biar frontend bisa akses data

- Axios → dipakai frontend React buat ngobrol ke backend
