# Project Go - Todo API

Rest API sederhana untuk To-do-list

# Endpoint API 

Get    | /todos | Mengambil semua to-do-list
Post   | /todos | Menambahkan to-do-list / membuat to-do-list baru
Get    | /todos?id=<id> | Mengambil / menampilkan to-do-list berdasarkan id saja
Put    | /todos?id=<id> | Memperbarui to-do-list
Delete | /todos?id=<id> | Menghapus to-do-list 

# Contoh  Request / Response

### 1. Create to-do-list (Post /todos)

**Request**

curl -i -X POST http://localhost:3000/todos -H "Content-Type: application/json" -d "{\"title\":\"Beli es teh\",\"description\":\"Manis\",\"status\":\"pending\"}"

**Response** 

{
  "success": true,
  "message": "List todo",
  "data": [
    {
      "id": 1,
      "title": "Beli es teh",
      "description": "Manis",
      "status": "pending",
      "created_at": "2026-01-08T10:04:35.7908577+07:00"
    }
  ]
}

### 2.  Read all to-do-list (Get /todos)

**Request**

curl http://localhost:3000/todos

**Response** 

{
  "success": true,
  "message": "List todo",
  "data": [
    {
      "id": 1,
      "title": "Beli es teh",
      "description": "Manis",
      "status": "pending",
      "created_at": "2026-01-08T10:04:35.7908577+07:00"
    },
    {
      "id": 2,
      "title": "Beli seblak",
      "description": "Pedas",
      "status": "pending",
      "created_at": "2026-01-08T10:12:05.9638002+07:00"
    }
  ]
}

### 3.  Read to-do-list by id (Get /todo?id=1)

**Request**

curl http://localhost:3000/todo?id=1

**Response** 

{
  "success": true,
  "message": "Detail todo",
  "data": {
    "id": 1,
    "title": "Beli es teh",
    "description": "Manis",
    "status": "pending",
    "created_at": "2026-01-08T10:04:35.7908577+07:00"
  }
}

### 4. Update to-do-list (Put /todo?id=1)

**Request**

url -i -X PUT http://localhost:3000/todo?id=1 -H "Content-Type: application/json" -d "{\"title\":\"Beli teh hangat\",\"description\":\"Tawar\",\"status\":\"done\"}"

**Response** 

{
  "success": true,
  "message": "Detail todo",
  "data": {
    "id": 1,
    "title": "Beli teh hangat",
    "description": "Tawar",
    "status": "done",
    "created_at": "2026-01-08T10:04:35.7908577+07:00"
  }
}

### 5. Delete to-do-list (Delete /todo?id=1)

**Request**

curl -X DELETE http://localhost:3000/todo?id=1

**Response** 

{"success":true,"message":"Todo dihapus"}