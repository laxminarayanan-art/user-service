# User Service MVP using Gin, GORM, and AWS S3 
# 🧩 User Service (Microservice)

The **User Service** is a core part of the platform that manages students, colleges, and file uploads.  
It integrates with the **Auth Service** for authentication and handles profile, college, and file-related operations.

---

## 🚀 Features

- Student profile creation and management  
- College profile creation and management  
- File uploads and retrieval (e.g., resumes)  
- Admin and college-level statistics  
- Integration with Auth Service (`auth.users` table)  

---

## 🗂️ Database Overview

- **Auth.users** — Sourced from the Auth Service  
- **Students** — Stores student details linked to Auth users  
- **Colleges** — Contains information about registered colleges  
- **Files** — Manages user-uploaded files (resumes, etc.)

---

## 🧭 API Endpoints

### 🧑‍🎓 Student Endpoints
| Method | Endpoint | Description |
|---------|-----------|-------------|
| GET | `/student/profile` | Get own profile |
| PUT | `/student/profile` | Create/update own profile |
| GET | `/student/:id` | Get public profile of a student |
| GET | `/student/profile/status` | Check profile completion |

---

### 🏫 College Endpoints
| Method | Endpoint | Description |
|---------|-----------|-------------|
| GET | `/college/profile` | Get own college profile |
| PUT | `/college/profile` | Create/update college profile |
| GET | `/college/:id` | Get public college profile |
| GET | `/college/students` | List students under the college |
| GET | `/colleges` | List all colleges |

---

### 📁 File Endpoints
| Method | Endpoint | Description |
|---------|-----------|-------------|
| POST | `/files/upload` | Upload a file (creates new entry each time) |
| GET | `/files/:id` | Retrieve a specific file |
| GET | `/files` | List all files |
| GET | `/files?userId=:id&type=resume` | Filter files by user and type |
| DELETE | `/files/:id` | Delete a file |

---

### 📊 Statistics Endpoints

#### 👨‍💼 Admin Statistics
| Endpoint | Description |
|-----------|-------------|
| GET `/api/v1/stats/students/count` | Total student count (all colleges) |
| GET `/api/v1/stats/students/by-college` | Student count grouped by college |
| GET `/api/v1/stats/colleges/count` | Total college count |

#### 🏫 College Statistics
| Endpoint | Description |
|-----------|-------------|
| GET `/api/v1/stats/college/students/count` | Total students in logged-in college |
| GET `/api/v1/stats/college/students/by-department` | Student count by department |
| GET `/api/v1/stats/college/students/by-year` | Student count by year |

---

## 🛠️ Tech Stack

- **Language:** Go (Gin Framework)
- **Database:** PostgreSQL
- **ORM:** GORM
- **Storage:** Local / Cloud file storage (for uploads)
- **Authentication:** Auth Service integration
- **Deployment:** Docker

