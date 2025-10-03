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

Code for the frontend :

```js
// App.js
import React, { useState, useEffect } from "react";
import axios from "axios";
import "./App.css";

const API_URL = "http://localhost:8080/api/users";

function App() {
  const [users, setUsers] = useState([]);
  const [formData, setFormData] = useState({
    name: "",
    email: "",
    age: "",
    address: "",
  });
  const [editingId, setEditingId] = useState(null);

  // Fetch all users
  useEffect(() => {
    fetchUsers();
  }, []);

  const fetchUsers = async () => {
    try {
      const response = await axios.get(API_URL);
      setUsers(response.data.data || []);
    } catch (error) {
      console.error("Error fetching users:", error);
    }
  };

  // Handle form input changes
  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    });
  };

  // Create or Update user
  const handleSubmit = async (e) => {
    e.preventDefault();

    try {
      if (editingId) {
        // Update existing user
        await axios.put(`${API_URL}/${editingId}`, {
          name: formData.name,
          email: formData.email,
          age: parseInt(formData.age),
          address: formData.address,
        });
        setEditingId(null);
      } else {
        // Create new user
        await axios.post(API_URL, {
          name: formData.name,
          email: formData.email,
          age: parseInt(formData.age),
          address: formData.address,
        });
      }

      setFormData({ name: "", email: "", age: "", address: "" });
      fetchUsers();
    } catch (error) {
      console.error("Error saving user:", error);
      alert(
        "Error saving user: " + (error.response?.data?.error || error.message)
      );
    }
  };

  // Edit user
  const handleEdit = (user) => {
    setFormData({
      name: user.name,
      email: user.email,
      age: user.age.toString(),
      address: user.address,
    });
    setEditingId(user.ID);
  };

  // Delete user
  const handleDelete = async (id) => {
    if (window.confirm("Are you sure you want to delete this user?")) {
      try {
        await axios.delete(`${API_URL}/${id}`);
        fetchUsers();
      } catch (error) {
        console.error("Error deleting user:", error);
      }
    }
  };

  // Cancel editing
  const handleCancel = () => {
    setFormData({ name: "", email: "", age: "", address: "" });
    setEditingId(null);
  };

  return (
    <div className="App">
      <div className="container">
        <h1>User Management System</h1>
        <p className="subtitle">Fullstack: Go + MySQL + React</p>

        {/* Form Section */}
        <div className="form-section">
          <h2>{editingId ? "Edit User" : "Add New User"}</h2>
          <form onSubmit={handleSubmit}>
            <div className="form-group">
              <input
                type="text"
                name="name"
                placeholder="Name"
                value={formData.name}
                onChange={handleChange}
                required
              />
            </div>
            <div className="form-group">
              <input
                type="email"
                name="email"
                placeholder="Email"
                value={formData.email}
                onChange={handleChange}
                required
              />
            </div>
            <div className="form-group">
              <input
                type="number"
                name="age"
                placeholder="Age"
                value={formData.age}
                onChange={handleChange}
                required
              />
            </div>
            <div className="form-group">
              <input
                type="text"
                name="address"
                placeholder="Address"
                value={formData.address}
                onChange={handleChange}
                required
              />
            </div>
            <div className="button-group">
              <button type="submit" className="btn-submit">
                {editingId ? "Update" : "Add"} User
              </button>
              {editingId && (
                <button
                  type="button"
                  onClick={handleCancel}
                  className="btn-cancel"
                >
                  Cancel
                </button>
              )}
            </div>
          </form>
        </div>

        {/* Users List */}
        <div className="users-section">
          <h2>Users List</h2>
          {users.length === 0 ? (
            <p className="no-users">No users found. Add your first user!</p>
          ) : (
            <table>
              <thead>
                <tr>
                  <th>ID</th>
                  <th>Name</th>
                  <th>Email</th>
                  <th>Age</th>
                  <th>Address</th>
                  <th>Actions</th>
                </tr>
              </thead>
              {/* Looping all the users data when added or get all users */}
              <tbody>
                {users.map((user, index) => (
                  <tr key={user.ID}>
                    <td>{index + 1}</td> {/* nomor urut rapi */}
                    {/* <td>{user.ID}</td> */}
                    <td>{user.name}</td>
                    <td>{user.email}</td>
                    <td>{user.age}</td>
                    <td>{user.address}</td>
                    <td>
                      <button
                        onClick={() => handleEdit(user)}
                        className="btn-edit"
                      >
                        Edit
                      </button>
                      <button
                        onClick={() => handleDelete(user.ID)}
                        className="btn-delete"
                      >
                        Delete
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </div>
    </div>
  );
}

export default App;
```

code for the css of app.js :

```css
/* app.css */
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  min-height: 100vh;
  padding: 20px;
}

.App {
  max-width: 1200px;
  margin: 0 auto;
}

.container {
  background: white;
  border-radius: 15px;
  padding: 40px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.1);
}

h1 {
  color: #667eea;
  text-align: center;
  margin-bottom: 10px;
  font-size: 2.5rem;
}

.subtitle {
  text-align: center;
  color: #666;
  margin-bottom: 30px;
  font-size: 1.1rem;
}

.form-section {
  background: #f8f9fa;
  padding: 25px;
  border-radius: 10px;
  margin-bottom: 40px;
}

.form-section h2 {
  color: #333;
  margin-bottom: 20px;
  font-size: 1.5rem;
}

.form-group {
  margin-bottom: 15px;
}

.form-group input {
  width: 100%;
  padding: 12px 15px;
  border: 2px solid #e0e0e0;
  border-radius: 8px;
  font-size: 16px;
  transition: border-color 0.3s;
}

.form-group input:focus {
  outline: none;
  border-color: #667eea;
}

.button-group {
  display: flex;
  gap: 10px;
  margin-top: 20px;
}

button {
  padding: 12px 24px;
  border: none;
  border-radius: 8px;
  font-size: 16px;
  cursor: pointer;
  transition: all 0.3s;
  font-weight: 600;
}

.btn-submit {
  background: #667eea;
  color: white;
  flex: 1;
}

.btn-submit:hover {
  background: #5568d3;
  transform: translateY(-2px);
  box-shadow: 0 5px 15px rgba(102, 126, 234, 0.4);
}

.btn-cancel {
  background: #6c757d;
  color: white;
  flex: 1;
}

.btn-cancel:hover {
  background: #5a6268;
}

.users-section h2 {
  color: #333;
  margin-bottom: 20px;
  font-size: 1.5rem;
}

.no-users {
  text-align: center;
  color: #999;
  padding: 40px;
  font-size: 1.1rem;
}

table {
  width: 100%;
  border-collapse: collapse;
  background: white;
  border-radius: 10px;
  overflow: hidden;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
}

thead {
  background: #667eea;
  color: white;
}

th {
  padding: 15px;
  text-align: left;
  font-weight: 600;
  text-transform: uppercase;
  font-size: 14px;
  letter-spacing: 0.5px;
}

td {
  padding: 15px;
  border-bottom: 1px solid #f0f0f0;
}

tbody tr:hover {
  background: #f8f9fa;
}

tbody tr:last-child td {
  border-bottom: none;
}

.btn-edit {
  background: #28a745;
  color: white;
  padding: 8px 16px;
  margin-right: 8px;
  font-size: 14px;
}

.btn-edit:hover {
  background: #218838;
  transform: translateY(-2px);
}

.btn-delete {
  background: #dc3545;
  color: white;
  padding: 8px 16px;
  font-size: 14px;
}

.btn-delete:hover {
  background: #c82333;
  transform: translateY(-2px);
}

@media (max-width: 768px) {
  .container {
    padding: 20px;
  }

  h1 {
    font-size: 2rem;
  }

  table {
    font-size: 14px;
  }

  th,
  td {
    padding: 10px;
  }

  .button-group {
    flex-direction: column;
  }
}
```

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
